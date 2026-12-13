package config

import (
	"errors"
	"fmt"

	"github.com/creasty/defaults"
	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

type PorkdnsConfig struct {
	*viper.Viper `mapstructure:"-"`

	ApiKey       string `mapstructure:"api_key"`
	SecretApiKey string `mapstructure:"secret_api_key"`
}

func New() *PorkdnsConfig {
	cfg := &PorkdnsConfig{Viper: viper.New()}
	_ = defaults.Set(cfg)
	return cfg
}

func (c *PorkdnsConfig) ReadConfig(configFile string) error {
	c.SetConfigName(".porkdns")
	c.SetConfigType("yaml")
	c.AddConfigPath(".")
	c.AddConfigPath("$HOME")
	c.SetEnvPrefix("PORKDNS")
	c.AutomaticEnv()

	envFile := c.GetString("config_file")
	if configFile != "" {
		// This path means that `--config-fiile <file>` was supplied.
		// Therefore, we want to prefer it over the environment.
		c.SetConfigFile(configFile)
	} else if envFile != "" {
		// Fallback to the file specified by `PORKDNS_CONFIG_FILE`.
		c.SetConfigFile(envFile)
	}

	err := c.ReadInConfig()
	if err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if errors.As(err, &configFileNotFoundError) {
			return nil
		}
		return fmt.Errorf("unable to read configuration file: %w", err)
	}

	err = c.Unmarshal(c)
	if err != nil {
		return fmt.Errorf("unable to unmarshal configuration: %w", err)
	}

	return nil
}

func (c *PorkdnsConfig) GenerateCurrentYaml() (string, error) {
	encodedData := map[string]any{}
	err := mapstructure.Decode(c, &encodedData)
	if err != nil {
		return "", fmt.Errorf("unable to encode configuration: %w", err)
	}

	data, err := yaml.Marshal(encodedData)
	if err != nil {
		return "", fmt.Errorf("unable to marshal to yaml: %w", err)
	}

	return string(data), nil
}

func (c *PorkdnsConfig) GenerateDefaultYaml() (string, error) {
	defaultConfig := PorkdnsConfig{}
	err := defaults.Set(&defaultConfig)
	if err != nil {
		return "", fmt.Errorf("unable to generate default config: %w", err)
	}

	// We decode to a generic interface in order to rename the struct fields
	// according to the `mapstructure` tag.
	var encoded map[string]any
	err = mapstructure.Decode(defaultConfig, &encoded)
	if err != nil {
		return "", fmt.Errorf("unable to decode configuration: %w", err)
	}

	yamlEncoded, err := yaml.Marshal(encoded)
	if err != nil {
		return "", fmt.Errorf("unable to encode configuration to yaml: %w", err)
	}

	return string(yamlEncoded), nil
}

func (c *PorkdnsConfig) ValidateConfig() (bool, []error) {
	errs := make([]error, 0)

	if c.GetString("api_key") == "" {
		errs = append(errs, errors.New("api_key must be defined"))
	}
	if c.GetString("secret_api_key") == "" {
		errs = append(errs, errors.New("secrete_api_key must be defined"))
	}

	return len(errs) > 0, errs
}
