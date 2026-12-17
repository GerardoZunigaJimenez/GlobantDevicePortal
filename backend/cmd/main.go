package main

import (
	"fmt"
	"log"

	"GlobantDevicePortal/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	fmt.Printf("GlobantDevicePortal config loaded -> PORT=%s AS_OF=%s\n", cfg.Port, cfg.AsOf)
}
