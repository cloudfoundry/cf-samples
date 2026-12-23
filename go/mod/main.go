// Command cf-sample-go-mod is a small web app for the Cloud Foundry Go buildpack.
package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	ports := flag.String("ports", "", "comma-separated ports to listen on (default: $PORT, or 8080)")
	flag.Parse()

	started := time.Now()
	errs := make(chan error)
	for _, port := range listenPorts(*ports, os.Getenv("PORT")) {
		handler := newHandler(port, started, os.Getenv, os.Environ, os.Exit)
		go func() {
			slog.Info("listening", "port", port)
			errs <- http.ListenAndServe(":"+port, handler)
		}()
	}
	// A server only returns on error, e.g. when its port is in use.
	slog.Error("server stopped", "error", <-errs)
	os.Exit(1)
}

// listenPorts returns the ports from -ports, else PORT, else 8080.
func listenPorts(flagValue, envPort string) []string {
	value := flagValue
	if value == "" {
		value = envPort
	}
	if value == "" {
		value = "8080"
	}
	var ports []string
	for _, port := range strings.Split(value, ",") {
		if port = strings.TrimSpace(port); port != "" {
			ports = append(ports, port)
		}
	}
	return ports
}
