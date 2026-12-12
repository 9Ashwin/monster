// Package options contains flags and options for initializing a sms server
package options

import (
	"github.com/ashwinyue/monster/internal/pkg/feature"
	"github.com/ashwinyue/monster/internal/sms"
	"github.com/ashwinyue/monster/internal/sms/billing"
	"github.com/ashwinyue/monster/pkg/sdk/ailiyun"
	utilerrors "k8s.io/apimachinery/pkg/util/errors"
	cliflag "k8s.io/component-base/cli/flag"

	"github.com/ashwinyue/monster/pkg/app"
	"github.com/ashwinyue/monster/pkg/log"
	genericoptions "github.com/ashwinyue/monster/pkg/options"
)

const (
	// UserAgent is the userAgent name when starting monster-sms server.
	UserAgent = "monster-sms"
)

var _ app.CliOptions = (*Options)(nil)

// Options contains state for master/api server.
type Options struct {
	GRPCOptions  *genericoptions.GRPCOptions  `json:"grpc" mapstructure:"grpc"`
	HTTPOptions  *genericoptions.HTTPOptions  `json:"http" mapstructure:"http"`
	TLSOptions   *genericoptions.TLSOptions   `json:"tls" mapstructure:"tls"`
	MySQLOptions *genericoptions.MySQLOptions `json:"mysql" mapstructure:"mysql"`
	// Redis options for configuring Redis related options.
	RedisOptions *genericoptions.RedisOptions `json:"redis" mapstructure:"redis"`
	// Kafka options for configuring Kafka related options.
	CommonKafkaOptions  *genericoptions.KafkaOptions `json:"commonKafka" mapstructure:"commonKafka"`
	VerifyKafkaOptions  *genericoptions.KafkaOptions `json:"verifyKafka" mapstructure:"verifyKafka"`
	UplinkKafkaOptions  *genericoptions.KafkaOptions `json:"uplinkKafka" mapstructure:"uplinkKafka"`
	MonitorKafkaOptions *genericoptions.KafkaOptions `json:"monitorKafka" mapstructure:"monitorKafka"`
	Log                 *log.Options                 `json:"log" mapstructure:"log"`
	AliyunSmsOptions    *ailiyun.SmsOptions          `json:"ailiyun" mapstructure:"ailiyun"`
	BillingOptions      *billing.Options             `json:"billing" mapstructure:"billing"`
	UserCenterAddr      string                       `json:"userCenterAddr" mapstructure:"userCenterAddr"`
	HistoryReveal       bool                         `json:"historyReveal" mapstructure:"historyReveal"`
}

// NewOptions returns initialized Options.
func NewOptions() *Options {
	o := &Options{
		GRPCOptions:         genericoptions.NewGRPCOptions(),
		HTTPOptions:         genericoptions.NewHTTPOptions(),
		TLSOptions:          genericoptions.NewTLSOptions(),
		MySQLOptions:        genericoptions.NewMySQLOptions(),
		RedisOptions:        genericoptions.NewRedisOptions(),
		CommonKafkaOptions:  genericoptions.NewKafkaOptions(),
		VerifyKafkaOptions:  genericoptions.NewKafkaOptions(),
		UplinkKafkaOptions:  genericoptions.NewKafkaOptions(),
		MonitorKafkaOptions: genericoptions.NewKafkaOptions(),
		Log:                 log.NewOptions(),
		AliyunSmsOptions:    &ailiyun.NewOptions().SmsOptions,
		BillingOptions:      billingOptions(),
		UserCenterAddr:      "127.0.0.1:3380",
	}

	return o
}

// Flags returns flags for a specific server by section name.
func (o *Options) Flags() (fss cliflag.NamedFlagSets) {
	o.GRPCOptions.AddFlags(fss.FlagSet("grpc"))
	o.HTTPOptions.AddFlags(fss.FlagSet("http"))
	o.TLSOptions.AddFlags(fss.FlagSet("tls"))
	o.MySQLOptions.AddFlags(fss.FlagSet("mysql"))
	o.Log.AddFlags(fss.FlagSet("log"))
	o.RedisOptions.AddFlags(fss.FlagSet("redis"))
	o.CommonKafkaOptions.AddFlags(fss.FlagSet("commonKafka"))
	o.VerifyKafkaOptions.AddFlags(fss.FlagSet("verifyKafka"))
	o.UplinkKafkaOptions.AddFlags(fss.FlagSet("uplinkKafka"))
	o.MonitorKafkaOptions.AddFlags(fss.FlagSet("monitorKafka"))
	// Note: the weird ""+ in below lines seems to be the only way to get gofmt to
	// arrange these text blocks sensibly. Grrr.
	fs := fss.FlagSet("misc")
	feature.DefaultMutableFeatureGate.AddFlag(fs)

	return fss
}

// Complete completes all the required options.
func (o *Options) Complete() error {

	// _ = feature.DefaultMutableFeatureGate.SetFromMap(o.FeatureGates)
	return nil
}

// Validate validates all the required options.
func (o *Options) Validate() error {
	errs := []error{}

	errs = append(errs, o.GRPCOptions.Validate()...)
	errs = append(errs, o.HTTPOptions.Validate()...)
	errs = append(errs, o.TLSOptions.Validate()...)
	errs = append(errs, o.MySQLOptions.Validate()...)
	errs = append(errs, o.Log.Validate()...)
	errs = append(errs, o.RedisOptions.Validate()...)
	errs = append(errs, o.CommonKafkaOptions.Validate()...)
	errs = append(errs, o.VerifyKafkaOptions.Validate()...)
	errs = append(errs, o.MonitorKafkaOptions.Validate()...)
	errs = append(errs, o.UplinkKafkaOptions.Validate()...)
	return utilerrors.NewAggregate(errs)
}

// ApplyTo fills up monster-fakeserver config with options.
func (o *Options) ApplyTo(c *sms.Config) error {
	c.GRPCOptions = o.GRPCOptions
	c.HTTPOptions = o.HTTPOptions
	c.TLSOptions = o.TLSOptions
	c.MySQLOptions = o.MySQLOptions
	c.RedisOptions = o.RedisOptions
	c.CommonKafkaOptions = o.CommonKafkaOptions
	c.VerifyKafkaOptions = o.VerifyKafkaOptions
	c.UplinkMessageKqOptions = o.UplinkKafkaOptions
	c.MonitorKafkaOptions = o.MonitorKafkaOptions
	c.AiliyunSmsOptions = o.AliyunSmsOptions
	c.BillingOptions = o.BillingOptions
	c.HistoryReveal = o.HistoryReveal
	c.UserCenterAddr = o.UserCenterAddr
	return nil
}

// Config return an monster-fakeserver config object.
func (o *Options) Config() (*sms.Config, error) {
	c := &sms.Config{}

	if err := o.ApplyTo(c); err != nil {
		return nil, err
	}

	return c, nil
}

func billingOptions() *billing.Options {
	opts := billing.DefaultOptions()
	return &opts
}
