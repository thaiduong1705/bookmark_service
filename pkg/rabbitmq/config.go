package rabbitmq

import "github.com/kelseyhightower/envconfig"

type config struct {
	Address string `envconfig:"RABBITMQ_ADDRESS" default:"localhost:5672"`
	User    string `envconfig:"RABBITMQ_DEFAULT_USER" default:"guest"`
	Pass    string `envconfig:"RABBITMQ_DEFAULT_PASS" default:"guest"`
}

func newConfig(envPrefix string) (*config, error) {
	cfg := &config{}
	err := envconfig.Process(envPrefix, cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}
