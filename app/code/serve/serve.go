package serve

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"
)

const (
	serverBin = "./app/llama.cpp/build/bin/llama-server"
	modelPath = "./app/models/gemma-3-1b-it-GGUF"
	port      = "8080"
)

func Serve() error {

	if _, err := os.Stat(serverBin); err != nil {
		return fmt.Errorf("server binary not found: %s", serverBin)
	}
	if _, err := os.Stat(modelPath); err != nil {
		return fmt.Errorf("model not found: %s", modelPath)
	}

	args := []string{
		"-m", modelPath,
		"--port", port,
	}

	fmt.Printf(">> Starting llama-server on port %s\n", port)
	fmt.Printf(">> Command: %s %v\n\n", serverBin, args)


	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	cmd := exec.CommandContext(ctx, serverBin, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start llama-server: %w", err)
	}


	waitDone := make(chan error, 1)
	go func() {
		waitDone <- cmd.Wait()
	}()

	select {
	case sig := <-sigCh:
		fmt.Printf("\n>> Caught signal: %s, shutting down...\n", sig)
		cancel()

		select {
		case err := <-waitDone:
			if err != nil {
				return fmt.Errorf("llama-server exited with error: %w", err)
			}
			fmt.Println(">> llama-server stopped gracefully.")
			return nil
		case <-time.After(5 * time.Second):
			_ = cmd.Process.Kill()
			return fmt.Errorf("llama-server did not stop in time, killed")
		}

	case err := <-waitDone:
		if err != nil {
			return fmt.Errorf("llama-server exited with error: %w", err)
		}
		fmt.Println(">> llama-server exited.")
		return nil
	}
}
