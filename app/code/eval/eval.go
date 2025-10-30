package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	benchBin = "./app/llama.cpp/build/bin/llama-bench"
	perpBin  = "./app/llama.cpp/build/bin/llama-perplexity"
	cliBin   = "./app/llama.cpp/build/bin/llama-cli"

	modelPath       = "./app/models/gemma-3-1b-it-GGUF"
	perplexityInput = "./app/perplexity-eval.txt"
)

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func mustExist(label, p string) {
	if !fileExists(p) {
		fmt.Fprintf(os.Stderr, "ERROR: %s not found: %s\n", label, p)
		os.Exit(1)
	}
}

func run(name string, args ...string) error {
	fmt.Printf("\n>> Running: %s %v\n\n", name, args)


	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Hour)
	defer cancel()

	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin 

	return cmd.Run()
}


func readLine(r *bufio.Reader) (string, error) {
	s, err := r.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(s), nil
}

func readIntWithDefault(r *bufio.Reader, prompt string, def int) (int, error) {
	fmt.Printf("%s [%d]: ", prompt, def)
	text, err := readLine(r)
	if err != nil {
		return def, err
	}
	if text == "" {
		return def, nil
	}
	v, err := strconv.Atoi(text)
	if err != nil {
		fmt.Printf("Invalid number, using default %d\n", def)
		return def, nil
	}
	return v, nil
}

func main() {

	mustExist("llama-bench", benchBin)
	mustExist("llama-perplexity", perpBin)
	mustExist("llama-cli", cliBin)
	mustExist("model", modelPath)
	mustExist("perplexity input", perplexityInput)

	reader := bufio.NewReader(os.Stdin)

	for {

		fmt.Println()
		fmt.Println("====== LLaMA Eval (interactive) ======")
		fmt.Println("Press 0) Perplexity")
		fmt.Println("Press 1) Benchmark")
		fmt.Println("Press 2) Prompt")
		fmt.Println("Press q) Quit")
		fmt.Print("Select: ")

		choice, err := readLine(reader)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
			os.Exit(1)
		}

		switch choice {
		case "0": 
			args := []string{
				"-m", modelPath,
				"-f", perplexityInput,
			}
			if err := run(perpBin, args...); err != nil {
				fmt.Fprintf(os.Stderr, "Perplexity failed: %v\n", err)
			}

		case "1": 
			args := []string{
				"-m", modelPath,
			}
			if err := run(benchBin, args...); err != nil {
				fmt.Fprintf(os.Stderr, "Benchmark failed: %v\n", err)
			}

		case "2": 

			defN := 256
			defC := 4096
			defT := 6
			defNGL := 999

			fmt.Println("\n--- Prompt mode ---")
			fmt.Print("Enter your prompt text (empty = interactive llama-cli): ")
			promptText, _ := readLine(reader)

	
			n, _ := readIntWithDefault(reader, "Max new tokens (-n)", defN)
			c, _ := readIntWithDefault(reader, "Context size (-c)", defC)
			t, _ := readIntWithDefault(reader, "Threads (-t)", defT)
			ngl, _ := readIntWithDefault(reader, "GPU layers (-ngl)", defNGL)

			args := []string{
				"-m", modelPath,
				"-n", fmt.Sprint(n),
				"-c", fmt.Sprint(c),
				"-t", fmt.Sprint(t),
				"-ngl", fmt.Sprint(ngl),
			}
			if promptText != "" {
				args = append(args, "-p", promptText)
			}

			if err := run(cliBin, args...); err != nil {
				fmt.Fprintf(os.Stderr, "Prompt run failed: %v\n", err)
			}

		case "q", "Q":
			fmt.Println("Bye.")
			return

		default:
			fmt.Printf("Unknown option: %q\n", choice)
		}

		fmt.Print("\nPress ENTER to continue...")
		_, _ = readLine(reader)

		_ = clearScreen()
	}
}

func clearScreen() error {
	cmd := "clear"
	if isWindows() {
		cmd = "cls"
	}
	c := exec.Command(cmd)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	return c.Run()
}

func isWindows() bool {
	return strings.Contains(strings.ToLower(filepath.Base(os.Getenv("ComSpec"))), "cmd")
}
