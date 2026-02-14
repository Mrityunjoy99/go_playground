# String Concatenation Performance Benchmark

A simple Go benchmark comparing different string concatenation methods with various numbers of strings.

## Quick Start

```bash
cd stringconcat
./run.sh
```

This will generate:
- **Console output**: Formatted benchmark results with performance guide
- **CSV report**: `performance_report.csv` with structured data for analysis
- **Raw data**: `benchmark_results.txt` with complete Go benchmark output

## What It Tests

**6 Methods:**
- `Plus`: Using `+` operator
- `Sprintf`: Using `fmt.Sprintf`
- `Join`: Using `strings.Join`
- `Builder`: Using `strings.Builder`
- `BuilderPrealloc`: Using `strings.Builder` with pre-allocated capacity
- `BytesBuffer`: Using `bytes.Buffer`

**String Counts:** 2, 5, 10, 50, 100, 500

## Understanding Results

- **ns/op**: Nanoseconds per operation (lower = faster)
- **B/op**: Bytes allocated per operation (lower = better memory usage)
- **allocs/op**: Allocations per operation (lower = less GC pressure)

## CSV Report Format

The generated `performance_report.csv` contains:

```csv
str_count,method,iterations,ns_per_op,bytes_per_op,allocs_per_op
2,BuilderPrealloc,78253852,14.87,16,1
2,Join,70076744,16.79,16,1
...
```

Data is sorted by string count, then by performance (ns_per_op).

## Key Findings

- **2-5 strings**: `Join` and `Plus` are fastest
- **10-50 strings**: `Join` and `BuilderPrealloc` perform best
- **100+ strings**: `BuilderPrealloc` is clearly the winner
- **Memory efficiency**: `Join` and `BuilderPrealloc` have only 1 allocation

## Output Files

- `benchmark_test.go` - The benchmark code
- `run.sh` - Script to run benchmarks with formatted output
- `go.mod` - Go module definition
- `performance_report.csv` - Generated CSV report with all benchmark data
- `benchmark_results.txt` - Raw benchmark output from Go test

## Customization

To test different string counts, modify `testConfigs` in `benchmark_test.go`:

```go
var testConfigs = []int{2, 5, 10, 50, 100, 500} // Add your counts here
``` 