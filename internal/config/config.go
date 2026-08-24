package config

import "time"

// Config holds runtime tunables for the sign-language annotation workbench.
type Config struct {
	Addr         string
	DBPath       string
	SmokeTest    bool
	MaxFrameGap  int // max allowed gap (frames) when suggesting candidate spans
	IdleTimeout  time.Duration
}

// Default returns the production default configuration.
func Default() Config {
	return Config{
		Addr:        ":8080",
		DBPath:      "task230-signlang.db",
		MaxFrameGap: 8,
		IdleTimeout: 30 * time.Second,
	}
}
