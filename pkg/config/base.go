package config

import (
	"github.com/samber/do/v2"
	"github.com/spf13/viper"
)

func NewConfig[T any](di do.Injector) (T, error) {
	var config T
	if err := viper.Unmarshal(&config); err != nil {
		return config, err
	}
	return config, nil
}
