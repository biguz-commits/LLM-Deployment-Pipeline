# Local LLM Deployment 

This repository provides a **ready-to-deploy environment** for running and evaluating a **quantized Large Language Model (LLM)** locally using [`llama.cpp`](https://github.com/ggerganov/llama.cpp).  
It includes two Go utilities:

- **`eval`** → Interactive evaluation tool for benchmarking, perplexity tests, and custom prompts.  
- **`main.go`** → Starts a lightweight server wrapper around `llama-server`, making the model accessible via HTTP (OpenAI-compatible API).

Everything is pre-configured to work out-of-the-box inside a Docker container, making it ideal for **local inference** or **server deployment**.

---

## Project Structure

```
app/
├── code/
│   ├── eval/
│   │   └── eval.go           # Interactive CLI for model evaluation
│   └── serve/                # (optional future extensions)
│
├── llama.cpp/                # llama.cpp source (built during Docker build)
├── models/                   # Folder for .gguf models (e.g. Gemma, Mistral, Llama3)
│
├── main.go                   # Entry point – launches the llama-server wrapper
├── go.mod                    # Go module definition
├── Dockerfile                # Multi-stage build (Go + llama.cpp)
├── docker-compose.yml        # Simplified runtime configuration
└── README.md                 # You are here
```

---

## ⚙️ Features

### 1. `eval` — Interactive Evaluation Tool
Located at `code/eval/eval.go`

This CLI lets you interactively choose between:
- **Benchmark** → Runs `llama-bench` to measure raw model speed.  
- **Perplexity** → Evaluates model perplexity against a sample text.  
- **Prompt** → Interactively sends prompts to the model using `llama-cli`.

It’s ideal for **quick performance testing**, **sanity checks**, and **prompt experimentation** directly from your terminal.

Run locally (after build):
```bash
go build -o eval ./code/eval
./eval
```

---

### 2. `main.go` — Local LLM Server
The main entrypoint that launches the LLM server using:
```
../app/llama.cpp/build/bin/llama-server   -m ..app/models/gemma-3-1b-it-GGUF   --port 8080
```

Inside Docker this path structure is mirrored, so no code change is required.  
Once the container is running, you can query the model through an **OpenAI-style API**:

```bash
curl http://localhost:8080/v1/chat/completions   -H "Content-Type: application/json"   -d '{
    "model": "llama",
    "messages": [{"role": "user", "content": "Explain quantization in simple terms"}],
    "max_tokens": 128
  }'
```

---

## 🐳 Dockerized Setup

Everything is containerized for easy deployment on Linux or cloud servers.

### Build the image
```bash
cd app
docker compose build
```

### Run the container
```bash
docker compose up
```

Once running, the model server is accessible at:
```
http://localhost:8080
```

---

## 🧱 Technologies Used

- **Go 1.23** → High-performance CLI + HTTP wrapper  
- **llama.cpp** → C/C++ inference backend for quantized LLMs  
- **OpenBLAS / OMP** → Optimized math libraries for CPU acceleration  
- **Docker + Compose** → Easy deployment and portability  
- **Gemma / Mistral / Llama3 models (GGUF)** → Example quantized models supported  

---

## 🚀 Advantages of Hosting an LLM Locally

1. **Full Data Privacy** — Your queries never leave your machine or server.  
2. **Offline Inference** — No internet or API keys required.  
3. **Zero API Costs** — Avoid monthly cloud LLM subscriptions.  
4. **Latency Control** — Responses are instant, no external network delays.  
5. **Customizable Environment** — Modify source, fine-tune, or benchmark freely.  
6. **Server-Ready Setup** — This repo is already configured for deployment with Docker; you can host it on any VPS or bare-metal server.
 

---

## 🧾 License & Attribution

This repository is distributed under the **MIT License**.  
The included components rely on:

- [`llama.cpp`](https://github.com/ggerganov/llama.cpp) — MIT  
- Quantized model weights (Gemma / Mistral / Llama3) from [Hugging Face](https://huggingface.co) — respective model licenses apply.


