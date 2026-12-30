package bootstrap

import (
	"net/url"
	"os"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type shareReverb struct{}

func (shareReverb) Handle(r *web.Request, next web.Next) *web.Response {
	cfg := config.From(r)
	connectionName := cfg.Broadcasting.Connection
	conn, ok := cfg.Broadcasting.Connections[connectionName]
	if !ok || conn.Key == "" {
		conn, ok = cfg.Broadcasting.Connections["reverb"]
	}
	if ok && conn.Key != "" && conn.Driver == "reverb" {
		host, port, scheme := parseBroadcastURL(conn.URL)

		reverbHost := strings.TrimSpace(os.Getenv("VITE_REVERB_HOST"))
		reverbPort := strings.TrimSpace(os.Getenv("VITE_REVERB_PORT"))
		reverbScheme := strings.TrimSpace(os.Getenv("VITE_REVERB_SCHEME"))

		pusherHost := strings.TrimSpace(os.Getenv("VITE_PUSHER_HOST"))
		if reverbHost == "" && pusherHost != "" && (connectionName == "pusher" || isLocalHost(host)) {
			reverbHost = pusherHost
			if reverbPort == "" {
				reverbPort = strings.TrimSpace(os.Getenv("VITE_PUSHER_PORT"))
			}
			if reverbScheme == "" {
				reverbScheme = strings.TrimSpace(os.Getenv("VITE_PUSHER_SCHEME"))
			}
		}

		if reverbHost != "" {
			host = reverbHost
		}
		if reverbPort != "" {
			port = reverbPort
		}
		if reverbScheme != "" {
			scheme = reverbScheme
		}

		inertia.ViewData(r, "reverb", map[string]string{
			"key":    conn.Key,
			"host":   host,
			"port":   port,
			"scheme": scheme,
		})
	}

	return next(r)
}

func parseBroadcastURL(raw string) (host, port, scheme string) {
	host, port, scheme = "localhost", "8080", "http"
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return host, port, scheme
	}
	if parsed.Hostname() != "" {
		host = parsed.Hostname()
	}
	if parsed.Scheme != "" {
		scheme = parsed.Scheme
	}
	if p := parsed.Port(); p != "" {
		port = p
	} else if scheme == "https" {
		port = "443"
	} else {
		port = "80"
	}

	return host, port, scheme
}

func isLocalHost(host string) bool {
	switch strings.ToLower(host) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}

	return false
}
