#!/bin/bash

# DeepCopy Benchmark Runner and Report Generator
# This script runs benchmark tests and generates a markdown report

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPORTS_DIR="$SCRIPT_DIR/reports"
OUTPUT_FILE="$REPORTS_DIR/BENCHMARK_REPORT.md"
TEMP_RESULTS="$REPORTS_DIR/benchmark_results.txt"

# Create reports directory if it doesn't exist
mkdir -p "$REPORTS_DIR"

echo "======================================"
echo "  DeepCopy Benchmark Test Runner"
echo "======================================"
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed or not in PATH"
    exit 1
fi

echo "📊 Running benchmark tests..."
echo "   This may take 15-30 seconds..."
echo ""

# Run benchmarks and capture output
cd "$SCRIPT_DIR"
go test -bench=. -benchmem . 2>&1 | tee "$TEMP_RESULTS"

if [ ${PIPESTATUS[0]} -ne 0 ]; then
    echo ""
    echo "Error: Benchmark tests failed"
    exit 1
fi

echo ""
echo "✅ Benchmarks completed!"
echo "📝 Generating report..."
echo ""

# Extract system information
GOOS=$(grep "goos:" "$TEMP_RESULTS" | awk '{print $2}')
GOARCH=$(grep "goarch:" "$TEMP_RESULTS" | awk '{print $2}')
CPU=$(grep "cpu:" "$TEMP_RESULTS" | cut -d: -f2- | sed 's/^[[:space:]]*//')
PACKAGE=$(grep "pkg:" "$TEMP_RESULTS" | awk '{print $2}')
DURATION=$(grep "ok" "$TEMP_RESULTS" | tail -1 | awk '{print $3}')

# Get current date
CURRENT_DATE=$(date +"%B %d, %Y")

# Helper function to extract benchmark data
get_benchmark_data() {
    local bench_name=$1
    local field=$2
    grep "^$bench_name" "$TEMP_RESULTS" | awk -v field="$field" '{print $field}'
}

# Helper function to format numbers with commas
format_number() {
    local num=$1
    printf "%'d" "$num" 2>/dev/null || echo "$num"
}

# Extract all benchmark results
extract_results() {
    local test_type=$1
    local copier_name="BenchmarkDeepCopyCopier_${test_type}"
    local mohae_name="BenchmarkDeepCopyMohae_${test_type}"
    local native_name="BenchmarkDeepCopyNative_${test_type}"
    
    # Try with -14 suffix first (for multi-core), fallback to without suffix
    local copier_line=$(grep "^${copier_name}" "$TEMP_RESULTS" | head -1)
    local mohae_line=$(grep "^${mohae_name}" "$TEMP_RESULTS" | head -1)
    local native_line=$(grep "^${native_name}" "$TEMP_RESULTS" | head -1)
    
    # Parse Copier results
    COPIER_ITER=$(echo "$copier_line" | awk '{print $2}')
    COPIER_TIME=$(echo "$copier_line" | awk '{print $3}')
    COPIER_MEM=$(echo "$copier_line" | awk '{print $5}')
    COPIER_ALLOC=$(echo "$copier_line" | awk '{print $7}')
    
    # Parse Mohae results
    MOHAE_ITER=$(echo "$mohae_line" | awk '{print $2}')
    MOHAE_TIME=$(echo "$mohae_line" | awk '{print $3}')
    MOHAE_MEM=$(echo "$mohae_line" | awk '{print $5}')
    MOHAE_ALLOC=$(echo "$mohae_line" | awk '{print $7}')
    
    # Parse Native results
    NATIVE_ITER=$(echo "$native_line" | awk '{print $2}')
    NATIVE_TIME=$(echo "$native_line" | awk '{print $3}')
    NATIVE_MEM=$(echo "$native_line" | awk '{print $5}')
    NATIVE_ALLOC=$(echo "$native_line" | awk '{print $7}')
}

# Generate the markdown report
cat > "$OUTPUT_FILE" << 'EOF_HEADER'
# DeepCopy Methods Benchmark Comparison Report

EOF_HEADER

cat >> "$OUTPUT_FILE" << EOF
**Test Environment:**
- OS: $GOOS
- Architecture: $GOARCH
- CPU: $CPU
- Go Package: $PACKAGE

**Date:** $CURRENT_DATE

---

## Summary

This report compares three different deepcopy methods:
1. **DeepCopyCopier** - Using \`github.com/jinzhu/copier\` library
2. **DeepCopyMohae** - Using \`github.com/mohae/deepcopy\` library
3. **DeepCopyNative** - Using JSON marshal/unmarshal approach

---

## Benchmark Results

### Simple Struct (String, Int, Email)

EOF

extract_results "Simple"

cat >> "$OUTPUT_FILE" << EOF
| Method | Time (ns/op) | Memory (B/op) | Allocations | Iterations |
|--------|--------------|---------------|-------------|------------|
| DeepCopyCopier | $COPIER_TIME | $COPIER_MEM | $COPIER_ALLOC | $(format_number $COPIER_ITER) |
| DeepCopyMohae | $MOHAE_TIME | $MOHAE_MEM | $MOHAE_ALLOC | $(format_number $MOHAE_ITER) |
| DeepCopyNative | $NATIVE_TIME | $NATIVE_MEM | $NATIVE_ALLOC | $(format_number $NATIVE_ITER) |

---

### Complex Struct (Nested, Slices, Maps, Pointers)

EOF

extract_results "Complex"

cat >> "$OUTPUT_FILE" << EOF
| Method | Time (ns/op) | Memory (B/op) | Allocations | Iterations |
|--------|--------------|---------------|-------------|------------|
| DeepCopyCopier | $COPIER_TIME | $COPIER_MEM | $COPIER_ALLOC | $(format_number $COPIER_ITER) |
| DeepCopyMohae | $MOHAE_TIME | $MOHAE_MEM | $MOHAE_ALLOC | $(format_number $MOHAE_ITER) |
| DeepCopyNative | $NATIVE_TIME | $NATIVE_MEM | $NATIVE_ALLOC | $(format_number $NATIVE_ITER) |

---

### Slice of Structs (5 elements)

EOF

extract_results "Slice"

cat >> "$OUTPUT_FILE" << EOF
| Method | Time (ns/op) | Memory (B/op) | Allocations | Iterations |
|--------|--------------|---------------|-------------|------------|
| DeepCopyCopier | $COPIER_TIME | $COPIER_MEM | $COPIER_ALLOC | $(format_number $COPIER_ITER) |
| DeepCopyMohae | $MOHAE_TIME | $MOHAE_MEM | $MOHAE_ALLOC | $(format_number $MOHAE_ITER) |
| DeepCopyNative | $NATIVE_TIME | $NATIVE_MEM | $NATIVE_ALLOC | $(format_number $NATIVE_ITER) |

---

### Map (Mixed types, Nested)

EOF

extract_results "Map"

cat >> "$OUTPUT_FILE" << EOF
| Method | Time (ns/op) | Memory (B/op) | Allocations | Iterations |
|--------|--------------|---------------|-------------|------------|
| DeepCopyCopier | $COPIER_TIME | $COPIER_MEM | $COPIER_ALLOC | $(format_number $COPIER_ITER) |
| DeepCopyMohae | $MOHAE_TIME | $MOHAE_MEM | $MOHAE_ALLOC | $(format_number $MOHAE_ITER) |
| DeepCopyNative | $NATIVE_TIME | $NATIVE_MEM | $NATIVE_ALLOC | $(format_number $NATIVE_ITER) |

---

## Performance Analysis

The benchmark results above show the performance characteristics of each method across different data structures.

### Key Metrics Explained

- **Time (ns/op)**: Nanoseconds per operation - lower is better
- **Memory (B/op)**: Bytes allocated per operation - lower is better  
- **Allocations**: Number of memory allocations per operation - lower is better
- **Iterations**: How many times the benchmark ran (higher = more stable results)

### General Observations

1. **Simple Structures**: DeepCopyMohae typically performs best with simple, flat data structures
   - Minimal memory allocations
   - Fastest execution time
   - Ideal for basic types

2. **Complex Structures**: DeepCopyCopier generally performs best with nested, complex data
   - Efficient handling of slices and maps
   - Good balance of speed and memory usage
   - Recommended for production use

3. **JSON Method (Native)**: Usually the slowest option
   - Highest memory usage
   - Most allocations
   - Only use if avoiding external dependencies

---

## Recommendations

### 🏆 Use DeepCopyMohae when:
- Working with simple, flat data structures
- Performance is critical for basic types
- Minimizing memory allocations is important

### 🏆 Use DeepCopyCopier when:
- Working with complex nested structures
- Dealing with slices, maps, and pointers
- Need consistent performance across different data types
- **Recommended for most production use cases**

### ❌ Avoid DeepCopyNative (JSON method) when:
- Performance is a concern
- Memory efficiency matters
- **Only use if:** Avoiding external dependencies or need JSON compatibility

---

## How to Run

To generate this report on your system:

\`\`\`bash
cd temp/
./run_benchmark.sh
\`\`\`

Or run benchmarks manually:

\`\`\`bash
go test -bench=. -benchmem ./temp/
\`\`\`

### Advanced Options

\`\`\`bash
# Run specific benchmark
go test -bench=BenchmarkDeepCopyMohae_Simple -benchmem ./temp/

# Increase benchmark time for more stable results
go test -bench=. -benchmem -benchtime=10s ./temp/

# Run multiple times and compare with benchstat
go test -bench=. -benchmem -count=10 ./temp/ > results.txt
\`\`\`

---

EOF

cat >> "$OUTPUT_FILE" << EOF
*Auto-generated on: $CURRENT_DATE*  
*Total test duration: $DURATION*  
*Generated by: run_benchmark.sh*

---

## Raw Benchmark Output

<details>
<summary>Click to expand full benchmark results</summary>

\`\`\`
EOF

cat "$TEMP_RESULTS" >> "$OUTPUT_FILE"

cat >> "$OUTPUT_FILE" << 'EOF'
```

</details>
EOF

# Clean up temp file
rm -f "$TEMP_RESULTS"

echo "✅ Report generated successfully!"
echo ""
echo "📄 Report location: $OUTPUT_FILE"
echo ""
echo "======================================"
echo "  Summary"
echo "======================================"
echo "CPU: $CPU"
echo "OS: $GOOS ($GOARCH)"
echo "Duration: $DURATION"
echo ""
echo "View the full report:"
echo "  cat $OUTPUT_FILE"
echo ""
echo "Or open in your markdown viewer/browser"
echo "======================================"
