package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"jotxt/internal/httpapi"
	"jotxt/internal/secure"
	"jotxt/internal/store"
	"jotxt/internal/version"
)

//go:embed all:web
var embeddedWeb embed.FS

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envBool(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func main() {
	dataDir := env("JOTXT_DATA_DIR", "./data")
	addr := flag.String("addr", env("JOTXT_ADDR", ":58680"), "HTTP listen address")
	dbPath := flag.String("db", env("JOTXT_DB", filepath.Join(dataDir, "jotxt.db")), "path to the SQLite database")
	flag.Parse()

	logger := log.New(os.Stdout, "jotxt ", log.LstdFlags)

	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		logger.Fatalf("create data directory: %v", err)
	}
	filesDir := filepath.Join(dataDir, "files")
	if err := os.MkdirAll(filesDir, 0o750); err != nil {
		logger.Fatalf("create files directory: %v", err)
	}
	secret, err := secure.LoadOrCreateKey(dataDir)
	if err != nil {
		logger.Fatalf("load encryption key: %v", err)
	}

	webFS, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		logger.Fatalf("mount web assets: %v", err)
	}

	db, err := store.Open(*dbPath, secret)
	if err != nil {
		logger.Fatalf("open database: %v", err)
	}
	defer db.Close()

	api, err := httpapi.New(db, webFS, logger, dataDir, filesDir, envBool("JOTXT_TRUST_PROXY"))
	if err != nil {
		logger.Fatalf("initialize http api: %v", err)
	}
	api.AllowPrivateAI = envBool("JOTXT_ALLOW_PRIVATE_AI")

	server := &http.Server{
		Addr:              *addr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		logger.Printf("JOTXT %s listening on %s (data: %s, db: %s)", version.Version, *addr, dataDir, *dbPath)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("serve: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	logger.Println("shutting down")
	_ = server.Close()
}
