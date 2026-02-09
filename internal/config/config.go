package config

import "os"

type Config struct {
	Env                string
	DatabaseURL        string
	RedisURL           string
	ObjectStoreBucket  string
	RemoteOKEnabled    bool
	GreenhouseBoards   []string
	LeverSites         []string
	AshbyJobBoards     []string
	LinkedInPartnerKey string
	IndeedPartnerKey   string
}

func Load() *Config {
	return &Config{
		Env:             "dev",
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		RemoteOKEnabled: true,
	}
}
