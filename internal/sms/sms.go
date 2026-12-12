package sms

import (
	"context"
	"github.com/ashwinyue/monster/internal/pkg/client/usercenter"
	"github.com/ashwinyue/monster/internal/pkg/middleware/header"
	"github.com/ashwinyue/monster/internal/pkg/middleware/trace"
	"github.com/ashwinyue/monster/internal/sms/billing"
	"github.com/ashwinyue/monster/internal/sms/biz"
	"github.com/ashwinyue/monster/internal/sms/checker"
	"github.com/ashwinyue/monster/internal/sms/middleware/validate"
	"github.com/ashwinyue/monster/internal/sms/monitor"
	"github.com/ashwinyue/monster/internal/sms/mqs"
	providerFactory "github.com/ashwinyue/monster/internal/sms/provider"
	"github.com/ashwinyue/monster/internal/sms/service"
	"github.com/ashwinyue/monster/internal/sms/store"
	"github.com/ashwinyue/monster/internal/sms/types"
	"github.com/ashwinyue/monster/internal/sms/writer"
	"github.com/ashwinyue/monster/pkg/db"
	"github.com/ashwinyue/monster/pkg/idempotent"
	"github.com/ashwinyue/monster/pkg/log"
	"github.com/ashwinyue/monster/pkg/observability"
	genericoptions "github.com/ashwinyue/monster/pkg/options"
	ailiyunoptions "github.com/ashwinyue/monster/pkg/sdk/ailiyun"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
	"time"
)

// Config represents the configuration of the service.
type Config struct {
	GRPCOptions            *genericoptions.GRPCOptions
	HTTPOptions            *genericoptions.HTTPOptions
	TLSOptions             *genericoptions.TLSOptions
	MySQLOptions           *genericoptions.MySQLOptions
	RedisOptions           *genericoptions.RedisOptions
	CommonKafkaOptions     *genericoptions.KafkaOptions
	VerifyKafkaOptions     *genericoptions.KafkaOptions
	UplinkMessageKqOptions *genericoptions.KafkaOptions
	MonitorKafkaOptions    *genericoptions.KafkaOptions
	Address                string
	Accounts               map[string]string
	UserCenterAddr         string
	AiliyunSmsOptions      *ailiyunoptions.SmsOptions
	BillingOptions         *billing.Options
	HistoryReveal          bool
}

// Complete fills in any fields not set that are required to have valid data. It's mutating the receiver.
func (cfg *Config) Complete() completedConfig {
	return completedConfig{cfg}
}

type completedConfig struct {
	*Config
}

// SmsServer represents the fake server.
type SmsServer struct {
	httpsrv  Server
	mqsrv    MqServer
	mqsrv2   MqServer
	mqsrv3   MqServer
	billing  *billing.Service
	config   completedConfig
	shutdown observability.Shutdown
}

// New returns a new instance of SmsServer from the given config.
func (c completedConfig) New() (*SmsServer, error) {
	// Telemetry is initialized before anything else so startup failures are
	// visible in traces too.
	shutdown, err := observability.Init(context.Background(), observability.Config{
		ServiceName: "monster-sms",
	})
	if err != nil {
		return nil, err
	}

	var ds store.IStore

	var dbOptions db.MySQLOptions
	_ = copier.Copy(&dbOptions, c.MySQLOptions)
	ins, err := db.NewMySQL(&dbOptions)
	if err != nil {
		return nil, err
	}
	ds = store.NewStore(ins)

	var redisOptions db.RedisOptions
	value := &c.RedisOptions
	_ = copier.Copy(&redisOptions, value)
	rds, err := db.NewRedis(&redisOptions)
	if err != nil {
		return nil, err
	}

	// registers message check rules
	factory := checker.NewRuleFactory()
	factory.RegisterRule(types.MessageCountForTemplatePerDay, checker.NewMessageCountForTemplateRule(rds))
	factory.RegisterRule(types.MessageCountForMobilePerDay, checker.NewMessageCountForMobileRule(rds))
	factory.RegisterRule(types.TimeIntervalForMobilePerDay, checker.NewTimeIntervalForMobileRule(rds))

	// creates a logger instance
	l, err := writer.NewWriter(c.CommonKafkaOptions, c.VerifyKafkaOptions,
		c.UplinkMessageKqOptions, ds.Histories())
	if err != nil {
		return nil, err
	}

	// creates a monitor instance
	_, err = monitor.NewMonitor(c.MonitorKafkaOptions)
	if err != nil {
		return nil, err
	}

	// creates an idempotent instance
	idt := idempotent.New(idempotent.WithRedis(rds))

	// Dial usercenter once and inject the client; the sms service authenticates
	// template management calls through it.
	userCenterClient, err := usercenter.New(c.UserCenterAddr)
	if err != nil {
		return nil, err
	}

	billingOpts := billing.DefaultOptions()
	if c.BillingOptions != nil {
		billingOpts = *c.BillingOptions
	}
	billingSvc := billing.New(ds, billingOpts)

	bizIns := biz.NewBiz(ds, rds, idt, l, factory, billingOpts.ReachStatus)
	srv := service.NewSmsServerService(bizIns, billingSvc, c.HistoryReveal)

	// Sets the running mode for the Gin
	gin.SetMode(gin.ReleaseMode)
	// create a gin engine
	g := gin.New()
	// Let handlers receive values (notably the OTel span) from the request
	// context; without fallback a *gin.Context passed as context.Context only
	// exposes gin's own keys, which silently breaks trace propagation.
	g.ContextWithFallback = true

	// Middlewares must be registered before the routes they should wrap.
	// Telemetry runs first so it observes panics recovered further down.
	g.Use(
		observability.GinMiddleware("monster-sms"),
		gin.Recovery(), header.NoCache, header.Cors, header.Secure,
		trace.TraceID(), validate.Validation(ds),
	)
	installRouters(g, srv, userCenterClient)
	observability.RegisterEndpoints(g, "monster-sms",
		observability.Check{Name: "mysql", Fn: func(ctx context.Context) error {
			sqlDB, err := ins.DB()
			if err != nil {
				return err
			}
			return sqlDB.PingContext(ctx)
		}},
		observability.Check{Name: "redis", Fn: func(ctx context.Context) error {
			return rds.Ping(ctx).Err()
		}},
	)

	httpsrv, err := NewHTTPServer(c.HTTPOptions, c.TLSOptions, g)
	if err != nil {
		return nil, err
	}

	// TODO: inject the provider factory explicitly instead of constructing it here.
	providers := providerFactory.NewProviderFactory()
	providers.RegisterProvider(types.ProviderTypeAliyun,
		providerFactory.NewAILIYUNProvider(types.ProviderTypeAliyun, c.AiliyunSmsOptions))
	providers.RegisterProvider(types.ProviderTypeDummy,
		providerFactory.NewDummyProvider(types.ProviderTypeDummy))

	handler1 := mqs.NewCommonMessageConsumer(context.Background(), providers, idt, l)
	mqsrv, err := NewMqServer(c.CommonKafkaOptions, handler1)
	if err != nil {
		return nil, err
	}

	handler2 := mqs.NewVerifyMessageConsumer(context.Background(), providers, idt, l)
	mqsrv2, err := NewMqServer(c.VerifyKafkaOptions, handler2)
	if err != nil {
		return nil, err
	}

	handler3 := mqs.NewUplinkMessageConsumer(context.Background(), ds, idt)
	mqsrv3, err := NewMqServer(c.UplinkMessageKqOptions, handler3)
	if err != nil {
		return nil, err
	}

	// Need start grpc server first. http server depends on grpc sever.
	return &SmsServer{
		httpsrv: httpsrv, mqsrv: mqsrv, mqsrv2: mqsrv2, mqsrv3: mqsrv3,
		billing: billingSvc, config: c, shutdown: shutdown,
	}, nil
}

// Run is a method of the SmsServer struct that starts the server.
func (s *SmsServer) Run(stopCh <-chan struct{}) error {

	log.Infof("Successfully start sms server")
	go s.httpsrv.RunOrDie()
	go s.mqsrv.RunOrDie()
	go s.mqsrv2.RunOrDie()
	go s.mqsrv3.RunOrDie()

	billingCtx, cancelBilling := context.WithCancel(context.Background())
	defer cancelBilling()
	go s.billing.Run(billingCtx)

	<-stopCh

	log.Infof("Gracefully shutting down sms server ...")

	// The most gracefully way is to shut down the dependent service first,
	// and then shutdown the depended on service.
	s.httpsrv.GracefulStop()
	s.mqsrv.GracefulStop()
	s.mqsrv2.GracefulStop()
	s.mqsrv3.GracefulStop()
	cancelBilling()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.shutdown(ctx); err != nil {
		log.Errorw(err, "Failed to flush telemetry")
	}

	return nil
}
