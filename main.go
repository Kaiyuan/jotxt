package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"jotxt/internal/httpapi"
	"jotxt/internal/launcher"
	"jotxt/internal/secure"
	"jotxt/internal/store"
	"jotxt/internal/version"
)

//go:embed all:web
var embeddedWeb embed.FS

func runServer(ctx context.Context, rt launcher.RuntimeConfig) error {
	logger := log.New(os.Stdout, "jotxt ", log.LstdFlags)
	if err := os.MkdirAll(rt.DataDir, 0o750); err != nil {
		return fmt.Errorf("create data directory: %w", err)
	}
	filesDir := rt.DataDir + string(os.PathSeparator) + "files"
	if err := os.MkdirAll(filesDir, 0o750); err != nil {
		return fmt.Errorf("create files directory: %w", err)
	}
	secret, err := secure.LoadOrCreateKey(rt.DataDir)
	if err != nil {
		return fmt.Errorf("load encryption key: %w", err)
	}
	webFS, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		return fmt.Errorf("mount web assets: %w", err)
	}
	db, err := store.Open(rt.DBPath, secret)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()
	api, err := httpapi.New(db, webFS, logger, rt.DataDir, filesDir, rt.TrustProxy)
	if err != nil {
		return fmt.Errorf("initialize http api: %w", err)
	}
	api.AllowPrivateAI = rt.AllowPrivateAI

	ln, err := net.Listen("tcp", rt.Addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", rt.Addr, err)
	}
	server := &http.Server{
		Addr:              rt.Addr,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}
	logger.Printf("JOTXT %s listening on %s (data: %s, db: %s)", version.Version, rt.Addr, rt.DataDir, rt.DBPath)

	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(ln)
	}()

	select {
	case <-ctx.Done():
		logger.Println("shutting down")
		_ = server.Close()
		select {
		case err := <-serveErr:
			if err != nil && !errors.Is(err, http.ErrServerClosed) {
				return fmt.Errorf("serve: %w", err)
			}
		case <-time.After(2 * time.Second):
		}
		return nil
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("serve: %w", err)
		}
		return nil
	}
}

func main() {
	var iconPNG []byte
	if webFS, err := fs.Sub(embeddedWeb, "web"); err == nil {
		iconPNG, _ = fs.ReadFile(webFS, "assets/icons/jotxt-icon-charcoal-32.png")
	}
	if code := launcher.Main(runServer, version.Version, iconPNG); code != 0 {
		os.Exit(code)
	}
}
