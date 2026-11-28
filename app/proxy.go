//go:build windows

package main

import (
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// proxySistema čita proxy postavljen u Windowsu (Internet Options / IE),
// jer ga Go sam ne koristi. Ako proxy nije postavljen, koriste se varijable
// okruženja (HTTPS_PROXY), a inače direktna veza. PAC skripte nisu podržane.
func proxySistema() func(*http.Request) (*url.URL, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER,
		`Software\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE)
	if err != nil {
		return http.ProxyFromEnvironment
	}
	defer k.Close()
	ukljucen, _, err := k.GetIntegerValue("ProxyEnable")
	if err != nil || ukljucen == 0 {
		return http.ProxyFromEnvironment
	}
	server, _, err := k.GetStringValue("ProxyServer")
	if err != nil || strings.TrimSpace(server) == "" {
		return http.ProxyFromEnvironment
	}
	izuzeci, _, _ := k.GetStringValue("ProxyOverride")
	adresa := izaberiProxy(server)
	if adresa == "" {
		return http.ProxyFromEnvironment
	}
	if !strings.Contains(adresa, "://") {
		adresa = "http://" + adresa
	}
	u, err := url.Parse(adresa)
	if err != nil {
		return http.ProxyFromEnvironment
	}
	return func(r *http.Request) (*url.URL, error) {
		if zaobidji(r.URL.Hostname(), izuzeci) {
			return nil, nil
		}
		return u, nil
	}
}

// izaberiProxy iz "host:port" ili "http=h:p;https=h:p;..." bira proxy za HTTPS.
func izaberiProxy(server string) string {
	if !strings.Contains(server, "=") {
		return strings.TrimSpace(server)
	}
	var http string
	for _, dio := range strings.Split(server, ";") {
		kv := strings.SplitN(strings.TrimSpace(dio), "=", 2)
		if len(kv) != 2 {
			continue
		}
		switch strings.ToLower(kv[0]) {
		case "https":
			return strings.TrimSpace(kv[1])
		case "http":
			http = strings.TrimSpace(kv[1])
		}
	}
	return http
}

func zaobidji(host, izuzeci string) bool {
	host = strings.ToLower(host)
	for _, iz := range strings.Split(izuzeci, ";") {
		iz = strings.ToLower(strings.TrimSpace(iz))
		switch {
		case iz == "":
		case iz == "<local>":
			if !strings.Contains(host, ".") {
				return true
			}
		case strings.HasPrefix(iz, "*"):
			if strings.HasSuffix(host, strings.TrimPrefix(iz, "*")) {
				return true
			}
		case host == iz:
			return true
		}
	}
	return false
}
