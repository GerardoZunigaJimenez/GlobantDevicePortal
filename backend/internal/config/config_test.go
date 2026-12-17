package config

import (
	"os"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	unsetEnvironmentVariable(t, "PORT")
	unsetEnvironmentVariable(t, "AS_OF")

	beforeLoad := time.Now().Format(dateLayout)
	cfg, err := Load()
	afterLoad := time.Now().Format(dateLayout)
	if err != nil {
		t.Fatalf("Load() returned an unexpected error: %v", err)
	}
	if cfg.Port != defaultPort {
		t.Errorf("Load().Port = %q, want %q", cfg.Port, defaultPort)
	}
	if _, err := time.Parse(dateLayout, cfg.AsOf); err != nil {
		t.Errorf("Load().AsOf = %q is not a local calendar date: %v", cfg.AsOf, err)
	}
	if cfg.AsOf != beforeLoad && cfg.AsOf != afterLoad {
		t.Errorf("Load().AsOf = %q, want current local date %q or %q", cfg.AsOf, beforeLoad, afterLoad)
	}
}

func TestLoadCustomValues(t *testing.T) {
	t.Setenv("PORT", " 9091 ")
	t.Setenv("AS_OF", " 2026-10-21 ")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned an unexpected error: %v", err)
	}
	if cfg.Port != "9091" {
		t.Errorf("Load().Port = %q, want %q", cfg.Port, "9091")
	}
	if cfg.AsOf != "2026-10-21" {
		t.Errorf("Load().AsOf = %q, want %q", cfg.AsOf, "2026-10-21")
	}
}

func TestLoadInvalidAsOf(t *testing.T) {
	tests := []struct {
		name string
		asOf string
	}{
		{name: "slashes", asOf: "2026/10/21"},
		{name: "not a date", asOf: "not-a-date"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("PORT", "8080")
			t.Setenv("AS_OF", test.asOf)

			if _, err := Load(); err == nil {
				t.Fatalf("Load() returned no error for AS_OF %q", test.asOf)
			}
		})
	}
}

func unsetEnvironmentVariable(t *testing.T, name string) {
	t.Helper()

	value, wasSet := os.LookupEnv(name)
	if err := os.Unsetenv(name); err != nil {
		t.Fatalf("Unsetenv(%q) returned an unexpected error: %v", name, err)
	}
	t.Cleanup(func() {
		var err error
		if wasSet {
			err = os.Setenv(name, value)
		} else {
			err = os.Unsetenv(name)
		}
		if err != nil {
			t.Errorf("could not restore environment variable %q: %v", name, err)
		}
	})
}
