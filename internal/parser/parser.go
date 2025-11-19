// Package parser implements CIBP schema (.cibp) file parsing
package parser

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// ParsedSchema represents a parsed .cibp schema file
type ParsedSchema struct {
	Name        string
	Version     string
	Namespace   string
	Description string
	ID          uint16
	Structs     []ParsedStruct
	Enums       []ParsedEnum
	Imports     []ParsedImport
}

// ParsedStruct represents a parsed struct definition
type ParsedStruct struct {
	Name        string
	Fields      []ParsedField
	Description string
}

// ParsedField represents a parsed struct field
type ParsedField struct {
	Number      uint16
	Name        string
	Type        string
	Required    bool
	Repeated    bool
	Optional    bool
	Default     string
	Description string
}

// ParsedEnum represents a parsed enum definition
type ParsedEnum struct {
	Name        string
	Values      []ParsedEnumValue
	Description string
}

// ParsedEnumValue represents a parsed enum value
type ParsedEnumValue struct {
	Name  string
	Value int32
}

// ParsedImport represents a parsed import statement
type ParsedImport struct {
	Path  string
	Types []string
	Alias string
}

// ParseSchemaFile parses a .cibp schema file
func ParseSchemaFile(filename string) (*ParsedSchema, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	return parseWithScanner(scanner)
}

// parseWithScanner parses schema using a provided scanner
func parseWithScanner(scanner *bufio.Scanner) (*ParsedSchema, error) {
	parser := &schemaParser{
		scanner: scanner,
		line:    0,
	}

	return parser.parse()
}

type schemaParser struct {
	scanner *bufio.Scanner
	line    int
	current string
}

func (p *schemaParser) parse() (*ParsedSchema, error) {
	schema := &ParsedSchema{
		Structs: make([]ParsedStruct, 0),
		Enums:   make([]ParsedEnum, 0),
		Imports: make([]ParsedImport, 0),
	}

	for p.nextLine() {
		line := strings.TrimSpace(p.current)

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		// Parse schema declaration
		if strings.HasPrefix(line, "schema ") {
			err := p.parseSchemaDecl(schema, line)
			if err != nil {
				return nil, err
			}
		} else if strings.HasPrefix(line, "import ") {
			err := p.parseImport(schema, line)
			if err != nil {
				return nil, err
			}
		} else if strings.HasPrefix(line, "struct ") {
			err := p.parseStruct(schema, line)
			if err != nil {
				return nil, err
			}
		} else if strings.HasPrefix(line, "enum ") {
			err := p.parseEnum(schema, line)
			if err != nil {
				return nil, err
			}
		} else if line == "}" {
			// End of schema block - this is expected
			continue
		} else if line != "" {
			return nil, fmt.Errorf("line %d: unexpected declaration: %s", p.line, line)
		}
	}

	// Validate the parsed schema
	if err := p.validateSchema(schema); err != nil {
		return nil, fmt.Errorf("schema validation failed: %v", err)
	}

	return schema, nil
}

func (p *schemaParser) nextLine() bool {
	if p.scanner.Scan() {
		p.line++
		p.current = p.scanner.Text()
		return true
	}
	return false
}

func (p *schemaParser) parseSchemaDecl(schema *ParsedSchema, line string) error {
	// Parse: schema SchemaName {
	re := regexp.MustCompile(`schema\s+(\w+)\s*\{`)
	matches := re.FindStringSubmatch(line)
	if len(matches) < 2 {
		return fmt.Errorf("line %d: invalid schema declaration", p.line)
	}

	schema.Name = matches[1]

	// Parse everything inside the schema block
	for p.nextLine() {
		line := strings.TrimSpace(p.current)
		if line == "}" {
			break
		}
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		// Parse schema properties and nested declarations
		if strings.Contains(line, ":") {
			// This is a schema property
			if strings.HasPrefix(line, "version:") {
				schema.Version = p.parseProperty(line, "version")
			} else if strings.HasPrefix(line, "namespace:") {
				schema.Namespace = p.parseProperty(line, "namespace")
			} else if strings.HasPrefix(line, "description:") {
				schema.Description = p.parseProperty(line, "description")
			} else if strings.HasPrefix(line, "id:") {
				idStr := p.parseProperty(line, "id")
				id, err := strconv.ParseUint(idStr, 10, 16)
				if err != nil {
					return fmt.Errorf("line %d: invalid schema ID: %v", p.line, err)
				}
				schema.ID = uint16(id)
			}
		} else if strings.HasPrefix(line, "struct ") {
			err := p.parseStruct(schema, line)
			if err != nil {
				return err
			}
		} else if strings.HasPrefix(line, "enum ") {
			err := p.parseEnum(schema, line)
			if err != nil {
				return err
			}
		} else if strings.HasPrefix(line, "import ") {
			err := p.parseImport(schema, line)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (p *schemaParser) parseProperty(line, property string) string {
	parts := strings.SplitN(line, ":", 2)
	if len(parts) < 2 {
		return ""
	}
	value := strings.TrimSpace(parts[1])
	// Remove quotes if present
	if strings.HasPrefix(value, `"`) && strings.HasSuffix(value, `"`) {
		value = value[1 : len(value)-1]
	}
	return value
}

func (p *schemaParser) parseImport(schema *ParsedSchema, line string) error {
	// TODO: Implement import parsing
	return nil
}

func (p *schemaParser) parseStruct(schema *ParsedSchema, line string) error {
	// Parse: struct StructName {
	re := regexp.MustCompile(`struct\s+(\w+)\s*\{`)
	matches := re.FindStringSubmatch(line)
	if len(matches) < 2 {
		return fmt.Errorf("line %d: invalid struct declaration", p.line)
	}

	structDef := ParsedStruct{
		Name:   matches[1],
		Fields: make([]ParsedField, 0),
	}

	// Parse struct fields
	for p.nextLine() {
		line := strings.TrimSpace(p.current)
		if line == "}" {
			break
		}
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		field, err := p.parseField(line)
		if err != nil {
			return fmt.Errorf("line %d: %v", p.line, err)
		}
		structDef.Fields = append(structDef.Fields, field)
	}

	schema.Structs = append(schema.Structs, structDef)
	return nil
}

func (p *schemaParser) parseField(line string) (ParsedField, error) {
	// Parse: 1: type field_name = default
	// Parse: 1: optional type field_name
	// Parse: 1: repeated type field_name

	field := ParsedField{Required: true}

	// Split by colon
	parts := strings.SplitN(line, ":", 2)
	if len(parts) < 2 {
		return field, fmt.Errorf("invalid field format")
	}

	// Parse field number
	fieldNum, err := strconv.ParseUint(strings.TrimSpace(parts[0]), 10, 16)
	if err != nil {
		return field, fmt.Errorf("invalid field number: %v", err)
	}
	field.Number = uint16(fieldNum)

	// Parse field declaration
	decl := strings.TrimSpace(parts[1])
	tokens := strings.Fields(decl)
	if len(tokens) < 2 {
		return field, fmt.Errorf("invalid field declaration")
	}

	i := 0
	// Check for modifiers
	if tokens[i] == "optional" {
		field.Optional = true
		field.Required = false
		i++
	} else if tokens[i] == "repeated" {
		field.Repeated = true
		i++
	}

	if i >= len(tokens) {
		return field, fmt.Errorf("missing field type")
	}

	field.Type = tokens[i]
	i++

	if i >= len(tokens) {
		return field, fmt.Errorf("missing field name")
	}

	field.Name = tokens[i]

	// Check for default value
	if strings.Contains(decl, "=") {
		parts := strings.SplitN(decl, "=", 2)
		if len(parts) == 2 {
			field.Default = strings.TrimSpace(parts[1])
		}
	}

	return field, nil
}

func (p *schemaParser) parseEnum(schema *ParsedSchema, line string) error {
	// Parse: enum EnumName {
	re := regexp.MustCompile(`enum\s+(\w+)\s*\{`)
	matches := re.FindStringSubmatch(line)
	if len(matches) < 2 {
		return fmt.Errorf("line %d: invalid enum declaration", p.line)
	}

	enumDef := ParsedEnum{
		Name:   matches[1],
		Values: make([]ParsedEnumValue, 0),
	}

	// Parse enum values
	for p.nextLine() {
		line := strings.TrimSpace(p.current)
		if line == "}" {
			break
		}
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

		// Parse: NAME = value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("line %d: invalid enum value format", p.line)
		}

		name := strings.TrimSpace(parts[0])
		valueStr := strings.TrimSpace(parts[1])
		value, err := strconv.ParseInt(valueStr, 10, 32)
		if err != nil {
			return fmt.Errorf("line %d: invalid enum value: %v", p.line, err)
		}

		enumDef.Values = append(enumDef.Values, ParsedEnumValue{
			Name:  name,
			Value: int32(value),
		})
	}

	schema.Enums = append(schema.Enums, enumDef)
	return nil
}

// validateSchema checks the parsed schema for consistency and errors
func (p *schemaParser) validateSchema(schema *ParsedSchema) error {
	if schema.Name == "" {
		return fmt.Errorf("schema name is required")
	}
	if schema.Version == "" {
		return fmt.Errorf("schema version is required")
	}
	if schema.Namespace == "" {
		return fmt.Errorf("schema namespace is required")
	}

	// Check for duplicate struct names
	structNames := make(map[string]bool)
	for _, structDef := range schema.Structs {
		if structNames[structDef.Name] {
			return fmt.Errorf("duplicate struct name: %s", structDef.Name)
		}
		structNames[structDef.Name] = true

		// Check for duplicate field numbers within structs
		fieldNumbers := make(map[uint16]string)
		fieldNames := make(map[string]bool)
		for _, field := range structDef.Fields {
			if existingField, exists := fieldNumbers[field.Number]; exists {
				return fmt.Errorf("struct %s: duplicate field number %d (fields %s and %s)",
					structDef.Name, field.Number, existingField, field.Name)
			}
			fieldNumbers[field.Number] = field.Name

			if fieldNames[field.Name] {
				return fmt.Errorf("struct %s: duplicate field name: %s", structDef.Name, field.Name)
			}
			fieldNames[field.Name] = true

			// Validate field number range
			if field.Number == 0 || field.Number > 65535 {
				return fmt.Errorf("struct %s: field %s has invalid number %d (must be 1-65535)",
					structDef.Name, field.Name, field.Number)
			}
		}
	}

	// Check for duplicate enum names
	enumNames := make(map[string]bool)
	for _, enumDef := range schema.Enums {
		if enumNames[enumDef.Name] {
			return fmt.Errorf("duplicate enum name: %s", enumDef.Name)
		}
		enumNames[enumDef.Name] = true

		// Check for duplicate enum values
		enumValues := make(map[int32]string)
		enumValueNames := make(map[string]bool)
		for _, value := range enumDef.Values {
			if existingValue, exists := enumValues[value.Value]; exists {
				return fmt.Errorf("enum %s: duplicate value %d (names %s and %s)",
					enumDef.Name, value.Value, existingValue, value.Name)
			}
			enumValues[value.Value] = value.Name

			if enumValueNames[value.Name] {
				return fmt.Errorf("enum %s: duplicate value name: %s", enumDef.Name, value.Name)
			}
			enumValueNames[value.Name] = true
		}
	}

	return nil
}
