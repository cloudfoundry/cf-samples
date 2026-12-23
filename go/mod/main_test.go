package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

const vcapApplication = `{"application_name":"go-mod","application_uris":["go-mod.example.com"],"space_name":"dev","limits":{"mem":128,"disk":1024}}`

const vcapServices = `{"p-mysql":[{"label":"p-mysql","name":"my-db","plan":"small","credentials":{"password":"secret"}}]}`

func env(vars map[string]string) func(string) string {
	return func(key string) string { return vars[key] }
}

func TestAppInfo(t *testing.T) {
	got := appInfo(env(map[string]string{"VCAP_APPLICATION": vcapApplication, "CF_INSTANCE_INDEX": "0"}))
	want := AppInfo{Name: "go-mod", URIs: "go-mod.example.com", Space: "dev", Index: "0", MemoryLimit: 128, DiskLimit: 1024}
	if got != want {
		t.Errorf("appInfo() = %+v, want %+v", got, want)
	}
}

func TestAppInfoToleratesMissingOrInvalidJSON(t *testing.T) {
	for _, value := range []string{"", "not json"} {
		if got := appInfo(env(map[string]string{"VCAP_APPLICATION": value})); got != (AppInfo{}) {
			t.Errorf("appInfo(%q) = %+v, want empty", value, got)
		}
	}
}

func TestFirstService(t *testing.T) {
	got, ok := firstService(env(map[string]string{"VCAP_SERVICES": vcapServices}))
	if want := (Service{Label: "p-mysql", Name: "my-db", Plan: "small"}); !ok || got != want {
		t.Errorf("firstService() = %+v, %v, want %+v", got, ok, want)
	}
	for _, value := range []string{"", "{}", "not json"} {
		if _, ok := firstService(env(map[string]string{"VCAP_SERVICES": value})); ok {
			t.Errorf("firstService(%q) found a service", value)
		}
	}
}

func TestListenPorts(t *testing.T) {
	tests := []struct {
		flag, env string
		want      []string
	}{
		{"", "", []string{"8080"}},
		{"", "3000", []string{"3000"}},
		{"7777, 8888", "3000", []string{"7777", "8888"}},
	}
	for _, tt := range tests {
		if got := listenPorts(tt.flag, tt.env); !slices.Equal(got, tt.want) {
			t.Errorf("listenPorts(%q, %q) = %v, want %v", tt.flag, tt.env, got, tt.want)
		}
	}
}

type testApp struct {
	server *httptest.Server
	exited chan int
}

func newTestApp(t *testing.T, vars map[string]string) testApp {
	exited := make(chan int, 1)
	environ := func() []string {
		var list []string
		for k, v := range vars {
			list = append(list, k+"="+v)
		}
		return list
	}
	server := httptest.NewServer(newHandler("8080", time.Now(), env(vars), environ, func(code int) { exited <- code }))
	t.Cleanup(server.Close)
	return testApp{server, exited}
}

func (a testApp) get(t *testing.T, path string) (*http.Response, string) {
	t.Helper()
	res, err := http.Get(a.server.URL + path)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return res, string(body)
}

func TestPage(t *testing.T) {
	app := newTestApp(t, map[string]string{"VCAP_APPLICATION": vcapApplication, "CF_INSTANCE_INDEX": "0"})
	res, body := app.get(t, "/")
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}
	if ct := res.Header.Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", ct)
	}
	for _, want := range []string{
		"Hello from Go on Cloud Foundry",
		"Grüße · こんにちは · 👋",
		"go-mod.example.com",
		"<tr><th>Memory limit</th><td>128M</td></tr>",
		"No services are bound to this app.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page does not contain %q", want)
		}
	}
}

func TestPageShowsDashForMissingValues(t *testing.T) {
	_, body := newTestApp(t, nil).get(t, "/")
	if !strings.Contains(body, "<tr><th>App name</th><td>-</td></tr>") {
		t.Errorf("missing app name not shown as -:\n%s", body)
	}
}

func TestIndexAndPort(t *testing.T) {
	app := newTestApp(t, map[string]string{"CF_INSTANCE_INDEX": "2"})
	if _, body := app.get(t, "/index"); body != "2\n" {
		t.Errorf("/index = %q", body)
	}
	if _, body := app.get(t, "/port"); body != "8080\n" {
		t.Errorf("/port = %q", body)
	}
}

func TestEnvRedactsServiceCredentials(t *testing.T) {
	app := newTestApp(t, map[string]string{"VCAP_SERVICES": vcapServices, "PORT": "8080"})
	_, body := app.get(t, "/env")
	if strings.Contains(body, "secret") || !strings.Contains(body, "VCAP_SERVICES=[redacted]") {
		t.Errorf("/env does not redact VCAP_SERVICES:\n%s", body)
	}
	if !strings.Contains(body, "PORT=8080") {
		t.Errorf("/env does not list PORT:\n%s", body)
	}
}

func TestExit(t *testing.T) {
	app := newTestApp(t, nil)
	if res, _ := app.get(t, "/exit"); res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", res.StatusCode)
	}
	select {
	case code := <-app.exited:
		if code != 1 {
			t.Errorf("exit code = %d, want 1", code)
		}
	case <-time.After(time.Second):
		t.Error("/exit did not exit")
	}
}

func TestUnknownPath(t *testing.T) {
	if res, _ := newTestApp(t, nil).get(t, "/nope"); res.StatusCode != http.StatusNotFound {
		t.Errorf("status = %d, want 404", res.StatusCode)
	}
}
