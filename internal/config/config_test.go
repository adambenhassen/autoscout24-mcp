package config_test

import (
	"testing"
	"time"

	"github.com/adambenhassen/autoscout24-mcp/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := config.Load(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Market != "de" || cfg.Timeout != 30*time.Second {
		t.Fatalf("bad defaults: %+v", cfg)
	}
	if len(cfg.Fetchers) != 2 || cfg.Fetchers[0] != "http" || cfg.Fetchers[1] != "camoufox" {
		t.Fatalf("bad fetchers: %v", cfg.Fetchers)
	}
}

func TestLoadRejectsBadMarket(t *testing.T) {
	env := map[string]string{"AS24_MARKET": "xx"}
	if _, err := config.Load(func(k string) string { return env[k] }); err == nil {
		t.Fatal("want error for bad market")
	}
}

func TestLoadRejectsBadFetcher(t *testing.T) {
	env := map[string]string{"AS24_FETCHERS": "http,teleport"}
	if _, err := config.Load(func(k string) string { return env[k] }); err == nil {
		t.Fatal("want error for bad fetcher")
	}
}

func TestLoadOverrides(t *testing.T) {
	env := map[string]string{
		"AS24_MARKET":   "it",
		"AS24_FETCHERS": "camoufox,http",
		"AS24_TIMEOUT":  "5s",
	}
	cfg, err := config.Load(func(k string) string { return env[k] })
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Market != "it" || cfg.Timeout != 5*time.Second {
		t.Fatalf("bad overrides: %+v", cfg)
	}
	if len(cfg.Fetchers) != 2 || cfg.Fetchers[0] != "camoufox" || cfg.Fetchers[1] != "http" {
		t.Fatalf("bad fetchers: %v", cfg.Fetchers)
	}
}

func TestLoadAcceptsBelgianMarkets(t *testing.T) {
	for _, m := range []string{"be-nl", "be-fr"} {
		cfg, err := config.Load(func(k string) string {
			if k == "AS24_MARKET" {
				return m
			}
			return ""
		})
		if err != nil || cfg.Market != m {
			t.Fatalf("%s: cfg=%+v err=%v", m, cfg, err)
		}
	}
}

func TestLoadRejectsBareBelgium(t *testing.T) {
	env := map[string]string{"AS24_MARKET": "be"}
	if _, err := config.Load(func(k string) string { return env[k] }); err == nil {
		t.Fatal("want error for be without locale")
	}
}
