package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)

	httpServer := server.InintServer(logger)

	if err := httpServer.Http.ListenAndServe(); err != nil {
		logger.Fatalf("failed start server: %v", err)
	}
}
