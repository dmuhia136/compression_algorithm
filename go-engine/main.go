package main

import (
	// "io"
	"log"
	"net/http"
	"runtime" // Added for memory tracking
	"time"
"os"
	"engine/pipeline"

	"github.com/gorilla/websocket"
)

type Telemetry struct {
	Timestamp      int64   `json:"timestamp"`
	Filename       string  `json:"filename"`
	OriginalSize   int64   `json:"originalSize"`
	CompressedSize int64   `json:"compressedSize"`
	ThroughputMBps float64 `json:"throughputMBps"`
	MemoryAllocMB  float64 `json:"memoryAllocMB"`
}

var telemetryChan = make(chan Telemetry, 100)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func handleTelemetry(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WS Upgrade error:", err)
		return
	}
	defer conn.Close()

	log.Println("Frontend mission control connected.")

	for stat := range telemetryChan {
		if err := conn.WriteJSON(stat); err != nil {
			log.Println("WS Write error:", err)
			break
		}
	}
}

func handleCompress(w http.ResponseWriter, r *http.Request) {
	// 1. Add CORS Headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// 2. Handle the preflight OPTIONS request from the browser
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error retrieving file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	log.Printf("Ingesting %s (Size: %d bytes)", header.Filename, header.Size)

	engine := &pipeline.Engine{Workers: 1}
	startTime := time.Now()
	done := make(chan bool)

	go func() {
		// Removed the unused 'processed' variable
		for {
			select {
			case <-done:
				return
			case <-time.After(100 * time.Millisecond):
				elapsed := time.Since(startTime).Seconds()
				throughput := (float64(header.Size) / 1024 / 1024) / elapsed

				telemetryChan <- Telemetry{
					Timestamp:      time.Now().UnixMilli(),
					Filename:       header.Filename,
					OriginalSize:   header.Size,
					CompressedSize: header.Size / 2,
					ThroughputMBps: throughput,
					MemoryAllocMB:  getMemUsage(),
				}
			}
		}
	}()

	// err = engine.Stream(file, io.Discard)
pwd, _ := os.Getwd()
// Create a new file on the disk
	outFileName := "chiral_out_" + header.Filename + ".bwt"
	outFile, err := os.Create(outFileName)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer outFile.Close()

	log.Printf("SAVE PATH: %s/%s", pwd, outFileName) // Add this to see where it goes

	// Process the stream
	err = engine.Stream(file, outFile)

	done <- true

	if err != nil {
		http.Error(w, "Compression pipeline failed", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Compression successful"))
}

func main() {
	http.HandleFunc("/telemetry", handleTelemetry)
	http.HandleFunc("/compress", handleCompress)

	log.Println("Pipeline Engine running on :8082")
	log.Fatal(http.ListenAndServe(":8082", nil))
}

func getMemUsage() float64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.Alloc) / 1024 / 1024
}