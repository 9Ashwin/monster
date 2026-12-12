package usercenter

import (
	"context"
	"time"

	"github.com/ashwinyue/monster/internal/pkg/known"
	"github.com/ashwinyue/monster/internal/pkg/middleware/header"
	"github.com/ashwinyue/monster/internal/pkg/middleware/trace"
	"github.com/ashwinyue/monster/internal/usercenter/biz"
	"github.com/ashwinyue/monster/internal/usercenter/service"
	"github.com/ashwinyue/monster/internal/usercenter/store"
	"github.com/ashwinyue/monster/pkg/auth"
	"github.com/ashwinyue/monster/pkg/db"
	"github.com/ashwinyue/monster/pkg/log"
	"github.com/ashwinyue/monster/pkg/observability"
	genericoptions "github.com/ashwinyue/monster/pkg/options"
	"github.com/ashwinyue/monster/pkg/token"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
)

// Config represents the configuration of the service.
type Config struct {
	GRPCOptions  *genericoptions.GRPCOptions
	HTTPOptions  *genericoptions.HTTPOptions
	TLSOptions   *genericoptions.TLSOptions
	MySQLOptions *genericoptions.MySQLOptions
	RedisOptions *genericoptions.RedisOptions
	KafkaOptions *genericoptions.KafkaOptions
	Address      string
	Accounts     map[string]string
	JwtSecret    string
	JwtExpire    time.Duration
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
	grpcsrv  Server
	config   completedConfig
	shutdown observability.Shutdown
}

// New returns a new instance of Server from the given config.
// New initializes and returns a new SmsServer instance.
func (c completedConfig) New() (*SmsServer, error) {
	shutdown, err := observability.Init(context.Background(), observability.Config{
		ServiceName: "monster-usercenter",
	})
	if err != nil {
		return nil, err
	}

	var ds store.IStore

	// Copy MySQL options from the configuration.
	var dbOptions db.MySQLOptions
	_ = copier.Copy(&dbOptions, c.MySQLOptions)

	// Initialize the MySQL database instance.
	ins, err := db.NewMySQL(&dbOptions)
	if err != nil {
		return nil, err
	}
	ds = store.NewStore(ins)

	// Copy Redis options from the configuration.
	var redisOptions db.RedisOptions
	value := &c.RedisOptions
	_ = copier.Copy(&redisOptions, value)

	// Initialize the Redis database instance.
	rds, err := db.NewRedis(&redisOptions)
	if err != nil {
		return nil, err
	}

	// Initialize the JWT signer with the configured secret and lifetime.
	tk, err := token.New(c.JwtSecret, known.XUsernameKey, c.JwtExpire)
	if err != nil {
		return nil, err
	}

	// Create a business layer instance using the initialized data stores.
	biz := biz.NewBiz(ds, rds, tk)
	authz, err := auth.NewAuthz(ins)
	if err != nil {
		return nil, err
	}
	srv := service.NewUserCenterService(biz, authz)

	// Set the Gin mode to release for production.
	gin.SetMode(gin.ReleaseMode)

	// Create a new Gin engine and register middlewares before the routes they
	// must wrap: gin only applies handlers to routes registered afterwards.
	g := gin.New()
	// Propagate request-context values (including the OTel span) to handlers
	// that consume *gin.Context as a context.Context.
	g.ContextWithFallback = true
	g.Use(
		observability.GinMiddleware("monster-usercenter"),
		gin.Recovery(), header.NoCache, header.Cors, header.Secure, trace.TraceID(),
	)

	// Initialize routes for the Gin engine.
	installRouters(g, srv, authz, tk)
	observability.RegisterEndpoints(g, "monster-usercenter",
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

	// Initialize the HTTP server.
	httpsrv, err := NewHTTPServer(c.HTTPOptions, c.TLSOptions, g)
	if err != nil {
		return nil, err
	}

	// Initialize the gRPC server.
	grpcsrv, err := NewGRPCServer(c.GRPCOptions, c.TLSOptions, srv)
	if err != nil {
		return nil, err
	}

	// Start the gRPC server before the HTTP server since the HTTP server might depend on it.
	go grpcsrv.RunOrDie()

	// Return the newly created SmsServer instance.
	return &SmsServer{grpcsrv: grpcsrv, httpsrv: httpsrv, config: c, shutdown: shutdown}, nil
}

func (s *SmsServer) Run(stopCh <-chan struct{}) error {

	log.Infof("Successfully start pump server")

	go s.httpsrv.RunOrDie()

	<-stopCh

	// The most gracefully way is to shutdown the dependent service first,
	// and then shutdown the depended service.
	s.httpsrv.GracefulStop()
	s.grpcsrv.GracefulStop()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := s.shutdown(ctx); err != nil {
		log.Errorw(err, "Failed to flush telemetry")
	}

	return nil
}
