package main

import (
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"runtime"
	"slices"
	"strings"
	"time"
)

var page = template.Must(template.New("page").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Go on Cloud Foundry</title>
  <style>
    body { font-family: sans-serif; max-width: 40rem; margin: 2rem auto; padding: 0 1rem; }
    th { text-align: left; padding-right: 1rem; }
  </style>
</head>
<body>
  <h1>Hello from Go on Cloud Foundry</h1>
  <p>Grüße · こんにちは · 👋</p>
  <table>
    {{range .}}<tr><th>{{.Label}}</th><td>{{or .Value "-"}}</td></tr>
    {{end}}
  </table>
</body>
</html>
`))

type row struct{ Label, Value string }

// newHandler returns the app's routes for a server listening on port.
// exit is called by /exit; tests replace os.Exit with a stub.
func newHandler(port string, started time.Time, getenv func(string) string, environ func() []string, exit func(int)) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		info := appInfo(getenv)
		rows := []row{
			{"Buildpack", "Go"},
			{"App name", info.Name},
			{"App URIs", info.URIs},
			{"Space", info.Space},
			{"Instance index", info.Index},
			{"Memory limit", megabytes(info.MemoryLimit)},
			{"Disk limit", megabytes(info.DiskLimit)},
			{"Go version", runtime.Version()},
			{"Port", port},
			{"Uptime", time.Since(started).Round(time.Second).String()},
		}
		if service, ok := firstService(getenv); ok {
			rows = append(rows, row{"Service", service.Label}, row{"Service name", service.Name}, row{"Service plan", service.Plan})
		} else {
			rows = append(rows, row{"Services", "No services are bound to this app."})
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, rows); err != nil {
			slog.Error("rendering page", "error", err)
		}
	})

	mux.HandleFunc("GET /index", func(w http.ResponseWriter, r *http.Request) {
		text(w, getenv("CF_INSTANCE_INDEX"))
	})

	mux.HandleFunc("GET /port", func(w http.ResponseWriter, r *http.Request) {
		text(w, port)
	})

	// /env lists the environment variables, without the credentials of bound
	// services in VCAP_SERVICES.
	mux.HandleFunc("GET /env", func(w http.ResponseWriter, r *http.Request) {
		vars := slices.Sorted(slices.Values(environ()))
		for i, v := range vars {
			if strings.HasPrefix(v, "VCAP_SERVICES=") {
				vars[i] = "VCAP_SERVICES=[redacted]"
			}
		}
		text(w, strings.Join(vars, "\n"))
	})

	// /exit stops the instance with exit status 1, so Cloud Foundry reports a
	// crash and restarts it.
	mux.HandleFunc("GET /exit", func(w http.ResponseWriter, r *http.Request) {
		text(w, "Shutting down instance "+getenv("CF_INSTANCE_INDEX"))
		go func() {
			time.Sleep(100 * time.Millisecond)
			slog.Info("exiting on request to /exit")
			exit(1)
		}()
	})

	return logRequests(mux)
}

func text(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, body)
}

func megabytes(mb int) string {
	if mb == 0 {
		return ""
	}
	return fmt.Sprintf("%dM", mb)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Info("request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
