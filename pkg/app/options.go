package app

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"k8s.io/client-go/util/homedir"
	cliflag "k8s.io/component-base/cli/flag"

	"github.com/ashwinyue/monster/pkg/log"
)

const configFlagName = "config"

// CliOptions abstracts configuration options for reading parameters from the
// command line.
type CliOptions interface {
	// Flags returns flags for a specific server by section name.
	Flags() cliflag.NamedFlagSets

	// Complete completes all the required options.
	Complete() error

	// Validate validates all the required options.
	Validate() error
}

var cfgFile string

// AddConfigFlag adds flags for a specific server to the specified FlagSet object.
// It also sets a passed functions to read values from configuration file into viper
// when each cobra command's Execute method is called.
func AddConfigFlag(fs *pflag.FlagSet, name string, watch bool) {
	fs.AddFlag(pflag.Lookup(configFlagName))

	// Enable viper's automatic environment variable parsing. This means
	// that viper will automatically read values corresponding to viper
	// variables from environment variables.
	viper.AutomaticEnv()
	// Set the environment variable prefix. Use the strings.ReplaceAll function
	// to replace hyphens with underscores in the name, and use strings.ToUpper
	// to convert the name to uppercase, then set it as the prefix for environment variables.
	viper.SetEnvPrefix(strings.ReplaceAll(strings.ToUpper(name), "-", "_"))
	// Set the replacement rules for environment variable keys. Use the
	// strings.NewReplacer function to specify replacing periods and hyphens with underscores.
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_", "-", "_")) // old/new,old/new

	// Bind the credential keys explicitly. viper.Unmarshal only sees keys that
	// are registered, so AutomaticEnv alone would leave secrets from the
	// config file in place; these bindings let Compose and Kubernetes inject
	// them without writing them to disk.
	bindCredentialEnv()

	cobra.OnInitialize(func() {
		if cfgFile != "" {
			viper.SetConfigFile(cfgFile)
		} else {
			viper.AddConfigPath(".")

			if names := strings.Split(name, "-"); len(names) > 1 {
				viper.AddConfigPath(filepath.Join(homedir.HomeDir(), "."+names[0]))
				viper.AddConfigPath(filepath.Join("/etc", names[0]))
			}

			viper.SetConfigName(name)
		}

		if err := viper.ReadInConfig(); err != nil {
			log.Debugw("Failed to read configuration file", "file", cfgFile, "err", err)
		}
		log.Debugw("Success to read configuration file", "file", viper.ConfigFileUsed())

		if watch {
			viper.WatchConfig()
			viper.OnConfigChange(func(e fsnotify.Event) {
				log.Debugw("Config file changed", "name", e.Name)
			})
		}
	})
}

func PrintConfig() {
	for _, key := range viper.AllKeys() {
		value := viper.Get(key)
		if log.IsSensitiveKey(key) {
			value = "****"
		}
		log.Debugw(fmt.Sprintf("CFG: %s=%v", key, value))
	}
}

// bindCredentialEnv lets deployments override secrets without writing them to
// a config file. The generic names are shared by every service; the
// MONSTER_-prefixed variants allow a single environment to serve several.
func bindCredentialEnv() {
	bindings := map[string][]string{
		"mysql.password":          {"MYSQL_PASSWORD", "MONSTER_MYSQL_PASSWORD"},
		"redis.password":          {"REDIS_PASSWORD", "MONSTER_REDIS_PASSWORD"},
		"mongo.password":          {"MONGO_PASSWORD", "MONSTER_MONGO_PASSWORD"},
		"jwt.key":                 {"JWT_KEY", "MONSTER_JWT_KEY"},
		"ailiyun.accessKeyId":     {"ALIYUN_ACCESS_KEY_ID", "MONSTER_ALIYUN_ACCESS_KEY_ID"},
		"ailiyun.accessKeySecret": {"ALIYUN_ACCESS_KEY_SECRET", "MONSTER_ALIYUN_ACCESS_KEY_SECRET"},
	}

	for key, envs := range bindings {
		_ = viper.BindEnv(append([]string{key}, envs...)...)
	}
}

func init() {
	pflag.StringVarP(&cfgFile, configFlagName, "c", cfgFile, "Read configuration from specified `FILE`, "+
		"support JSON, TOML, YAML, HCL, or Java properties formats.")
}
