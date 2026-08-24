// Command signlang is the entry point of the sign-language video action-boundary
// annotation workbench. It supports --smoke-test for offline self-checking
// (used by the Docker build gates) and a long-running HTTP mode that also serves
// the annotation single-page UI at the root path.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"task230-signlang/internal/config"
	"task230-signlang/internal/demo"
	"task230-signlang/internal/httpapi"
	"task230-signlang/internal/service"
	"task230-signlang/internal/store"
	"task230-signlang/internal/webui"
)

func main() {
	cfg := config.Default()
	smoke := flag.Bool("smoke-test", false, "run embedded end-to-end self-check and exit")
	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP listen address")
	flag.StringVar(&cfg.DBPath, "db", cfg.DBPath, "SQLite database path")
	flag.Parse()
	if err := run(&cfg, *smoke); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(cfg *config.Config, smoke bool) error {
	if smoke {
		res, err := demo.Seed(context.Background())
		if err != nil {
			return err
		}
		fmt.Printf("smoke test passed: sample=%s frames=%d segments=%d opinions=%d adjudications=%d corpus_versions=%d persisted=%v\n",
			res.SampleID, res.Frames, res.Segments, res.Opinions, res.Adjudications, res.CorpusVersions, res.Persisted)
		return nil
	}
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer st.Close()
	svc := service.New(st)
	if err := svc.Recover(context.Background()); err != nil {
		return err
	}
	m := svc.Metrics()
	api := httpapi.New(svc, m)

	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("/", webui.Handler())

	log.Printf("sign-language annotation service listening on %s (db=%s)", cfg.Addr, cfg.DBPath)
	return http.ListenAndServe(cfg.Addr, mux)
}
