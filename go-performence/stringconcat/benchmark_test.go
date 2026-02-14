package stringconcat

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// Test configurations - different number of strings to concatenate
var testConfigs = []int{2, 5, 10, 50, 100, 500}

// Generate test strings for benchmarking
func generateTestStrings(count int) []string {
	strs := make([]string, count)
	for i := 0; i < count; i++ {
		strs[i] = fmt.Sprintf("test%d", i)
	}
	return strs
}

// String concatenation methods

// Method 1: Using + operator
func concatPlus(strs []string) string {
	result := ""
	for _, s := range strs {
		result += s
	}
	return result
}

// Method 2: Using fmt.Sprintf
func concatSprintf(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	format := "%s"
	args := make([]interface{}, len(strs))
	args[0] = strs[0]
	for i := 1; i < len(strs); i++ {
		format += "%s"
		args[i] = strs[i]
	}
	return fmt.Sprintf(format, args...)
}

// Method 3: Using strings.Join
func concatJoin(strs []string) string {
	return strings.Join(strs, "")
}

// Method 4: Using strings.Builder
func concatBuilder(strs []string) string {
	var builder strings.Builder
	for _, s := range strs {
		builder.WriteString(s)
	}
	return builder.String()
}

// Method 5: Using strings.Builder with pre-allocation
func concatBuilderPrealloc(strs []string) string {
	totalLen := 0
	for _, s := range strs {
		totalLen += len(s)
	}
	var builder strings.Builder
	builder.Grow(totalLen)
	for _, s := range strs {
		builder.WriteString(s)
	}
	return builder.String()
}

// Method 6: Using bytes.Buffer
func concatBytesBuffer(strs []string) string {
	var buffer bytes.Buffer
	for _, s := range strs {
		buffer.WriteString(s)
	}
	return buffer.String()
}

// Comprehensive benchmark that tests all methods
func BenchmarkStringConcatenation(b *testing.B) {
	methods := map[string]func([]string) string{
		"Plus":            concatPlus,
		"Sprintf":         concatSprintf,
		"Join":            concatJoin,
		"Builder":         concatBuilder,
		"BuilderPrealloc": concatBuilderPrealloc,
		"BytesBuffer":     concatBytesBuffer,
	}

	for _, numStrings := range testConfigs {
		for methodName, method := range methods {
			b.Run(fmt.Sprintf("%s_%dStrings", methodName, numStrings), func(b *testing.B) {
				strs := generateTestStrings(numStrings)
				b.ResetTimer()
				b.ReportAllocs()
				for i := 0; i < b.N; i++ {
					_ = method(strs)
				}
			})
		}
	}
}
