package localdev

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

// Run owns the local HTTPS listener and only the REST child it starts.
// Cancellation or either server exiting closes the listener and reaps the child.
func Run(ctx context.Context, cfg Config) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	certificate, err := tls.LoadX509KeyPair(cfg.CertificateFile, cfg.KeyFile)
	if err != nil {
		return fmt.Errorf("load local HTTPS certificate/key: %w", err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:"+strconv.Itoa(cfg.Port))
	if err != nil {
		return fmt.Errorf("listen on local HTTPS port: %w", err)
	}
	defer listener.Close()
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.ResponseHeaderTimeout = 15 * time.Second
	defer transport.CloseIdleConnections()
	server := &http.Server{
		Handler:           NewHandler(cfg.UpstreamPort, transport),
		TLSConfig:         &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{certificate}},
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	defer server.Close()
	var child *exec.Cmd
	var childDone chan error
	if cfg.Binary != "" {
		output := &startupOutput{output: os.Stdout, port: cfg.Port}
		child = exec.Command(cfg.Binary)
		child.Stdout, child.Stderr, child.Stdin = output, os.Stderr, os.Stdin
		if err := child.Start(); err != nil {
			return fmt.Errorf("start local REST binary: %w", err)
		}
		childDone = make(chan error, 1)
		go func() { childDone <- errors.Join(child.Wait(), output.flush()) }()
	}
	serverDone := make(chan error, 1)
	go func() { serverDone <- server.Serve(tls.NewListener(listener, server.TLSConfig)) }()
	if cfg.Binary == "" {
		fmt.Printf("⏪ reverse proxy at https://localhost:%d (port %d)\n", cfg.Port, cfg.Port)
	}
	var runErr error
	select {
	case <-ctx.Done():
	case runErr = <-childDone:
		childDone = nil
	case runErr = <-serverDone:
		serverDone = nil
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if childDone != nil {
		_ = child.Process.Signal(syscall.SIGTERM)
	}
	if err := server.Shutdown(shutdownCtx); err != nil {
		runErr = errors.Join(runErr, err)
		_ = server.Close()
	}
	if childDone != nil {
		select {
		case <-childDone:
		case <-shutdownCtx.Done():
			_ = child.Process.Kill()
			<-childDone
			runErr = errors.Join(runErr, fmt.Errorf("local REST shutdown exceeded 15 seconds"))
		}
	}
	if serverDone != nil {
		<-serverDone
	}
	if runErr == http.ErrServerClosed {
		return nil
	}
	return runErr
}
