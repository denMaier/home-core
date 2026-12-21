package homecore

import (
	"net"
	"strings"
	"time"
)

// Route is the subset of a proxy rule/router the homepage cares about.
type Route struct {
	Domain   string   `json:"domain"`
	Aliases  []string `json:"aliases,omitempty"`
	Upstream string   `json:"upstream,omitempty"`
	Router   string   `json:"router,omitempty"`
	Provider string   `json:"provider,omitempty"`
	Tags     []string `json:"tags,omitempty"`
	Disabled bool     `json:"disabled,omitempty"`
}

// RouteProvider supplies live proxy routes to the homepage.
type RouteProvider interface {
	Routes() []Route
	Sync() error
	Status() (time.Time, error)
}

// IsLinkableDomain filters out rules a browser cannot open directly, like wildcards or bare IPs.
func IsLinkableDomain(d string) bool {
	if d == "" || strings.ContainsAny(d, "*/ ") {
		return false
	}
	host := d
	if h, _, err := net.SplitHostPort(d); err == nil {
		host = h
	}
	return net.ParseIP(host) == nil
}
