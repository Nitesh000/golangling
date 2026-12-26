// viper1: viper: config from everywhere
//
// A service has settings with sensible defaults, a config file overrides them,
// and environment variables beat both. viper merges all of that.
//
// YOUR TASK: write Load. It reads YAML and applies this order, strongest last:
//
//	default   port 8080, db.host localhost, db.name app
//	file      port: 9000
//	env       APP_PORT, APP_DB_HOST, APP_DB_NAME
//
// Check it:  go run . check viper1
// Stuck?     go run . hint viper1

package viper1

import "io"

type Config struct {
	Port int
	DB   struct {
		Host string
		Name string
	}
}

func Load(yaml io.Reader) (Config, error) {
	// TODO
	return Config{}, nil
}
