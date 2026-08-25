package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"task230-wasmcap/internal/config"
	"task230-wasmcap/internal/demo"
	"task230-wasmcap/internal/httpapi"
	"task230-wasmcap/internal/service"
	"task230-wasmcap/internal/store"
)

func main() {
	cfg := config.Parse(os.Args[1:])
	if cfg.SmokeTest {
		res, err := demo.Run(context.Background())
		if err != nil {
			log.Fatal(err)
		}
		b, _ := json.Marshal(res)
		fmt.Printf("smoke test passed: %s\n", b)
		return
	}
	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	svc := service.New(st)
	if err := svc.Recover(context.Background()); err != nil {
		log.Fatal(err)
	}
	log.Printf("wasmcap listening on %s", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, httpapi.New(svc)); err != nil {
		log.Fatal(err)
	}
}
