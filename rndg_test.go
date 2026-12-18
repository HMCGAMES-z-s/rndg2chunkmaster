package main

import (
	"math/bits"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func popcountSlice(b []byte) int {
	total := 0
	for _, v := range b {
		total += bits.OnesCount8(v)
	}
	return total
}

func TestRotateBits_PreservesPopcountAndEdgeCases(t *testing.T) {
	orig := []byte{0x80, 0x01, 0x00, 0xff, 0x5a, 0x12, 0x34, 0x0f}
	wantPop := popcountSlice(orig)

	for k := uint(1); k <= 7; k++ {
		buf := slices.Clone(orig)
		rotateBits(buf, k)

		if gotPop := popcountSlice(buf); gotPop != wantPop {
			t.Fatalf("k=%d: popcount changed from %d to %d", k, wantPop, gotPop)
		}
		if slices.Equal(buf, orig) {
			t.Fatalf("k=%d: buffer unexpectedly equals original", k)
		}
	}
}

func TestRotateBits_FullCycleReturnsOriginal(t *testing.T) {
	orig := []byte{0xab, 0xcd, 0xef, 0x01, 0x23, 0x45, 0x67, 0x89}
	buf := slices.Clone(orig)

	// Úplný oběh celého bitového kruhu o délce len(buf)*8 bitů
	totalBits := len(buf) * 8
	for range totalBits {
		rotateBits(buf, 1)
	}
	if !slices.Equal(buf, orig) {
		t.Fatalf("%dx rotateBits(1) = %x, want %x", totalBits, buf, orig)
	}
}

func TestRotateBits_KnownCarry(t *testing.T) {
	buf := []byte{0x80, 0x00}
	rotateBits(buf, 1)
	want := []byte{0x00, 0x01}
	if !slices.Equal(buf, want) {
		t.Fatalf("got %x, want %x", buf, want)
	}
}

func TestTransforms_ReverseAndXORProperties(t *testing.T) {
	orig := []byte{1, 2, 3, 4, 5, 6, 7, 8}

	rev := slices.Clone(orig)
	slices.Reverse(rev)
	slices.Reverse(rev)
	if !slices.Equal(rev, orig) {
		t.Fatalf("double reverse mismatch: got %x, want %x", rev, orig)
	}

	xorBuf := slices.Clone(orig)
	const mask byte = 0x9b
	for i := range xorBuf {
		xorBuf[i] ^= mask
	}
	for i := range xorBuf {
		xorBuf[i] ^= mask
	}
	if !slices.Equal(xorBuf, orig) {
		t.Fatalf("double XOR mismatch: got %x, want %x", xorBuf, orig)
	}
}

func TestCLI_GeneratesValidChunkFile(t *testing.T) {
	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "rndg")

	// Sestavení aktuálního balíčku do dočasného adresáře
	buildCmd := exec.Command("go", "build", "-o", binPath, ".")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}

	// Vytvoření minimálního vstupního souboru 2G (přesně chunkSize)
	data2G := make([]byte, chunkSize)
	for i := range data2G {
		data2G[i] = byte((i*37 + 13) & 0xff)
	}
	if err := os.WriteFile(filepath.Join(tmpDir, inputFile), data2G, 0644); err != nil {
		t.Fatalf("write 2G: %v", err)
	}

	runCmd := exec.Command(binPath)
	runCmd.Dir = tmpDir
	if out, err := runCmd.CombinedOutput(); err != nil {
		t.Fatalf("rndg failed: %v\n%s", err, out)
	}

	entries, err := os.ReadDir(tmpDir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	var chunkFiles []string
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "chunk-s") {
			chunkFiles = append(chunkFiles, e.Name())
		}
	}
	if len(chunkFiles) != 1 {
		t.Fatalf("expected 1 chunk file, got %v", chunkFiles)
	}

	name := chunkFiles[0]
	info, err := os.Stat(filepath.Join(tmpDir, name))
	if err != nil {
		t.Fatalf("Stat chunk: %v", err)
	}
	if info.Size() != chunkSize {
		t.Fatalf("chunk size = %d, want %d", info.Size(), chunkSize)
	}

	// Ověření formátu názvu a nepřítomnosti zakázaných nulových operací
	re := regexp.MustCompile(`^chunk-s(\d+)([brx][0-9]*)*$`)
	m := re.FindStringSubmatch(name)
	if m == nil {
		t.Fatalf("unexpected chunk filename: %s", name)
	}
	offset, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil || offset != 0 {
		t.Fatalf("unexpected offset %q (err=%v)", m[1], err)
	}

	// Ověření, že nevznikly po sobě jdoucí operace stejného typu
	opRe := regexp.MustCompile(`(b|r\d+|x\d+)`)
	ops := opRe.FindAllString(name[len("chunk-s"+m[1]):], -1)
	prevKind := byte(0)
	for _, op := range ops {
		kind := op[0]
		if kind == prevKind {
			t.Fatalf("consecutive duplicate op %q in %s", op, name)
		}
		prevKind = kind
		if kind == 'r' {
			v, _ := strconv.Atoi(op[1:])
			if v < 1 || v > 7 {
				t.Fatalf("invalid rotate value in %s", name)
			}
		}
		if kind == 'x' {
			v, _ := strconv.Atoi(op[1:])
			if v < 1 || v > 255 {
				t.Fatalf("invalid xor value in %s", name)
			}
		}
	}
}
