package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"

	sqlite_tables "code/db"
	"code/auth"
	"code/serve"
)

func main() {
	db, err := sqlite_tables.DatabasePrep("secrets.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	modelName := getenvDefault("MODEL_NAME", "gemma")
	startLlama := getenvDefault("START_LLAMA", "1")
	var cmd *os.Process
	if startLlama == "1" {
		proc, err := serve.StartLlamaServer(modelName)
		if err != nil {
			log.Fatalf("Failed to start llama-server: %v", err)
		}
		cmd = proc.Process
		defer func() {
			if cmd != nil {
				_ = cmd.Kill()
			}
		}()
		log.Printf("llama-server started for model=%s", modelName)
	} else {
		log.Println("Skipping llama-server start (START_LLAMA != 1)")
	}

	r := gin.Default()
	auth.RegisterAuthRoutes(r, db)
	serve.RegisterModelRoutes(r, db)

	port := getenvDefault("PORT", "8070")
	log.Printf("HTTP server starting on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

func getenvDefault(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
