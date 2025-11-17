# Local LLM Deployment

This repository provides a **ready-to-deploy environment** for running and evaluating a **quantized Large Language Model (LLM)** locally using [`llama.cpp`](https://github.com/ggerganov/llama.cpp).  
It includes three main Go utilities:

- **`eval`** → Interactive tool for benchmarking, perplexity tests, and prompt experimentation.  
- **`main.go`** → Starts a lightweight server wrapper around `llama-server`, making the model accessible via HTTP (OpenAI-compatible API).  
- **Auth Layer** → Ensures requests are authenticated via API key before accessing the model, checking the credentials saved in a sqlite db.

Everything is pre-configured to work out-of-the-box inside a Docker container, making it ideal for **local inference**, **secure self-hosted APIs**, or **edge deployment**.

---

## Project Structure

```

app/
├── code/
│   ├── eval/
│   │   └── eval.go              # Interactive CLI for model evaluation
│   ├── auth/
│   │   └── login.go            # Authentication logic, API key generation
│   ├── db/
│   │   └── db_conn.go          # SQLite-based persistence for API keys
│   ├── serve/
│   │   └── serve.go            # HTTP server with routing
│   └── main.go                 # Entry point: starts server with auth
│
├── llama.cpp/                  # llama.cpp source (built automatically)
├── models/                     # Folder for .gguf models (e.g. Gemma, Mistral, Llama3)
│
├── go.mod                      # Go module definition
├── Dockerfile                  # Multi-stage build (Go + llama.cpp)
├── docker-compose.yml          # Simplified runtime configuration
└── README.md                   # You are here

````

---

## 🔐 Authentication Layer

This project now includes an **authentication layer** to ensure only authorized users can access the local LLM endpoint.

### Features:
- User login via `/auth/login` endpoint.
- Generates a persistent `api_key` associated with the user.
- API key required in the `Authorization: Bearer <api_key>` header for all requests.
- Stored securely in a local SQLite database.

### Example Usage:

#### Get API Key
```bash
curl http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "testuser"}'
````

Response:

```json
{
  "api_key": "your-generated-api-key"
}
```

#### Query the Model

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-generated-api-key" \
  -d '{
    "model": "llama",
    "messages": [{"role": "user", "content": "Explain quantization in simple terms"}],
    "max_tokens": 128
  }'
```

---

## ⚙️ Features

### `eval` — Interactive Evaluation Tool

Located at `code/eval/eval.go`

This CLI lets you interactively choose between:

* **Benchmark** → Run `llama-bench` to evaluate model speed.
* **Perplexity** → Compute model perplexity on a given dataset.
* **Prompt** → Experiment with prompts using the LLM directly from your terminal.

Run locally:

```bash
go build -o eval ./code/eval
./eval
```

### `main.go` — Local LLM Server

Handles:

* Starting `llama-server` via Go.
* Exposing an OpenAI-compatible HTTP API.
* Authenticating requests via the new auth layer.

Configured to run at:

```
http://localhost:8080
```

---

## 🐳 Dockerized Setup

Everything is containerized for easy deployment on Linux or cloud servers.

### Build the image:

```bash
cd app
docker compose build
```

### Run the container:

```bash
docker compose up
```

---

## 🧱 Technologies Used

* **Go 1.23** → CLI tools, HTTP routing, auth middleware
* **SQLite** → Stores API keys locally
* **llama.cpp** → C/C++ backend for quantized LLM inference
* **Docker + Compose** → Fully portable environment
* **GGUF models (Gemma, Llama3, etc.)** → Example LLMs supported

---

## 🚀 Advantages of Hosting an LLM Locally

1. **Full Data Privacy** — Your queries never leave your machine or server.
2. **Authenticated API Layer** — Control model access with API keys.
3. **Offline Inference** — No internet or cloud provider required.
4. **Zero API Costs** — No subscriptions or billing.
5. **Low Latency** — Local inference for faster response times.
6. **Fully Customizable** — Modify logic, add layers, and test models freely.
7. **Works Anywhere** — Run it on a laptop, Raspberry Pi, VM, or cloud VPS.

---
