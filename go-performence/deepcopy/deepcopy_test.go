package deepcopy_test

import (
	"deepcopy"
	"testing"
)

// Test data structures
type SimpleStruct struct {
	Name  string
	Age   int
	Email string
}

type ComplexStruct struct {
	ID       int
	Name     string
	Tags     []string
	Metadata map[string]interface{}
	Nested   *NestedStruct
}

type NestedStruct struct {
	Value  string
	Count  int
	Items  []string
	Active bool
}

// Benchmark helpers
func getSimpleTestData() SimpleStruct {
	return SimpleStruct{
		Name:  "John Doe",
		Age:   30,
		Email: "john.doe@example.com",
	}
}

func getComplexTestData() ComplexStruct {
	return ComplexStruct{
		ID:   1,
		Name: "Test Object",
		Tags: []string{"tag1", "tag2", "tag3", "tag4", "tag5"},
		Metadata: map[string]interface{}{
			"key1": "value1",
			"key2": 123,
			"key3": true,
			"key4": []string{"a", "b", "c"},
		},
		Nested: &NestedStruct{
			Value:  "nested value",
			Count:  42,
			Items:  []string{"item1", "item2", "item3"},
			Active: true,
		},
	}
}

// Benchmarks for Simple Struct
func BenchmarkDeepCopyCopier_Simple(b *testing.B) {
	src := getSimpleTestData()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyCopier(src)
	}
}

func BenchmarkDeepCopyMohae_Simple(b *testing.B) {
	src := getSimpleTestData()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyMohae(src)
	}
}

func BenchmarkDeepCopyNative_Simple(b *testing.B) {
	src := getSimpleTestData()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyNative(src)
	}
}

// Benchmarks for Complex Struct
func BenchmarkDeepCopyCopier_Complex(b *testing.B) {
	src := getComplexTestData()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyCopier(src)
	}
}

func BenchmarkDeepCopyMohae_Complex(b *testing.B) {
	src := getComplexTestData()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyMohae(src)
	}
}

func BenchmarkDeepCopyNative_Complex(b *testing.B) {
	src := getComplexTestData()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyNative(src)
	}
}

// Benchmarks for Slice of Structs
func BenchmarkDeepCopyCopier_Slice(b *testing.B) {
	src := []SimpleStruct{
		getSimpleTestData(),
		getSimpleTestData(),
		getSimpleTestData(),
		getSimpleTestData(),
		getSimpleTestData(),
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyCopier(src)
	}
}

func BenchmarkDeepCopyMohae_Slice(b *testing.B) {
	src := []SimpleStruct{
		getSimpleTestData(),
		getSimpleTestData(),
		getSimpleTestData(),
		getSimpleTestData(),
		getSimpleTestData(),
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyMohae(src)
	}
}

func BenchmarkDeepCopyNative_Slice(b *testing.B) {
	src := []SimpleStruct{
		getSimpleTestData(),
		getSimpleTestData(),
		getSimpleTestData(),
		getSimpleTestData(),
		getSimpleTestData(),
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyNative(src)
	}
}

// Benchmarks for Map
func BenchmarkDeepCopyCopier_Map(b *testing.B) {
	src := map[string]interface{}{
		"key1": "value1",
		"key2": 123,
		"key3": true,
		"key4": []string{"a", "b", "c"},
		"key5": map[string]string{
			"nested1": "value1",
			"nested2": "value2",
		},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyCopier(src)
	}
}

func BenchmarkDeepCopyMohae_Map(b *testing.B) {
	src := map[string]interface{}{
		"key1": "value1",
		"key2": 123,
		"key3": true,
		"key4": []string{"a", "b", "c"},
		"key5": map[string]string{
			"nested1": "value1",
			"nested2": "value2",
		},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyMohae(src)
	}
}

func BenchmarkDeepCopyNative_Map(b *testing.B) {
	src := map[string]interface{}{
		"key1": "value1",
		"key2": 123,
		"key3": true,
		"key4": []string{"a", "b", "c"},
		"key5": map[string]string{
			"nested1": "value1",
			"nested2": "value2",
		},
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = deepcopy.DeepCopyNative(src)
	}
}
