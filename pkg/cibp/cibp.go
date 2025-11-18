// Package cibp implements the Compact Interoperable Binary Protocol.
//
// CIBP is a zero-copy binary serialization format optimized for speed,
// compactness, and cross-language interoperability.
//
// Key Features:
//   - Zero-copy field access
//   - Fixed-width field layout
//   - Offset-table based field lookup
//   - Schema evolution support
//   - Cross-language consistency
//
// Basic Usage:
//
//	// Define a message type
//	type Person struct {
//	    Name string `cibp:"1"`
//	    Age  uint32 `cibp:"2"`
//	}
//
//	// Encode a message
//	person := Person{Name: "Alice", Age: 30}
//	data, err := cibp.Encode(person)
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Decode a message
//	var decoded Person
//	err = cibp.Decode(data, &decoded)
//	if err != nil {
//	    log.Fatal(err)
//	}
package cibp

import (
	"encoding/binary"
	"errors"
	"fmt"
	"reflect"
	"sort"
)

// Version constants
const (
	MagicBytes      = "CIBP"
	ProtocolVersion = 0x01
	HeaderSize      = 16
	OffsetSize      = 4
)

// Wire format flag bits
const (
	FlagCompression = 1 << 0
	FlagEncryption  = 1 << 1
	FlagExtSchemaID = 1 << 2
	FlagChecksums   = 1 << 3
)

// Special offset value for missing optional fields
const MissingFieldOffset = 0xFFFFFFFF

// Common errors
var (
	ErrInvalidMagic       = errors.New("invalid CIBP magic bytes")
	ErrUnsupportedVersion = errors.New("unsupported protocol version")
	ErrInvalidHeader      = errors.New("invalid header format")
	ErrFieldNotFound      = errors.New("field not found")
	ErrInvalidOffset      = errors.New("invalid field offset")
	ErrInvalidFieldType   = errors.New("invalid field type")
	ErrSchemaRequired     = errors.New("schema definition required")
)

// Header represents the CIBP wire format header
type Header struct {
	Magic      [4]byte // "CIBP"
	Version    uint8   // Protocol version
	Flags      uint8   // Feature flags
	SchemaID   uint16  // Schema identifier
	FieldCount uint16  // Number of fields
	DataLength uint32  // Length of data section
	Reserved   uint16  // Must be zero
}

// Field represents a field definition in a schema
type Field struct {
	Number   uint16       // Field number from schema
	Name     string       // Field name
	Type     reflect.Type // Go type
	Required bool         // Whether field is required
	Default  interface{}  // Default value for optional fields
}

// Schema defines the structure of a CIBP message
type Schema struct {
	ID           uint16           // Schema identifier
	Version      string           // Schema version
	Namespace    string           // Schema namespace
	Fields       []Field          // Field definitions
	FieldMap     map[uint16]Field // Field lookup by number
	FieldsByName map[string]Field // Field lookup by name
}

// Message represents an encoded CIBP message
type Message struct {
	Header      Header
	OffsetTable []uint32
	Data        []byte
	Schema      *Schema
}

// NewSchema creates a new schema definition
func NewSchema(id uint16, version, namespace string) *Schema {
	return &Schema{
		ID:           id,
		Version:      version,
		Namespace:    namespace,
		Fields:       make([]Field, 0),
		FieldMap:     make(map[uint16]Field),
		FieldsByName: make(map[string]Field),
	}
}

// AddField adds a field to the schema
func (s *Schema) AddField(number uint16, name string, fieldType reflect.Type, required bool, defaultVal interface{}) error {
	if _, exists := s.FieldMap[number]; exists {
		return fmt.Errorf("field number %d already exists", number)
	}

	if _, exists := s.FieldsByName[name]; exists {
		return fmt.Errorf("field name %s already exists", name)
	}

	field := Field{
		Number:   number,
		Name:     name,
		Type:     fieldType,
		Required: required,
		Default:  defaultVal,
	}

	s.Fields = append(s.Fields, field)
	s.FieldMap[number] = field
	s.FieldsByName[name] = field

	// Keep fields sorted by number for consistent encoding
	sort.Slice(s.Fields, func(i, j int) bool {
		return s.Fields[i].Number < s.Fields[j].Number
	})

	return nil
}

// GetField retrieves a field by number
func (s *Schema) GetField(number uint16) (Field, bool) {
	field, exists := s.FieldMap[number]
	return field, exists
}

// GetFieldByName retrieves a field by name
func (s *Schema) GetFieldByName(name string) (Field, bool) {
	field, exists := s.FieldsByName[name]
	return field, exists
}

// Validate checks schema consistency
func (s *Schema) Validate() error {
	if len(s.Fields) == 0 {
		return errors.New("schema must have at least one field")
	}

	if len(s.Fields) > 65535 {
		return errors.New("schema cannot have more than 65535 fields")
	}

	// Check for duplicate field numbers
	seen := make(map[uint16]bool)
	for _, field := range s.Fields {
		if field.Number == 0 {
			return fmt.Errorf("field %s has invalid number 0", field.Name)
		}
		if seen[field.Number] {
			return fmt.Errorf("duplicate field number %d", field.Number)
		}
		seen[field.Number] = true
	}

	return nil
}

// EncodeHeader encodes the CIBP header to bytes
func (h *Header) Encode() []byte {
	buf := make([]byte, HeaderSize)

	copy(buf[0:4], h.Magic[:])
	buf[4] = h.Version
	buf[5] = h.Flags
	binary.LittleEndian.PutUint16(buf[6:8], h.SchemaID)
	binary.LittleEndian.PutUint16(buf[8:10], h.FieldCount)
	binary.LittleEndian.PutUint32(buf[10:14], h.DataLength)
	binary.LittleEndian.PutUint16(buf[14:16], h.Reserved)

	return buf
}

// DecodeHeader decodes a CIBP header from bytes
func DecodeHeader(data []byte) (*Header, error) {
	if len(data) < HeaderSize {
		return nil, ErrInvalidHeader
	}

	h := &Header{}
	copy(h.Magic[:], data[0:4])

	// Validate magic bytes
	if string(h.Magic[:]) != MagicBytes {
		return nil, ErrInvalidMagic
	}

	h.Version = data[4]
	if h.Version != ProtocolVersion {
		return nil, ErrUnsupportedVersion
	}

	h.Flags = data[5]
	h.SchemaID = binary.LittleEndian.Uint16(data[6:8])
	h.FieldCount = binary.LittleEndian.Uint16(data[8:10])
	h.DataLength = binary.LittleEndian.Uint32(data[10:14])
	h.Reserved = binary.LittleEndian.Uint16(data[14:16])

	if h.Reserved != 0 {
		return nil, ErrInvalidHeader
	}

	return h, nil
}

// Validate checks header consistency
func (h *Header) Validate() error {
	if string(h.Magic[:]) != MagicBytes {
		return ErrInvalidMagic
	}

	if h.Version != ProtocolVersion {
		return ErrUnsupportedVersion
	}

	if h.Reserved != 0 {
		return ErrInvalidHeader
	}

	return nil
}

// String returns a string representation of the header
func (h *Header) String() string {
	return fmt.Sprintf("CIBP Header{Version: %d, SchemaID: %d, FieldCount: %d, DataLength: %d, Flags: 0x%02x}",
		h.Version, h.SchemaID, h.FieldCount, h.DataLength, h.Flags)
}
