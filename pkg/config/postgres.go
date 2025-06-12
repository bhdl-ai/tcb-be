package config

import "fmt"

type Postgres struct {
	Host     string `mapstructure:"POSTGRES_HOST"`
	Port     string `mapstructure:"POSTGRES_PORT"`
	User     string `mapstructure:"POSTGRES_USER"`
	Password string `mapstructure:"POSTGRES_PASSWORD"`
	DB       string `mapstructure:"POSTGRES_DB"`
	Debug    bool   `mapstructure:"POSTGRES_DEBUG"`
}

func (p Postgres) DSN() string {
	return fmt.Sprintf("postgresql://%v:%v@%v:%v/%v", p.User, p.Password, p.Host, p.Port, p.DB)
}
