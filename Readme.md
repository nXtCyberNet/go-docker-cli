# dockman-go 🐳

A simple Docker CLI tool written in Go to **create**, **list**, and **delete Docker containers concurrently** using the Docker Engine API.

This project is mainly for learning:

* Go concurrency (goroutines + WaitGroup)
* Docker SDK for Go
* CLI flags handling

---

## Features

* 🚀 Create multiple containers concurrently
* 📋 List all Docker containers (running + stopped)
* 🗑️ Delete all containers forcefully
* ⚡ Uses goroutines for parallel operations

---

## Requirements

* Go 1.20+
* Docker installed and running
* Docker daemon access (local socket or env vars)

---

## Installation

```bash
git clone https://github.com/yourusername/dockman-go.git
cd go-docker-cli
go mod tidy
go build -o dockman
```

---

## Usage

```bash
./dockman [flags]
```

### Create containers

```bash
./dockman -create 5
```

Creates 5 `hello-world` containers concurrently.

---

### List all containers

```bash
./dockman -ps
```

Shows all running and stopped containers.

---

### Delete all containers

```bash
./dockman -del
```

Force deletes **all** containers.

⚠️ **Warning:** This action is destructive and cannot be undone.

---

## Flags

| Flag          | Description                        |
| ------------- | ---------------------------------- |
| `-create <n>` | Create `n` containers concurrently |
| `-ps`         | List all containers                |
| `-del`        | Delete all containers              |

---

## Notes

* Docker client is created using environment variables
* Each container operation runs in a separate goroutine
* `sync.WaitGroup` ensures proper synchronization

---

## License

MIT License
