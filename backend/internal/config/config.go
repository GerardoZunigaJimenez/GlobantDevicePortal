package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	defaultPort = "8080"
	dateLayout  = "2006-01-02"
)

type Config struct {
	Port string
	AsOf string // YYYY-MM-DD
}

func Load() (Config, error) {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = defaultPort
	}

	asOf := strings.TrimSpace(os.Getenv("AS_OF"))
	if asOf == "" {
		// Default Value;
		asOf = time.Now().Format(dateLayout)
	} else {
		if _, err := time.Parse(dateLayout, asOf); err != nil {
			return Config{}, fmt.Errorf("invalid AS_OF %q: expected YYYY-MM-DD", asOf)
		}
	}

	return Config{
		Port: port,
		AsOf: asOf,
	}, nil
}
