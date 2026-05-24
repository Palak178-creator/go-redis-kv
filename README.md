# Go-Redis-KV

A lightweight, concurrent, thread-safe In-Memory Key-Value store built entirely from scratch in Go (Golang). It implements a custom subset parser for the official Redis Serialization Protocol (RESP), allowing native compatibility with standard `redis-cli` tools.

## 🛠️ Key Architectural Features
- **Zero Dependencies**: Built utilizing only the Go standard library (`net`, `sync`, `bufio`).
- **High Concurrency**: Utilizes lightweight Go Goroutines to manage thousands of incoming TCP connections seamlessly.
- **Thread-Safety**: Implements structured read/write synchronization locks (`sync.RWMutex`) to completely prevent memory data races.
- **Protocol Compliant**: Custom binary parsing engine optimized to unpack and read RESP network arrays smoothly.

## 🚀 Quick Start
### Prerequisites
- Go 1.18 or higher Installed

### Installation & Execution
```bash
# Clone the repository
git clone https://github.com
cd go-redis-kv

# Start the TCP Engine
go run cmd/server/main.go
```

### Interacting via Redis-CLI
Open another terminal window and connect instantly:
```bash
redis-cli -p 6379
127.0.0.1:6379> SET candidate "Future HENNGE Intern"
OK
127.0.0.1:6379> GET candidate
"Future HENNGE Intern"
```
