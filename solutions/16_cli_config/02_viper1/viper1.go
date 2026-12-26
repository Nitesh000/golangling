// viper1: viper: config from everywhere (one possible solution)

package viper1

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Port int
	DB   struct {
		Host string
		Name string
	}
}

func Load(yaml io.Reader) (Config, error) {
	v := viper.New()
	v.SetDefault("port", 8080)
	v.SetDefault("db.host", "localhost")
	v.SetDefault("db.name", "app")

	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	v.SetConfigType("yaml")
	if err := v.ReadConfig(yaml); err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	return cfg, nil
}
