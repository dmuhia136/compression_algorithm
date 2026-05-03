package pipeline

import (
	"encoding/binary"
	"errors"
	"io"
	"sync"
)

const BlockSize = 4 * 1024 * 1024

var bufferPool = sync.Pool{
	New: func() interface{} {
		b := make([]byte, BlockSize)
		return &b
	},
}

type Engine struct {
	Workers int
}

type payload struct {
	bwtData      []byte
	primaryIndex uint32
}

func (e *Engine) Stream(r io.Reader, w io.Writer) error {
	// We pass []byte by value (safe) instead of *[]byte (unsafe for local variables)
	inChan := make(chan []byte, e.Workers)
	outChan := make(chan payload, e.Workers)
	outDone := make(chan bool)

	var wg sync.WaitGroup

	for i := 0; i < e.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for block := range inChan {
				sa := make([]int32, len(block))
				BuildSuffixArray(block, sa)

				bwtData := make([]byte, len(block))
				var pIndex uint32

				for j := 0; j < len(block); j++ {
					if sa[j] == 0 {
						bwtData[j] = block[len(block)-1]
						pIndex = uint32(j)
					} else {
						bwtData[j] = block[sa[j]-1]
					}
				}
				outChan <- payload{bwtData: bwtData, primaryIndex: pIndex}
			}
		}()
	}

	go func() {
		var header [4]byte
		for p := range outChan {
			binary.LittleEndian.PutUint32(header[:], p.primaryIndex)
			w.Write(header[:])
			w.Write(p.bwtData)
		}
		outDone <- true
	}()

	for {
		// Get a raw buffer from the pool
		bufPtr := bufferPool.Get().(*[]byte)
		n, err := io.ReadFull(r, *bufPtr)

		if n > 0 {
			// Create a clean copy of the data to send to the worker
			// This ensures the worker has its own dedicated memory
			data := make([]byte, n)
			copy(data, (*bufPtr)[:n])
			inChan <- data
		}

		// Always put the buffer back in the pool
		bufferPool.Put(bufPtr)

		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				break
			}
			return err
		}
	}

	close(inChan)
	wg.Wait()
	close(outChan)
	<-outDone

	return nil
}