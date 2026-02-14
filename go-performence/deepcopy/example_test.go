package deepcopy_test

import (
	"deepcopy"
	"fmt"
)

// Example demonstrates how to use the different deepcopy methods
func Example_usage() {
	// Define some sample data
	type Person struct {
		Name  string
		Age   int
		Email string
	}

	original := Person{
		Name:  "John Doe",
		Age:   30,
		Email: "john@example.com",
	}

	// Method 1: Using Copier (Best for complex structures)
	copied1 := deepcopy.DeepCopyCopier(original)
	fmt.Printf("Copier: %+v\n", copied1)

	// Method 2: Using Mohae (Best for simple structures)
	copied2 := deepcopy.DeepCopyMohae(original)
	fmt.Printf("Mohae: %+v\n", copied2)

	// Method 3: Using JSON (Avoid for performance-critical code)
	copied3 := deepcopy.DeepCopyNative(original)
	fmt.Printf("Native: %+v\n", copied3)
}

// Example_complexStructure shows how to copy complex nested structures
func Example_complexStructure() {
	type Address struct {
		Street string
		City   string
	}

	type User struct {
		Name     string
		Contacts []string
		Address  *Address
		Metadata map[string]interface{}
	}

	original := User{
		Name:     "Jane Smith",
		Contacts: []string{"email@test.com", "phone@test.com"},
		Address: &Address{
			Street: "123 Main St",
			City:   "Boston",
		},
		Metadata: map[string]interface{}{
			"role":   "admin",
			"active": true,
		},
	}

	// For complex structures like this, DeepCopyCopier is recommended
	copied := deepcopy.DeepCopyCopier(original)
	fmt.Printf("Copied complex structure: %+v\n", copied)

	// Verify it's a deep copy by modifying the original
	original.Contacts[0] = "changed@test.com"
	fmt.Printf("Original after change: %+v\n", original)
	fmt.Printf("Copy remains unchanged: %+v\n", copied)
}

// Example_slice shows how to copy slices
func Example_slice() {
	type Item struct {
		ID   int
		Name string
	}

	originalSlice := []Item{
		{ID: 1, Name: "Item 1"},
		{ID: 2, Name: "Item 2"},
		{ID: 3, Name: "Item 3"},
	}

	// DeepCopyCopier performs best with slices
	copiedSlice := deepcopy.DeepCopyCopier(originalSlice)
	fmt.Printf("Copied slice: %+v\n", copiedSlice)
}

// Example_map shows how to copy maps
func Example_map() {
	originalMap := map[string]interface{}{
		"name":   "Config",
		"value":  42,
		"active": true,
		"nested": map[string]string{
			"key1": "value1",
			"key2": "value2",
		},
	}

	// DeepCopyCopier handles maps efficiently
	copiedMap := deepcopy.DeepCopyCopier(originalMap)
	fmt.Printf("Copied map: %+v\n", copiedMap)
}

// Example_performanceTips provides guidance on choosing the right method
func Example_performanceTips() {
	fmt.Println("Performance Tips:")
	fmt.Println("=================")
	fmt.Println()
	fmt.Println("Use DeepCopyMohae when:")
	fmt.Println("  - Copying simple, flat structures")
	fmt.Println("  - Performance is critical")
	fmt.Println("  - Working with basic types")
	fmt.Println()
	fmt.Println("Use DeepCopyCopier when:")
	fmt.Println("  - Copying complex nested structures")
	fmt.Println("  - Working with slices and maps")
	fmt.Println("  - Need consistent performance")
	fmt.Println("  - Recommended for production use")
	fmt.Println()
	fmt.Println("Use DeepCopyNative when:")
	fmt.Println("  - Cannot use external dependencies")
	fmt.Println("  - Need JSON serialization compatibility")
	fmt.Println("  - Performance is not critical")
	fmt.Println()
	fmt.Println("Run ./run_benchmark.sh to see performance comparison")
	fmt.Println("on your specific hardware!")
}
