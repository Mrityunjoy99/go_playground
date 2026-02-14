# DeepCopy Benchmark Suite

A Go benchmark suite comparing three different deep copy methods for various data structures.

## Objective

Compare the performance of three deep copy approaches:
- **DeepCopyCopier** - Using `github.com/jinzhu/copier` library
- **DeepCopyMohae** - Using `github.com/mohae/deepcopy` library
- **DeepCopyNative** - Using JSON marshal/unmarshal (no external dependencies)

The benchmarks test each method against:
- Simple structs (strings, integers)
- Complex nested structures (maps, slices, pointers)
- Collections (slices of structs)
- Maps with mixed types

## Dependencies

```bash
# Install dependencies
go mod download
```

Required packages:
- `github.com/jinzhu/copier v0.4.0`
- `github.com/mohae/deepcopy v0.0.0-20170929034955-c48cc78d4826`

## Overall Results

**Simple Structures:**
- 🥇 Mohae: ~128 ns/op (fastest, lowest memory)
- 🥈 Native: ~496 ns/op
- 🥉 Copier: ~766 ns/op

**Complex Structures:**
- 🥇 Copier: ~1,267 ns/op (best for nested data)
- 🥈 Mohae: ~1,421 ns/op
- 🥉 Native: ~2,449 ns/op

**Slices:**
- 🥇 Copier: ~363 ns/op (6.5x faster)
- 🥈 Mohae: ~800 ns/op
- 🥉 Native: ~2,274 ns/op

**Maps:**
- 🥇 Copier: ~912 ns/op
- 🥈 Mohae: ~1,341 ns/op
- 🥉 Native: ~1,483 ns/op

### Recommendations

- **Use Mohae** for simple, flat structures when performance is critical
- **Use Copier** for complex nested structures, slices, and maps (recommended for most cases)
- **Use Native** only when avoiding external dependencies is required

## How to Run

### Step 1: Run Benchmarks

Using Make (recommended):
```bash
make bench
```

Or using the script directly:
```bash
./run_benchmark.sh
```

### Step 2: View Results

The benchmark report is generated in the `reports/` folder:
```bash
cat reports/BENCHMARK_REPORT.md
```

### Step 3: Manual Benchmark (Optional)

Run Go benchmarks directly:
```bash
# All benchmarks
go test -bench=. -benchmem .

# Specific method
go test -bench=BenchmarkDeepCopyMohae -benchmem .

# Custom duration for more stable results
go test -bench=. -benchmem -benchtime=10s .
```

## Project Structure

```
.
├── deepcopy.go           # Three deep copy implementations
├── deepcopy_test.go      # Benchmark tests
├── example_test.go       # Usage examples
├── run_benchmark.sh      # Automated benchmark runner
├── Makefile             # Easy commands (make bench, make clean)
├── go.mod               # Go module dependencies
└── reports/             # Generated benchmark reports
```

## Quick Reference

```bash
# Run benchmarks and generate report
make bench

# Clean generated files
make clean

# Run tests
make test

# Show help
make help
```

## Understanding Benchmark Metrics

- **ns/op** - Nanoseconds per operation (lower is better)
- **B/op** - Bytes allocated per operation (lower is better)
- **allocs/op** - Number of allocations per operation (lower is better)

---

*Tested on Apple M4 Pro (darwin/arm64) with Go 1.24.0*
