package main

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
)

const (
	inputFile = "2G"
	chunkSize = 10 * 1024 * 1024 // 10 MiB
	maxCycles = 40
)

func main() {
	f, err := os.Open(inputFile)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		panic(err)
	}
	if info.Size() < chunkSize {
		panic("soubor 2G je menší než 10 MB")
	}

	// random offset to ensure the full buffer fits
	offset := rand.Int64N(info.Size() - chunkSize + 1)
	buf := make([]byte, chunkSize)
	if _, err := f.ReadAt(buf, offset); err != nil {
		panic(err)
	}

	var name strings.Builder
	fmt.Fprintf(&name, "chunk-s%d", offset)

	lastOp := 0
	cycles := rand.IntN(maxCycles) + 10
	for range cycles {
		op := rand.IntN(4)
		// nothing, or repeating the same operation consecutively
		if op == 0 || op == lastOp {
			continue
		}
		lastOp = op

		switch op {
		case 1:
			// b – reversing the buffer = [B]ackwards
			slices.Reverse(buf)
			name.WriteByte('b')
		case 2:
			// r=1..7 – circular bitwise left [R]otation of the entire buffer
			shift := uint(rand.IntN(7) + 1)
			rotateBits(buf, shift)
			fmt.Fprintf(&name, "r%d", shift)
		case 3:
			// x=1..255 - [X]OR each byte
			xorVal := byte(rand.IntN(255) + 1)
			for i := range buf {
				buf[i] ^= xorVal
			}
			fmt.Fprintf(&name, "x%d", xorVal)
		}
	}

	outFile := name.String()
	if err := os.WriteFile(outFile, buf, 0644); err != nil {
		panic(err)
	}
	fmt.Println("File saved:", outFile)
}

// rotateBits - shifts the entire buffer—treated as a single continuous circular bit string—by k bits (1..7).
// The most significant bits of the first byte are moved to the least significant positions of the last byte.
func rotateBits(buf []byte, k uint) {
	carry := buf[0] >> (8 - k)
	for i := 0; i < len(buf)-1; i++ {
		buf[i] = (buf[i] << k) | (buf[i+1] >> (8 - k))
	}
	buf[len(buf)-1] = (buf[len(buf)-1] << k) | carry
}
