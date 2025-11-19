package parser

import (
	"bufio"
	"reflect"
	"strings"
	"testing"
)

func TestParseSchemaFile_Valid(t *testing.T) {
	// Create a test schema content
	schemaContent := `
schema UserService {
	version: "1.0.0"
	namespace: "example.user"
	description: "User management service schema"
	id: 42

	struct User {
		1: uint64 id
		2: string username  
		3: string email
		4: optional uint32 age
		5: repeated string roles
		6: bool active = true
	}

	enum UserStatus {
		UNKNOWN = 0
		ACTIVE = 1
		SUSPENDED = 2
		DELETED = 3
	}
}
`

	// Parse the schema
	schema, err := parseSchemaContent(schemaContent)
	if err != nil {
		t.Fatalf("Failed to parse schema: %v", err)
	}

	// Verify basic properties
	if schema.Name != "UserService" {
		t.Errorf("Expected schema name 'UserService', got '%s'", schema.Name)
	}
	if schema.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", schema.Version)
	}
	if schema.Namespace != "example.user" {
		t.Errorf("Expected namespace 'example.user', got '%s'", schema.Namespace)
	}
	if schema.ID != 42 {
		t.Errorf("Expected ID 42, got %d", schema.ID)
	}

	// Verify structs
	if len(schema.Structs) != 1 {
		t.Fatalf("Expected 1 struct, got %d", len(schema.Structs))
	}

	user := schema.Structs[0]
	if user.Name != "User" {
		t.Errorf("Expected struct name 'User', got '%s'", user.Name)
	}

	if len(user.Fields) != 6 {
		t.Fatalf("Expected 6 fields, got %d", len(user.Fields))
	}

	// Test specific fields
	field := user.Fields[0]
	if field.Number != 1 || field.Name != "id" || field.Type != "uint64" || !field.Required {
		t.Errorf("Field 1 incorrect: %+v", field)
	}

	field = user.Fields[3] // age field
	if field.Number != 4 || field.Name != "age" || field.Type != "uint32" || !field.Optional {
		t.Errorf("Field 4 (age) incorrect: %+v", field)
	}

	field = user.Fields[4] // roles field
	if field.Number != 5 || field.Name != "roles" || field.Type != "string" || !field.Repeated {
		t.Errorf("Field 5 (roles) incorrect: %+v", field)
	}

	field = user.Fields[5] // active field with default
	if field.Number != 6 || field.Name != "active" || field.Type != "bool" || field.Default != "true" {
		t.Errorf("Field 6 (active) incorrect: %+v", field)
	}

	// Verify enums
	if len(schema.Enums) != 1 {
		t.Fatalf("Expected 1 enum, got %d", len(schema.Enums))
	}

	enum := schema.Enums[0]
	if enum.Name != "UserStatus" {
		t.Errorf("Expected enum name 'UserStatus', got '%s'", enum.Name)
	}

	if len(enum.Values) != 4 {
		t.Fatalf("Expected 4 enum values, got %d", len(enum.Values))
	}

	expectedValues := []struct {
		name  string
		value int32
	}{
		{"UNKNOWN", 0},
		{"ACTIVE", 1},
		{"SUSPENDED", 2},
		{"DELETED", 3},
	}

	for i, expected := range expectedValues {
		if enum.Values[i].Name != expected.name || enum.Values[i].Value != expected.value {
			t.Errorf("Enum value %d: expected %s=%d, got %s=%d",
				i, expected.name, expected.value,
				enum.Values[i].Name, enum.Values[i].Value)
		}
	}
}

func TestParseSchemaFile_InvalidSyntax(t *testing.T) {
	invalidSchemas := []struct {
		name    string
		content string
	}{
		{
			"Missing schema name",
			`schema {`,
		},
		{
			"Invalid field number",
			`schema Test {
				struct User {
					abc: string name
				}
			}`,
		},
		{
			"Missing field type",
			`schema Test {
				struct User {
					1: name
				}
			}`,
		},
		{
			"Invalid enum value",
			`schema Test {
				enum Status {
					ACTIVE = abc
				}
			}`,
		},
	}

	for _, tc := range invalidSchemas {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseSchemaContent(tc.content)
			if err == nil {
				t.Errorf("Expected parse error for invalid schema, but got none")
			}
		})
	}
}

func TestParseField_AllTypes(t *testing.T) {
	parser := &schemaParser{}

	testCases := []struct {
		input    string
		expected ParsedField
	}{
		{
			"1: string name",
			ParsedField{Number: 1, Type: "string", Name: "name", Required: true},
		},
		{
			"2: optional uint32 age",
			ParsedField{Number: 2, Type: "uint32", Name: "age", Optional: true, Required: false},
		},
		{
			"3: repeated string tags",
			ParsedField{Number: 3, Type: "string", Name: "tags", Repeated: true, Required: true},
		},
		{
			"4: bool active = true",
			ParsedField{Number: 4, Type: "bool", Name: "active", Required: true, Default: "true"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			field, err := parser.parseField(tc.input)
			if err != nil {
				t.Fatalf("Failed to parse field: %v", err)
			}

			if !reflect.DeepEqual(field, tc.expected) {
				t.Errorf("Expected %+v, got %+v", tc.expected, field)
			}
		})
	}
}

func TestParseEnum_Comprehensive(t *testing.T) {
	schemaContent := `
schema Test {
	version: "1.0.0"
	namespace: "test"
	id: 1

	enum Priority {
		LOW = 1
		NORMAL = 5
		HIGH = 10
		URGENT = 99
	}
}
`

	schema, err := parseSchemaContent(schemaContent)
	if err != nil {
		t.Fatalf("Failed to parse schema: %v", err)
	}

	if len(schema.Enums) != 1 {
		t.Fatalf("Expected 1 enum, got %d", len(schema.Enums))
	}

	enum := schema.Enums[0]
	expectedValues := map[string]int32{
		"LOW":    1,
		"NORMAL": 5,
		"HIGH":   10,
		"URGENT": 99,
	}

	if len(enum.Values) != len(expectedValues) {
		t.Fatalf("Expected %d enum values, got %d", len(expectedValues), len(enum.Values))
	}

	for _, value := range enum.Values {
		expected, exists := expectedValues[value.Name]
		if !exists {
			t.Errorf("Unexpected enum value: %s", value.Name)
		} else if value.Value != expected {
			t.Errorf("Enum value %s: expected %d, got %d", value.Name, expected, value.Value)
		}
	}
}

// Helper function to parse schema content from string
func parseSchemaContent(content string) (*ParsedSchema, error) {
	scanner := bufio.NewScanner(strings.NewReader(content))
	return parseWithScanner(scanner)
}

func TestValidateSchema(t *testing.T) {
	parser := &schemaParser{}

	testCases := []struct {
		input    string
		property string
		expected string
	}{
		{`version: "1.0.0"`, "version", "1.0.0"},
		{`version: 1.0.0`, "version", "1.0.0"},
		{`namespace: "com.example.test"`, "namespace", "com.example.test"},
		{`description: "A test schema"`, "description", "A test schema"},
		{`id: 42`, "id", "42"},
	}

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			result := parser.parseProperty(tc.input, tc.property)
			if result != tc.expected {
				t.Errorf("Expected '%s', got '%s'", tc.expected, result)
			}
		})
	}
}
