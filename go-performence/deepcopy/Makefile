.PHONY: bench test clean help

# Run benchmark tests and generate report
bench:
	@./run_benchmark.sh

# Run unit tests
test:
	@go test -v .

# Clean generated files
clean:
	@rm -rf reports/
	@echo "✅ Cleaned generated files"

# Show help
help:
	@echo "DeepCopy Benchmark Suite"
	@echo ""
	@echo "Available commands:"
	@echo "  make bench    - Run benchmarks and generate report"
	@echo "  make test     - Run unit tests"
	@echo "  make clean    - Remove generated reports"
	@echo "  make help     - Show this help message"
