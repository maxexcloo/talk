// Command talk interprets a conversation between two people over one phone.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/maxexcloo/talk/frontend"
	"github.com/maxexcloo/talk/internal/config"
	"github.com/maxexcloo/talk/internal/radiance"
	"github.com/maxexcloo/talk/internal/web"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(); err != nil {
		slog.Error("Talk", "error", err)
		os.Exit(1)
	}
}

func run() error {
	path := flag.String("config", "config/talk.yaml", "Talk YAML configuration")
	flag.Parse()
	if flag.Arg(0) == "version" {
		fmt.Println(version)
		return nil
	}
	cfg, err := config.Read(*path)
	if err != nil {
		return err
	}
	switch flag.Arg(0) {
	case "":
		return serve(cfg)
	case "healthcheck":
		return healthcheck(cfg)
	}
	return errors.New("usage: talk [--config <talk.yaml>] [healthcheck | version]")
}

func serve(cfg config.Config) error {
	key := os.Getenv(cfg.Radiance.APIKeyEnv)
	if key == "" {
		return fmt.Errorf("set %s to Radiance's key", cfg.Radiance.APIKeyEnv)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app := &web.Server{
		Radiance: &radiance.Client{
			URL: cfg.Radiance.URL, Key: key,
			RecognitionModel: cfg.Radiance.RecognitionModel,
			SpeechModel:      cfg.Radiance.SpeechModel,
			TranslationModel: cfg.Radiance.TranslationModel,
		},
		Idle:  cfg.SessionIdle,
		Files: frontend.Files,
	}
	server := &http.Server{
		Addr:              cfg.Address(),
		Handler:           app.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	context.AfterFunc(ctx, func() {
		timeout, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		_ = server.Shutdown(timeout)
	})
	slog.Info("Talk", "address", "http://"+cfg.Address(), "version", version)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func healthcheck(cfg config.Config) error {
	host := cfg.Server.Host
	if host == "0.0.0.0" {
		cfg.Server.Host = "127.0.0.1"
	} else if host == "::" {
		cfg.Server.Host = "::1"
	}
	client := &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{}}
	res, err := client.Get("http://" + cfg.Address() + "/api/ping")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("Talk ping returned HTTP %d", res.StatusCode)
	}
	return nil
}
