# Map Reduce 🚀

A high-performance, concurrent MapReduce implementation in Go for word counting.

## Architecture

- **Parallel Mappers:** Concurrent file processing with local aggregation (combiners).
- **Sharded Reducers:** Hash-based partitioning distributes words across concurrent reducers.
- **Batched Shuffling:** Buffered channel communication minimizes lock contention and memory churn.
- **Streaming Reduce:** Memory-efficient accumulator pattern.

## Usage

### Run

```bash
go run main.go
```

Reads from `data/` and writes counts to `output.txt`.

### Benchmark & Profile

Run the benchmark and generate profiles:

```bash
go test -bench=. -cpuprofile=cpu.out -memprofile=mem.out
```

Visualize the profiles (requires `graphviz`):

```bash
go tool pprof -png cpu.out > cpu-profile.png
go tool pprof -png -alloc_space mem.out > mem-profile.png
```

## Visualization results

### CPU Profile

![CPU Profile](cpu-profile.png)

### Memory Profile

![Memory Profile](mem-profile.png)

