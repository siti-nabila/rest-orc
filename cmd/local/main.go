// Command local runs the loopback HTTPS proxy, optionally with the REST binary.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/siti-nabila/rest-orc/internal/localdev"
)

func main() {
	cfg, err := localdev.Load(os.LookupEnv)
	if err != nil {
		log.Fatal(err)
	}
	flag.StringVar(&cfg.CertificateFile, "cert", cfg.CertificateFile, "Existing trusted localhost certificate PEM")
	flag.StringVar(&cfg.KeyFile, "key", cfg.KeyFile, "Corresponding private key PEM")
	flag.IntVar(&cfg.Port, "port", cfg.Port, "Loopback HTTPS port")
	flag.IntVar(&cfg.UpstreamPort, "upstream-port", cfg.UpstreamPort, "Loopback REST HTTP port")
	flag.StringVar(&cfg.Binary, "app", "", "REST binary to start and stop with the proxy (optional)")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := localdev.Run(ctx, cfg); err != nil {
		log.Printf("local development stopped: %v", err)
		os.Exit(1)
	}
}
