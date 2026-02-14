#!/bin/bash

echo "=================================================="
echo "STRING CONCATENATION PERFORMANCE COMPARISON"
echo "=================================================="
echo ""
echo "Testing 6 methods with 2, 5, 10, 50, 100, 500 strings"
echo ""

# Run the benchmark and capture output
echo "⏱️  Running benchmarks..."
go test -bench=BenchmarkStringConcatenation -benchmem > benchmark_results.txt 2>&1

if [ $? -ne 0 ]; then
    echo "❌ Error running benchmarks:"
    cat benchmark_results.txt
    exit 1
fi

echo "✅ Benchmarks completed!"
echo ""

# Generate CSV report
echo "📊 Generating CSV report..."
echo "str_count,method,iterations,ns_per_op,bytes_per_op,allocs_per_op" > performance_report.csv

# Parse benchmark results and create CSV
grep "^BenchmarkStringConcatenation" benchmark_results.txt | while IFS= read -r line; do
    # Extract data using regex
    if [[ $line =~ BenchmarkStringConcatenation/([^_]+)_([0-9]+)Strings-[0-9]+[[:space:]]+([0-9]+)[[:space:]]+([0-9.]+)[[:space:]]ns/op[[:space:]]+([0-9]+)[[:space:]]B/op[[:space:]]+([0-9]+)[[:space:]]allocs/op ]]; then
        method="${BASH_REMATCH[1]}"
        str_count="${BASH_REMATCH[2]}"
        iterations="${BASH_REMATCH[3]}"
        ns_per_op="${BASH_REMATCH[4]}"
        bytes_per_op="${BASH_REMATCH[5]}"
        allocs_per_op="${BASH_REMATCH[6]}"
        
        echo "$str_count,$method,$iterations,$ns_per_op,$bytes_per_op,$allocs_per_op" >> performance_report.csv
    fi
done

# Sort CSV by string count then by ns_per_op
head -1 performance_report.csv > sorted_report.csv
tail -n +2 performance_report.csv | sort -t',' -k1,1n -k4,4n >> sorted_report.csv
mv sorted_report.csv performance_report.csv

echo "✅ CSV report saved to: performance_report.csv"
echo ""

# Display the benchmark results
echo "=================================================="
echo "                 📊 RESULTS"
echo "=================================================="
echo ""

# Show the actual benchmark output for immediate viewing
grep -A 1000 "BenchmarkStringConcatenation" benchmark_results.txt

echo ""
echo "=================================================="
echo "💡 PERFORMANCE GUIDE:"
echo "=================================================="
echo ""
echo "📊 How to read the results:"
echo "   • First number: iterations run"
echo "   • ns/op: nanoseconds per operation (LOWER = FASTER)"
echo "   • B/op: bytes allocated per operation (LOWER = BETTER)"
echo "   • allocs/op: allocations per operation (LOWER = BETTER)"
echo ""
echo "🏆 Quick recommendations:"
echo "   • For 2-5 strings: Plus (+) operator is often fastest"
echo "   • For 10-50 strings: strings.Join or strings.Builder"  
echo "   • For 100+ strings: BuilderPrealloc (pre-allocated) is best"
echo "   • For lowest memory usage: Check B/op and allocs/op"
echo ""
echo "🔍 Look for patterns:"
echo "   • BuilderPrealloc typically has lowest allocs/op (just 1)"
echo "   • Plus operator allocations grow quadratically with string count"
echo "   • Join and Builder are good middle-ground options"
echo ""
echo "📄 Reports generated:"
echo "   • Text output: benchmark_results.txt"
echo "   • CSV report: performance_report.csv"
echo "" 