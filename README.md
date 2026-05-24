# Go-Redis-KV

A high-performance, concurrent, thread-safe In-Memory Key-Value store built entirely from scratch in Go (Golang). This system implements a custom socket engine that parses a subset of the official Redis Serialization Protocol (RESP), making it fully compatible with native `redis-cli` client terminals.

## 🏗️ System Architecture & Data Flow

```text
[Client: redis-cli] 
       │ (TCP Socket on Port :6379)
       ▼
[cmd/server/main.go Linker] ──► Spawns separate lightweight Go Goroutine per client
       │
       ▼
[internal/resp/parser.go]   ──► Parses raw dynamic incoming byte stream into clean Go slices
       │
       ▼
[internal/storage/store.go] ──► Synchronizes interactions with map via sync.RWMutex
```

### 🛠️ Key Architectural Features
* **Zero Dependencies**: Engineered using strictly native Go standard libraries (`net`, `sync`, `bufio`, `io`).
* **High Concurrency Engine**: Leverages Go's scheduling runtime by spawning isolated, non-blocking Goroutines to service thousands of parallel TCP socket connections.
* **Thread-Safety & Synchronization**: Implements granular Read/Write Mutexes (`sync.RWMutex`). Multiple readers can access data concurrently, while writes safely acquire an exclusive lock to protect the structural integrity of the underlying Go map.
* **Low-Level Protocol Parsing**: Features a custom-built stream buffer scanner optimized to process bulk string arrays and unpack incoming command arguments smoothly.

## 🚀 Quick Start & Execution

### Prerequisites
* Go 1.22+ runtime installed locally
* `redis-cli` tool configured on your system path

### 1. Run the Database Engine
Clone the repository and start the underlying TCP network worker:
```bash
git clone https://github.com
cd go-redis-kv
go run cmd/server/main.go
```

### 2. Connect and Execute Live Queries
Open an isolated, parallel terminal container and connect via standard Redis networking:
```bash
redis-cli -p 6379

127.0.0.1:6379> PING
PONG
127.0.0.1:6379> SET status "System Operational"
OK
127.0.0.1:6379> GET status
"System Operational"
```

## 📈 Engineering Scope & Future Scaling Roadmap
To extend this application into a production-grade enterprise node, the following milestones are planned:
1. **Cache Eviction Strategies**: Integrating automated TTL (Time-To-Live) tracking using custom tickers to clear expired keys out of active memory.
2. **Persistent Storage Layer**: Injecting a write-ahead logging (WAL) system or disk snapshotting mechanism to retain key states across system restarts.
