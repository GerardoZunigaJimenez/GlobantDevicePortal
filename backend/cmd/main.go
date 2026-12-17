package main

import (
	"log"

	"GlobantDevicePortal/api"
)

func main() {
	if err := api.Serve(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
