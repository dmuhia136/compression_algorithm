export interface PipelineTelemetry {
  timestamp: number;
  filename: string;
  originalSize: number;      // in bytes
  compressedSize: number;    // in bytes
  throughputMBps: number;    // Speed of the engine
  entropyBefore: number;     // Shannon entropy (0 to 8)
  entropyAfter: number;      // Post-BWT/MTF entropy
  memoryAllocMB: number;     // Go Heap allocation tracking
}