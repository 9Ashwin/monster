// Package options contains flags and options for initializing an usercenter server
package options

import (
	"github.com/ashwinyue/monster/internal/usercenter"
	utilerrors "k8s.io/apimachinery/pkg/util/errors"
	cliflag "k8s.io/component-base/cli/flag"

	"github.com/ashwinyue/monster/pkg/app"
	"github.com/ashwinyue/monster/pkg/log"
	genericoptions "github.com/ashwinyue/monster/pkg/options"
)

const (
	// UserAgent is the userAgent name when starting monster-sms server.
	UserAgent = "monster-usercenter"
)

var _ app.CliOptions = (*Options)(nil)

// Options contains state for master/api server.
type Options struct {
	GRPCOptions *genericoptions.GRPCOptions `json:"grpc" mapstructure:"grpc"`
	HTTPOptions *genericoptions.HTTPOptions `json:"http" mapstructure:"http"`
	// TLSOptions is left disabled until a TLS config is exercised end to end.
	MySQLOptions *genericoptions.MySQLOptions `json:"mysql" mapstructure:"mysql"`
	// RedisOptions configures the Redis client.
	RedisOptions *genericoptions.RedisOptions `json:"redis" mapstructure:"redis"`
	JwtOptions   *genericoptions.JWTOptions   `json:"jwt" mapstructure:"jwt"`
	Log          *log.Options                 `json:"log" mapstructure:"log"`
}

// NewOptions returns initialized Options.
func NewOptions() *Options {
	o := &Options{
		GRPCOptions: genericoptions.NewGRPCOptions(),
		HTTPOptions: genericoptions.NewHTTPOptions(),
		// TLSOptions:    genericoptions.NewTLSOptions(),
		MySQLOptions: genericoptions.NewMySQLOptions(),
		RedisOptions: genericoptions.NewRedisOptions(),
		JwtOptions:   genericoptions.NewJWTOptions(),
		Log:          log.NewOptions(),
	}

	return o
}

// Flags returns flags for a specific server by section name.
func (o *Options) Flags() (fss cliflag.NamedFlagSets) {
	// Flags are loaded from the config file for this server.
	// o.HTTPOptions.AddFlags(fss.FlagSet("http"))
	// o.TLSOptions.AddFlags(fss.FlagSet("tls"))
	// o.MySQLOptions.AddFlags(fss.FlagSet("mysql"))
	// o.Log.AddFlags(fss.FlagSet("log"))
	// o.RedisOptions.AddFlags(fss.FlagSet("redis"))
	// Note: the weird ""+ in below lines seems to be the only way to get gofmt to
	// arrange these text blocks sensibly. Grrr.
	// fs := fss.FlagSet("misc")
	// feature.DefaultMutableFeatureGate.AddFlag(fs)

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
	// errs = append(errs, o.TLSOptions.Validate()...)
	errs = append(errs, o.MySQLOptions.Validate()...)
	// errs = append(errs, o.Metrics.Validate()...)
	errs = append(errs, o.Log.Validate()...)
	errs = append(errs, o.RedisOptions.Validate()...)
	errs = append(errs, o.JwtOptions.Validate()...)
	return utilerrors.NewAggregate(errs)
}

// ApplyTo fills up monster-fakeserver config with options.
func (o *Options) ApplyTo(c *usercenter.Config) error {
	c.GRPCOptions = o.GRPCOptions
	c.HTTPOptions = o.HTTPOptions
	// c.TLSOptions = o.TLSOptions
	c.MySQLOptions = o.MySQLOptions
	c.RedisOptions = o.RedisOptions
	c.JwtSecret = o.JwtOptions.Key
	c.JwtExpire = o.JwtOptions.Expired
	return nil
}

// Config return a monster-usercenter server config object.
func (o *Options) Config() (*usercenter.Config, error) {
	c := &usercenter.Config{}

	if err := o.ApplyTo(c); err != nil {
		return nil, err
	}

	return c, nil
}
