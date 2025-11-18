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
		}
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

	// Parse schema properties
	for p.nextLine() {
		line := strings.TrimSpace(p.current)
		if line == "}" {
			break
		}
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}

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
