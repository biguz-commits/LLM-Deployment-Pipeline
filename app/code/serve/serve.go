package serve

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/gin-gonic/gin"
	sqlite_tables "code/db"
)

const (
	llamaServerBin = "./app/llama.cpp/build/bin/llama-server"
	modelsRoot = "./app/models/gemma-3-1b-it-GGUF"
)

func StartLlamaServer(modelName string) (*exec.Cmd, error) {
	if modelName == "" {
		modelName = "gemma"
	}
	modelPath, err := resolveModelPath(modelName)
	if err != nil {
		return nil, fmt.Errorf("cannot resolve model path for '%s': %w", modelName, err)
	}
	if _, err := os.Stat(llamaServerBin); err != nil {
		return nil, fmt.Errorf("llama-server binary not found at %s: %w", llamaServerBin, err)
	}

	host := "127.0.0.1"
	if v := os.Getenv("LLAMA_HOST"); v != "" {
		host = v
	}
	port := "33059"
	if v := os.Getenv("LLAMA_PORT"); v != "" {
		port = v
	}

	cmd := exec.Command(llamaServerBin, "-m", modelPath, "--host", host, "--port", port)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	binDir := filepath.Dir(llamaServerBin)
	env := os.Environ()
	const key = "LD_LIBRARY_PATH"
	found := false
	for i, e := range env {
		if len(e) >= len(key)+1 && e[:len(key)+1] == key+"=" {
			env[i] = key + "=" + binDir + ":" + e[len(key)+1:]
			found = true
			break
		}
	}
	if !found {
		env = append(env, key+"="+binDir)
	}
	cmd.Env = env

	fmt.Printf("Starting model '%s' ...\n", modelName)
	fmt.Printf("Model file: %s\n", modelPath)
	fmt.Printf("Binary    : %s\n", llamaServerBin)

	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}

func RegisterModelRoutes(r *gin.Engine, db *sql.DB) {
	r.POST("/v1/chat/completions", func(c *gin.Context) {
		var raw map[string]interface{}
		if err := c.BindJSON(&raw); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
			return
		}
		model, _ := raw["model"].(string)
		apiKey, _ := raw["api_key"].(string)
		if model == "" || apiKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing model or api_key"})
			return
		}
		ok, err := sqlite_tables.ValidateAPIKey(db, model, apiKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "api key validation failed"})
			return
		}
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		delete(raw, "api_key")

		c.String(http.StatusOK, "OK")
	})

	r.POST("/v1/completions", func(c *gin.Context) {
		var raw map[string]interface{}
		if err := c.BindJSON(&raw); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
			return
		}
		model, _ := raw["model"].(string)
		apiKey, _ := raw["api_key"].(string)
		if model == "" || apiKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing model or api_key"})
			return
		}
		ok, err := sqlite_tables.ValidateAPIKey(db, model, apiKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "api key validation failed"})
			return
		}
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		delete(raw, "api_key")

		llamaURL := "http://127.0.0.1:33059/v1/completions"
		if v := os.Getenv("LLAMA_URL_COMPLETIONS"); v != "" {
			llamaURL = v
		}
		body, _ := json.Marshal(raw)

		req, err := http.NewRequest("POST", llamaURL, bytes.NewReader(body))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "proxy request build failed"})
			return
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "llama server unreachable"})
			return
		}
		defer resp.Body.Close()

		for k, v := range resp.Header {
			for _, vv := range v {
				c.Writer.Header().Add(k, vv)
			}
		}
		c.Status(resp.StatusCode)
		io.Copy(c.Writer, resp.Body)
	})

	r.POST("/v1/embeddings", func(c *gin.Context) {
		var raw map[string]interface{}
		if err := c.BindJSON(&raw); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
			return
		}
		model, _ := raw["model"].(string)
		apiKey, _ := raw["api_key"].(string)
		if model == "" || apiKey == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "missing model or api_key"})
			return
		}
		ok, err := sqlite_tables.ValidateAPIKey(db, model, apiKey)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "api key validation failed"})
			return
		}
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}

		delete(raw, "api_key")

		llamaURL := "http://127.0.0.1:33059/v1/embeddings"
		if v := os.Getenv("LLAMA_URL_EMBEDDINGS"); v != "" {
			llamaURL = v
		}
		body, _ := json.Marshal(raw)

		req, err := http.NewRequest("POST", llamaURL, bytes.NewReader(body))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "proxy request build failed"})
			return
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "llama server unreachable"})
			return
		}
		defer resp.Body.Close()

		for k, v := range resp.Header {
			for _, vv := range v {
				c.Writer.Header().Add(k, vv)
			}
		}
		c.Status(resp.StatusCode)
		io.Copy(c.Writer, resp.Body)
	})
}

func resolveModelPath(modelName string) (string, error) {
	switch modelName {
	case "gemma":
		return findLargestGGUF(filepath.Join(modelsRoot, "gemma-3-1B"))
	default:
		return findLargestGGUF(filepath.Join(modelsRoot, modelName))
	}
}

func findLargestGGUF(dir string) (string, error) {
	var best string
	var bestSize int64

	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if e.IsDir() {
			subEntries, _ := os.ReadDir(path)
			for _, sub := range subEntries {
				if filepath.Ext(sub.Name()) == ".gguf" {
					full := filepath.Join(path, sub.Name())
					if fi, err := os.Stat(full); err == nil {
						if fi.Size() > bestSize {
							best, bestSize = full, fi.Size()
						}
					}
				}
			}
		} else if filepath.Ext(e.Name()) == ".gguf" {
			full := filepath.Join(dir, e.Name())
			if fi, err := os.Stat(full); err == nil {
				if fi.Size() > bestSize {
					best, bestSize = full, fi.Size()
				}
			}
		}
	}
	if best == "" {
		return "", fmt.Errorf("no .gguf found in %s", dir)
	}
	return best, nil
}
