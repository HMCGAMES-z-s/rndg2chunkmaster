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
	maxCycles = 25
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

	// Náhodný offset tak, aby se vešlo celých 10 MB
	offset := rand.Int64N(info.Size() - chunkSize + 1)
	buf := make([]byte, chunkSize)
	if _, err := f.ReadAt(buf, offset); err != nil {
		panic(err)
	}

	var name strings.Builder
	fmt.Fprintf(&name, "chunk-s%d", offset)

	lastOp := 0
	cycles := rand.IntN(maxCycles) + 1
	for range cycles {
		op := rand.IntN(4)
		if op == 0 || op == lastOp { // nic nebo opakování stejné operace po sobě
			continue
		}
		lastOp = op

		switch op {
		case 1: // b – obrácení bufferu (backwards)
			slices.Reverse(buf)
			name.WriteByte('b')
		case 2: // r=1..7 – kruhová bitová rotace celého 10 MB bufferu doleva
			shift := uint(rand.IntN(7) + 1)
			rotateLeftBits(buf, shift)
			fmt.Fprintf(&name, "r%d", shift)
		case 3: // x=1..255 – XOR každého bajtu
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
	fmt.Println("Vytvořen soubor:", outFile)
}

// rotateLeftBits posune celý buffer jako jeden souvislý kruhový bitový řetězec o k bitů (1..7).
// Nejvyšší bity prvního bajtu se přesunou na nejnižší pozice posledního bajtu.
func rotateLeftBits(buf []byte, k uint) {
	carry := buf[0] >> (8 - k)
	for i := 0; i < len(buf)-1; i++ {
		buf[i] = (buf[i] << k) | (buf[i+1] >> (8 - k))
	}
	buf[len(buf)-1] = (buf[len(buf)-1] << k) | carry
}
