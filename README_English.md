# RNDG Offline Chunk Generator

A simple offline program written in Go that selects a random offset from a source file (`2G`), reads a block of data (`chunkSize`, defaulting to `10 MiB`), applies a random number of transformations, and writes the result to a separate file named based on the offset and the operations performed.

## How It Works

1. Opens the source file (`2G`) and verifies that its size is at least `chunkSize` (`10 MiB`).
2. Selects a random `offset` such that a full block of data fits before the end of the file, and reads it into a buffer using `f.ReadAt`.
3. Initializes the output filename with the prefix `chunk-s<offset>`.
4. Performs a random number of cycles (`1` to `maxCycles`, defaulting to `25`), randomly selecting operations during each cycle:
   - `nic` – skipped (not added to the filename).
   - `b` – reverses the order of bytes in the buffer (`backwards`) and appends `b` to the filename.
   - `r<1..7>` – performs a circular bitwise rotation of the entire buffer to the left by `1` to `7` bits and appends `r<shift>` to the filename.
   - `x<1..255>` – performs a bitwise `XOR` on each byte using a specified value (`1` to `255`) and appends `x<val>` to the filename.
5. Skips consecutive repetitions of the same operation type (`op == lastOp`) to avoid redundant steps. 6. Writes the modified buffer to an output file (e.g., `chunk-s1504269958bx145r5`).

## Requirements and Execution

- Go (version 1.22+ recommended)
- A source file named `2G` in the working directory (at least `10 MiB` in size)

Execution:

```bash
make run
```

Or, to build an executable:

```bash
make build
./rndg
```

## Verifying Output Quality

The generated blocks can be checked using a tool such as `ent`:

```bash
ent chunk-s*
```
