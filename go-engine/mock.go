package main

import (
	// "encoding/json"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Telemetry struct {
	Timestamp      int64   `json:"timestamp"`
	Filename       string  `json:"filename"`
	OriginalSize   int     `json:"originalSize"`
	CompressedSize int     `json:"compressedSize"`
	ThroughputMBps float64 `json:"throughputMBps"`
	EntropyBefore  float64 `json:"entropyBefore"`
	EntropyAfter   float64 `json:"entropyAfter"`
	MemoryAllocMB  float64 `json:"memoryAllocMB"`
}

func handleTelemetry(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("Upgrade error:", err)
		return
	}
	defer conn.Close()

	log.Println("Frontend connected. Blasting telemetry...")

	// Simulate pipeline processing
	baseSize := 4194304 // 4MB block
	compSize := 2097152 // Start at 2x ratio

	for {
		// Add some realistic jitter to our metrics
		throughput := 120.0 + (rand.Float64() * 30.0) // 120-150 MB/s
		compSize = compSize + rand.Intn(50000) - 25000 // Jitter compression

		data := Telemetry{
			Timestamp:      time.Now().UnixMilli(),
			Filename:       "live_feed.bin",
			OriginalSize:   baseSize,
			CompressedSize: compSize,
			ThroughputMBps: throughput,
			EntropyBefore:  7.82,
			EntropyAfter:   2.14,
			MemoryAllocMB:  1.2 + (rand.Float64() * 0.1), // Proving our sync.Pool works!
		}

		err := conn.WriteJSON(data)
		if err != nil {
			log.Println("Write error:", err)
			break
		}

		time.Sleep(100 * time.Millisecond) // 10 ticks per second
	}
}

func main() {
	http.HandleFunc("/telemetry", handleTelemetry)
	log.Println("Mock Engine running on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}