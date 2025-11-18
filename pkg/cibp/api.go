package cibp

import (
	"encoding/binary"
	"fmt"
	"reflect"
)

// Global schema registry for convenience functions
var schemas = make(map[uint16]*Schema)

// RegisterSchema registers a schema globally for use with convenience functions
func RegisterSchema(schema *Schema) error {
	if err := schema.Validate(); err != nil {
		return fmt.Errorf("invalid schema: %v", err)
	}

	schemas[schema.ID] = schema
	return nil
}

// GetRegisteredSchema retrieves a registered schema by ID
func GetRegisteredSchema(id uint16) (*Schema, bool) {
	schema, exists := schemas[id]
	return schema, exists
}

// Encode encodes a value using its registered schema
func Encode(v interface{}) ([]byte, error) {
	schema, err := inferSchema(v)
	if err != nil {
		return nil, err
	}

	encoder := NewEncoder(schema)
	return encoder.Encode(v)
}

// Decode decodes data into a value using its registered schema
func Decode(data []byte, v interface{}) error {
	// First, parse header to get schema ID
	header, err := DecodeHeader(data)
	if err != nil {
		return fmt.Errorf("failed to parse header: %v", err)
	}

	schema, exists := schemas[header.SchemaID]
	if !exists {
		return fmt.Errorf("schema %d not registered", header.SchemaID)
	}

	decoder := NewDecoder(schema)
	return decoder.Decode(data, v)
}

// MustEncode encodes a value and panics on error
func MustEncode(v interface{}) []byte {
	data, err := Encode(v)
	if err != nil {
		panic(fmt.Sprintf("CIBP encode failed: %v", err))
	}
	return data
}

// MustDecode decodes data and panics on error
func MustDecode(data []byte, v interface{}) {
	if err := Decode(data, v); err != nil {
		panic(fmt.Sprintf("CIBP decode failed: %v", err))
	}
}

// inferSchema attempts to infer schema from value type and tags
func inferSchema(v interface{}) (*Schema, error) {
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return nil, fmt.Errorf("can only infer schema for struct types")
	}

	structType := val.Type()

	// Check if we already have a cached schema for this type
	for _, schema := range schemas {
		if schema.Namespace == structType.PkgPath()+"."+structType.Name() {
			return schema, nil
		}
	}

	return nil, fmt.Errorf("no schema registered for type %v", structType)
}

// DefineSchema creates a schema from struct type and CIBP tags
func DefineSchema(id uint16, version, namespace string, structType interface{}) (*Schema, error) {
	t := reflect.TypeOf(structType)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("can only define schema for struct types")
	}

	schema := NewSchema(id, version, namespace)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Parse CIBP field tag
		tag := field.Tag.Get("cibp")
		if tag == "" {
			continue
		}

		var fieldNum uint16
		if _, err := fmt.Sscanf(tag, "%d", &fieldNum); err != nil {
			return nil, fmt.Errorf("invalid field tag %s: %v", tag, err)
		}

		// Check for optional/required modifier
		required := true
		if optionalTag := field.Tag.Get("cibp_optional"); optionalTag == "true" {
			required = false
		}

		// Get default value if specified
		var defaultVal interface{}
		if defaultTag := field.Tag.Get("cibp_default"); defaultTag != "" {
			// Parse default value based on field type
			var err error
			defaultVal, err = parseDefaultValue(defaultTag, field.Type)
			if err != nil {
				return nil, fmt.Errorf("invalid default value %s for field %s: %v",
					defaultTag, field.Name, err)
			}
		}

		if err := schema.AddField(fieldNum, field.Name, field.Type, required, defaultVal); err != nil {
			return nil, fmt.Errorf("failed to add field %s: %v", field.Name, err)
		}
	}

	return schema, nil
}

// parseDefaultValue parses a default value string into the appropriate type
func parseDefaultValue(value string, fieldType reflect.Type) (interface{}, error) {
	switch fieldType.Kind() {
	case reflect.Bool:
		return value == "true", nil
	case reflect.String:
		return value, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		var i int64
		if _, err := fmt.Sscanf(value, "%d", &i); err != nil {
			return nil, err
		}
		return i, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		var u uint64
		if _, err := fmt.Sscanf(value, "%d", &u); err != nil {
			return nil, err
		}
		return u, nil
	case reflect.Float32, reflect.Float64:
		var f float64
		if _, err := fmt.Sscanf(value, "%f", &f); err != nil {
			return nil, err
		}
		return f, nil
	default:
		return nil, fmt.Errorf("unsupported default value type: %v", fieldType.Kind())
	}
}

// SchemaFromStruct is a convenience function to create and register a schema from a struct
func SchemaFromStruct(id uint16, version string, v interface{}) (*Schema, error) {
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	namespace := t.PkgPath() + "." + t.Name()
	schema, err := DefineSchema(id, version, namespace, v)
	if err != nil {
		return nil, err
	}

	if err := RegisterSchema(schema); err != nil {
		return nil, err
	}

	return schema, nil
}

// EncodeWithSchema encodes a value with a specific schema
func EncodeWithSchema(schema *Schema, v interface{}) ([]byte, error) {
	encoder := NewEncoder(schema)
	return encoder.Encode(v)
}

// DecodeWithSchema decodes data with a specific schema
func DecodeWithSchema(schema *Schema, data []byte, v interface{}) error {
	decoder := NewDecoder(schema)
	return decoder.Decode(data, v)
}

// ValidateMessage validates a CIBP message without full decoding
func ValidateMessage(data []byte) error {
	// Parse header
	header, err := DecodeHeader(data)
	if err != nil {
		return fmt.Errorf("invalid header: %v", err)
	}

	// Validate header
	if err := header.Validate(); err != nil {
		return fmt.Errorf("invalid header: %v", err)
	}

	// Check minimum message size
	minSize := HeaderSize + int(header.FieldCount)*OffsetSize + int(header.DataLength)
	if len(data) < minSize {
		return fmt.Errorf("message too small: expected at least %d bytes, got %d",
			minSize, len(data))
	}

	// Validate offset table
	offsetStart := HeaderSize
	for i := 0; i < int(header.FieldCount); i++ {
		offsetPos := offsetStart + i*OffsetSize
		if offsetPos+OffsetSize > len(data) {
			return fmt.Errorf("offset table truncated at field %d", i)
		}

		offset := binary.LittleEndian.Uint32(data[offsetPos:])
		if offset != MissingFieldOffset && offset >= header.DataLength {
			return fmt.Errorf("field %d offset %d exceeds data length %d",
				i, offset, header.DataLength)
		}
	}

	return nil
}

// GetMessageInfo returns basic information about a CIBP message
func GetMessageInfo(data []byte) (*MessageInfo, error) {
	header, err := DecodeHeader(data)
	if err != nil {
		return nil, err
	}

	schema, hasSchema := schemas[header.SchemaID]

	info := &MessageInfo{
		SchemaID:    header.SchemaID,
		Version:     header.Version,
		FieldCount:  header.FieldCount,
		DataLength:  header.DataLength,
		Flags:       header.Flags,
		HasSchema:   hasSchema,
		MessageSize: len(data),
	}

	if hasSchema {
		info.SchemaVersion = schema.Version
		info.SchemaNamespace = schema.Namespace
	}

	return info, nil
}

// MessageInfo contains information about a CIBP message
type MessageInfo struct {
	SchemaID        uint16
	Version         uint8
	FieldCount      uint16
	DataLength      uint32
	Flags           uint8
	HasSchema       bool
	SchemaVersion   string
	SchemaNamespace string
	MessageSize     int
}

// String returns a string representation of the message info
func (m *MessageInfo) String() string {
	return fmt.Sprintf("CIBP Message{Schema: %d, Fields: %d, Size: %d bytes, Flags: 0x%02x}",
		m.SchemaID, m.FieldCount, m.MessageSize, m.Flags)
}

// Copy creates a deep copy of a CIBP message
func Copy(data []byte) []byte {
	result := make([]byte, len(data))
	copy(result, data)
	return result
}

// Equal compares two CIBP messages for equality
func Equal(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}
