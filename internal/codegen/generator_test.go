package codegen

import (
	"fmt"
	"strings"
	"testing"

	"github.com/SivaprasadTamatam/cibp/internal/parser"
)

func TestGoGenerator_GenerateStruct(t *testing.T) {
	generator := NewGoGenerator()

	structDef := parser.ParsedStruct{
		Name: "User",
		Fields: []parser.ParsedField{
			{Number: 1, Name: "id", Type: "uint64", Required: true},
			{Number: 2, Name: "username", Type: "string", Required: true},
			{Number: 3, Name: "email", Type: "string", Required: true},
			{Number: 4, Name: "age", Type: "uint32", Optional: true},
			{Number: 5, Name: "roles", Type: "string", Repeated: true},
			{Number: 6, Name: "active", Type: "bool", Default: "true"},
		},
	}

	result := generator.generateStruct(structDef)

	// Check that the struct is properly formatted
	if !strings.Contains(result, "type User struct") {
		t.Error("Generated struct should contain 'type User struct'")
	}

	// Check field generation
	expectedFields := []string{
		"Id uint64 `cibp:\"1\"`",
		"Username string `cibp:\"2\"`",
		"Email string `cibp:\"3\"`",
		"Age uint32 `cibp:\"4\" cibp_optional:\"true\"`",
		"Roles []string `cibp:\"5\"`",
		"Active bool `cibp:\"6\" cibp_default:\"true\"`",
	}

	for _, expectedField := range expectedFields {
		if !strings.Contains(result, expectedField) {
			t.Errorf("Generated struct should contain field: %s\nActual result:\n%s", expectedField, result)
		}
	}
}

func TestGoGenerator_GenerateEnum(t *testing.T) {
	generator := NewGoGenerator()

	enumDef := parser.ParsedEnum{
		Name: "Status",
		Values: []parser.ParsedEnumValue{
			{Name: "UNKNOWN", Value: 0},
			{Name: "ACTIVE", Value: 1},
			{Name: "INACTIVE", Value: 2},
		},
	}

	result := generator.generateEnum(enumDef)

	// Check type definition
	if !strings.Contains(result, "type Status int32") {
		t.Error("Generated enum should contain 'type Status int32'")
	}

	// Check constants
	expectedConstants := []string{
		"Status_UNKNOWN Status = 0",
		"Status_ACTIVE Status = 1",
		"Status_INACTIVE Status = 2",
	}

	for _, expectedConstant := range expectedConstants {
		if !strings.Contains(result, expectedConstant) {
			t.Errorf("Generated enum should contain constant: %s", expectedConstant)
		}
	}

	// Check String method
	if !strings.Contains(result, "func (e Status) String() string") {
		t.Error("Generated enum should contain String method")
	}

	// Check switch cases
	if !strings.Contains(result, "case Status_UNKNOWN:") {
		t.Error("Generated enum should contain switch case for UNKNOWN")
	}
}

func TestGoGenerator_Generate_FullSchema(t *testing.T) {
	generator := NewGoGenerator()
	generator.SetOption("package", "testpkg")

	schema := &parser.ParsedSchema{
		Name:      "TestSchema",
		Version:   "1.0.0",
		Namespace: "test.example",
		ID:        42,
		Structs: []parser.ParsedStruct{
			{
				Name: "User",
				Fields: []parser.ParsedField{
					{Number: 1, Name: "id", Type: "uint64", Required: true},
					{Number: 2, Name: "name", Type: "string", Required: true},
				},
			},
		},
		Enums: []parser.ParsedEnum{
			{
				Name: "Status",
				Values: []parser.ParsedEnumValue{
					{Name: "ACTIVE", Value: 1},
					{Name: "INACTIVE", Value: 2},
				},
			},
		},
	}

	files, err := generator.Generate(schema)
	if err != nil {
		t.Fatalf("Failed to generate code: %v", err)
	}

	if len(files) != 2 {
		t.Fatalf("Expected 2 files, got %d", len(files))
	}

	// Check types file
	typesFile := files[0]
	if !strings.HasSuffix(typesFile.Name, "_types.go") {
		t.Error("First file should be types file")
	}

	typesContent := string(typesFile.Content)
	if !strings.Contains(typesContent, "package testpkg") {
		t.Error("Types file should use specified package name")
	}

	if !strings.Contains(typesContent, "type User struct") {
		t.Error("Types file should contain User struct")
	}

	if !strings.Contains(typesContent, "type Status int32") {
		t.Error("Types file should contain Status enum")
	}

	// Check codec file
	codecFile := files[1]
	if !strings.HasSuffix(codecFile.Name, "_codec.go") {
		t.Error("Second file should be codec file")
	}

	codecContent := string(codecFile.Content)
	if !strings.Contains(codecContent, "package testpkg") {
		t.Error("Codec file should use specified package name")
	}

	if !strings.Contains(codecContent, "TestSchemaSchema") {
		t.Error("Codec file should contain schema variable")
	}

	if !strings.Contains(codecContent, "func createSchema()") {
		t.Error("Codec file should contain createSchema function")
	}
}

func TestMapTypeToGo(t *testing.T) {
	generator := NewGoGenerator()

	testCases := []struct {
		cibpType string
		repeated bool
		expected string
	}{
		{"int8", false, "int8"},
		{"int16", false, "int16"},
		{"int32", false, "int32"},
		{"int64", false, "int64"},
		{"uint8", false, "uint8"},
		{"uint16", false, "uint16"},
		{"uint32", false, "uint32"},
		{"uint64", false, "uint64"},
		{"float32", false, "float32"},
		{"float64", false, "float64"},
		{"bool", false, "bool"},
		{"string", false, "string"},
		{"bytes", false, "[]byte"},
		{"string", true, "[]string"},
		{"uint32", true, "[]uint32"},
		{"CustomType", false, "CustomType"},
		{"CustomType", true, "[]CustomType"},
	}

	for _, tc := range testCases {
		name := fmt.Sprintf("%s_repeated_%t", tc.cibpType, tc.repeated)
		t.Run(name, func(t *testing.T) {
			result := generator.mapTypeToGo(tc.cibpType, tc.repeated)
			if result != tc.expected {
				t.Errorf("mapTypeToGo(%s, %t): expected %s, got %s",
					tc.cibpType, tc.repeated, tc.expected, result)
			}
		})
	}
}

func TestToPascalCase(t *testing.T) {
	generator := NewGoGenerator()

	testCases := []struct {
		input    string
		expected string
	}{
		{"name", "Name"},
		{"user_id", "UserId"},
		{"first_name", "FirstName"},
		{"camelCase", "CamelCase"},
		{"already_pascal", "AlreadyPascal"},
		{"a", "A"},
		{"", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			result := generator.toPascalCase(tc.input)
			if result != tc.expected {
				t.Errorf("toPascalCase(%s): expected %s, got %s",
					tc.input, tc.expected, result)
			}
		})
	}
}

func TestGetZeroValue(t *testing.T) {
	generator := NewGoGenerator()

	testCases := []struct {
		goType   string
		expected string
	}{
		{"string", `""`},
		{"bool", "false"},
		{"[]byte", "[]byte{}"},
		{"int8", "int64(0)"},
		{"int16", "int64(0)"},
		{"int32", "int64(0)"},
		{"int64", "int64(0)"},
		{"uint8", "uint64(0)"},
		{"uint16", "uint64(0)"},
		{"uint32", "uint64(0)"},
		{"uint64", "uint64(0)"},
		{"float32", "float64(0)"},
		{"float64", "float64(0)"},
		{"[]string", "[]string{}"},
		{"[]int32", "[]int32{}"},
		{"CustomType", "CustomType{}"},
	}

	for _, tc := range testCases {
		t.Run(tc.goType, func(t *testing.T) {
			result := generator.getZeroValue(tc.goType)
			if result != tc.expected {
				t.Errorf("getZeroValue(%s): expected %s, got %s",
					tc.goType, tc.expected, result)
			}
		})
	}
}

func TestGeneratorOptions(t *testing.T) {
	generator := NewGoGenerator()

	// Test setting and getting options
	generator.SetOption("package", "mypackage")
	generator.SetOption("prefix", "My")

	if generator.GetOption("package") != "mypackage" {
		t.Error("Option 'package' not set correctly")
	}

	if generator.GetOption("prefix") != "My" {
		t.Error("Option 'prefix' not set correctly")
	}

	if generator.GetOption("nonexistent") != "" {
		t.Error("Nonexistent option should return empty string")
	}
}

func TestUnsupportedGenerators(t *testing.T) {
	testCases := []struct {
		name      string
		generator Generator
	}{
		{"C", NewCGenerator()},
		{"Python", NewPythonGenerator()},
		{"Rust", NewRustGenerator()},
	}

	schema := &parser.ParsedSchema{
		Name: "Test",
		Structs: []parser.ParsedStruct{
			{Name: "User", Fields: []parser.ParsedField{}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.generator.Generate(schema)
			if err == nil {
				t.Errorf("%s generator should return error for unimplemented functionality", tc.name)
			}
			if !strings.Contains(err.Error(), "not yet implemented") {
				t.Errorf("Error should mention 'not yet implemented', got: %v", err)
			}
		})
	}
}
