package conf

import (
	"log"

	envz "github.com/caarlos0/env/v11"
)

type Env struct {
	AppPort       string `env:"APP_PORT,required"`
	ValkeyService string `env:"VALKEY_SERVICE,required"`
	ValkeyAddress string `env:"VALKEY_ADDR,required"`
	AppVersion    string `env:"APP_VERSION"`
}

func (e *Env) Parse() {
	if err := envz.Parse(e); err != nil {
		log.Fatalf("ERROR: cant parse ENV: %v", err)
	}
}
