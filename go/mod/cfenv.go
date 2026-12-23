package main

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

// AppInfo is the part of the environment Cloud Foundry provides that the page shows.
type AppInfo struct {
	Name        string
	URIs        string
	Space       string
	Index       string
	MemoryLimit int
	DiskLimit   int
}

// Service is a service instance bound to the app.
type Service struct {
	Label string `json:"label"`
	Name  string `json:"name"`
	Plan  string `json:"plan"`
}

// appInfo reads VCAP_APPLICATION and CF_INSTANCE_INDEX. Missing or invalid
// values leave the fields empty.
func appInfo(getenv func(string) string) AppInfo {
	var app struct {
		Name   string   `json:"application_name"`
		URIs   []string `json:"application_uris"`
		Space  string   `json:"space_name"`
		Limits struct {
			Mem  int `json:"mem"`
			Disk int `json:"disk"`
		} `json:"limits"`
	}
	_ = json.Unmarshal([]byte(getenv("VCAP_APPLICATION")), &app)
	return AppInfo{
		Name:        app.Name,
		URIs:        strings.Join(app.URIs, ", "),
		Space:       app.Space,
		Index:       getenv("CF_INSTANCE_INDEX"),
		MemoryLimit: app.Limits.Mem,
		DiskLimit:   app.Limits.Disk,
	}
}

// firstService returns a service bound to the app, if any: the first instance
// of the first service offering in alphabetical order, so the page is stable.
func firstService(getenv func(string) string) (Service, bool) {
	var services map[string][]Service
	if json.Unmarshal([]byte(getenv("VCAP_SERVICES")), &services) != nil {
		return Service{}, false
	}
	for _, offering := range slices.Sorted(maps.Keys(services)) {
		if instances := services[offering]; len(instances) > 0 {
			return instances[0], true
		}
	}
	return Service{}, false
}
