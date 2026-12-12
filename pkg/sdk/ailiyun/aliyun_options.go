package ailiyun

import (
	openapi "github.com/alibabacloud-go/darabonba-openapi/client"
	dysmsapi "github.com/alibabacloud-go/dysmsapi-20170525/v2/client"
	"github.com/spf13/pflag"
)

// Options groups the Aliyun SDK configuration.
type Options struct {
	SmsOptions SmsOptions `json:"ailiyun" mapstructure:"ailiyun"`
}

// SmsOptions holds Aliyun SMS credentials.
//
// Credentials are intentionally empty by default: a repository that ships
// working keys is a leaked-key report waiting to happen. Inject them through
// the config file or ALIYUN_ACCESS_KEY_ID / ALIYUN_ACCESS_KEY_SECRET.
type SmsOptions struct {
	AccessKeyId     string `json:"accessKeyId,omitempty" mapstructure:"accessKeyId"`
	AccessKeySecret string `json:"accessKeySecret,omitempty" mapstructure:"accessKeySecret"`
}

// NewOptions creates an empty SmsOptions value.
func NewOptions() *Options {
	return &Options{}
}

// Validate verifies flags passed to SmsOptions.
func (o *Options) Validate() []error {
	return nil
}

// AddFlags adds command line flags for the configuration.
func (o *Options) AddFlags(fs *pflag.FlagSet) {
	if fs == nil {
		return
	}
	fs.StringVar(&o.SmsOptions.AccessKeyId, "ailiyun.access-key-id", o.SmsOptions.AccessKeyId, "Aliyun AccessKey ID.")
	fs.StringVar(&o.SmsOptions.AccessKeySecret, "ailiyun.access-key-secret", o.SmsOptions.AccessKeySecret, "Aliyun AccessKey secret.")
}

// NewSmsClient builds a client from the configured credentials.
func (o *SmsOptions) NewSmsClient() (_result *dysmsapi.Client, _err error) {
	config := &openapi.Config{}
	config.AccessKeyId = new(o.AccessKeyId)
	config.AccessKeySecret = new(o.AccessKeySecret)
	_result, _err = dysmsapi.NewClient(config)
	return _result, _err
}
