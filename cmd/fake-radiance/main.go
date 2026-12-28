// Command fake-radiance serves canned speech, translations and a tone for local development.
package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/maxexcloo/talk/internal/radiancefake"
)

func main() {
	address := flag.String("listen", "127.0.0.1:8000", "HTTP address")
	load := flag.Duration("load", 0, "how long each model takes to load when first asked for")
	flag.Parse()
	server := &http.Server{Addr: *address, Handler: &radiancefake.Server{LoadTime: *load}, ReadHeaderTimeout: 5 * time.Second}
	slog.Info("Fake Radiance", "address", *address)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("Fake Radiance", "error", err)
		os.Exit(1)
	}
}
