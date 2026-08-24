package config

import "flag"

// Config contains the runtime settings used by the service and smoke test.
type Config struct {
	Addr      string
	DBPath    string
	SmokeTest bool
}

// Parse reads the small, portable command-line contract used by Docker and local runs.
func Parse(args []string) Config {
	fs := flag.NewFlagSet("wasmcap", flag.ContinueOnError)
	cfg := Config{Addr: ":8080", DBPath: "wasmcap.db"}
	fs.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP listen address")
	fs.StringVar(&cfg.DBPath, "db", cfg.DBPath, "SQLite database path")
	fs.BoolVar(&cfg.SmokeTest, "smoke-test", false, "run the offline end-to-end self-check")
	_ = fs.Parse(args)
	return cfg
}
