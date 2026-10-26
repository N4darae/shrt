package config_test

import (
	"strings"
	"testing"

	"github.com/N4darae/shrt/config"
)

func TestOnlyLoopbackAndAllowedHostsAreSentTo(t *testing.T) {
	allowed := []config.Target{
		{BaseURL: "http://127.0.0.1:8080"},
		{BaseURL: "http://localhost:8080"},
		{BaseURL: "http://[::1]:8080"},
		{BaseURL: "http://LOCALHOST.:8080"},
		{BaseURL: "http://127.0.0.2:8080"},
		{BaseURL: "http://0.0.0.0:8080"},
		{BaseURL: "http://[::1%25lo]:8080"},
		{BaseURL: "https://staging.example.test", AllowHosts: []string{"https://staging.example.test/"}},
		{BaseURL: "https://staging.example.test.", AllowHosts: []string{"Staging.Example.Test"}},
		{BaseURL: "https://[2001:DB8::1]", AllowHosts: []string{"[2001:db8:0::1]:443"}},
		{BaseURL: "https://Staging.Example.test", AllowHosts: []string{"staging.example.test"}},
		{BaseURL: "https://staging.example.test:8443", AllowHosts: []string{"staging.example.test:9999"}},
		{BaseURL: "http://127.0.0.1:8080", HostOverride: "staging.example.test", AllowHosts: []string{"staging.example.test"}},
	}
	for _, target := range allowed {
		if err := target.HostRefusal(); err != nil {
			t.Errorf("%+v: want it allowed, got %v", target, err)
		}
	}
	refused := map[string]config.Target{
		"target.base_url":      {BaseURL: "https://api.example.test", AllowHosts: []string{"staging.example.test"}},
		"target.host_override": {BaseURL: "http://127.0.0.1:8080", HostOverride: "api.example.test:443"},
	}
	for _, base := range []string{"http://api.example.test.localhost", "http://localhost.example.test", "http://127.0.0.1.nip.io", "http://localhost@api.example.test"} {
		if err := (config.Target{BaseURL: base}).HostRefusal(); err == nil {
			t.Errorf("%s: a name only resolves to this machine if DNS says so, want it refused", base)
		}
	}
	for key, target := range refused {
		err := target.HostRefusal()
		if err == nil || !strings.Contains(err.Error(), key+" names api.example.test") ||
			!strings.Contains(err.Error(), "allow_hosts: [api.example.test]") {
			t.Errorf("%+v: want a refusal naming %s and the line to add, got %v", target, key, err)
		}
	}
}
