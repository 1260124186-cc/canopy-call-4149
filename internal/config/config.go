package config

import "time"

type Config struct {
	Address           string
	ReadHeaderTimeout time.Duration
	MaxBodyBytes      int64
}

func Load(getenv func(string) string) Config {
	addr := getenv("CANOPY_CALL_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	return Config{Address: addr, ReadHeaderTimeout: 5 * time.Second, MaxBodyBytes: 1 << 20}
}
