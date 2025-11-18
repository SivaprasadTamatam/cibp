package cibp

import (
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
)

// Encoder handles encoding of Go values to CIBP wire format
type Encoder struct {
	schema *Schema
	buf    []byte
	pos    int
}

// NewEncoder creates a new encoder with the given schema
func NewEncoder(schema *Schema) *Encoder {
	return &Encoder{
		schema: schema,
		buf:    make([]byte, 0, 1024), // Initial capacity
		pos:    0,
	}
}

// Encode encodes a Go value to CIBP wire format
func (e *Encoder) Encode(v interface{}) ([]byte, error) {
	if e.schema == nil {
		return nil, ErrSchemaRequired
	}

	// Reset encoder state
	e.buf = e.buf[:0]
	e.pos = 0

	// Get reflection value
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Ptr {
		if val.IsNil() {
			return nil, fmt.Errorf("cannot encode nil pointer")
		}
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		return nil, fmt.Errorf("can only encode struct types, got %v", val.Kind())
	}

	// Collect field values
	fieldValues := make(map[uint16]interface{})
	structType := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := structType.Field(i)
		fieldVal := val.Field(i)

		// Parse CIBP field tag
		tag := field.Tag.Get("cibp")
		if tag == "" {
			continue // Skip fields without CIBP tags
		}

		var fieldNum uint16
		if _, err := fmt.Sscanf(tag, "%d", &fieldNum); err != nil {
			return nil, fmt.Errorf("invalid field tag %s: %v", tag, err)
		}

		// Verify field exists in schema
		schemaField, exists := e.schema.GetField(fieldNum)
		if !exists {
			return nil, fmt.Errorf("field %d not found in schema", fieldNum)
		}

		// Check if field is zero value and optional
		if !schemaField.Required && isZeroValue(fieldVal) {
			continue // Skip optional zero values
		}

		fieldValues[fieldNum] = fieldVal.Interface()
	}

	// Check required fields
	for _, schemaField := range e.schema.Fields {
		if schemaField.Required {
			if _, exists := fieldValues[schemaField.Number]; !exists {
				return nil, fmt.Errorf("required field %d (%s) is missing",
					schemaField.Number, schemaField.Name)
			}
		}
	}

	return e.encodeMessage(fieldValues)
}

// encodeMessage encodes field values into CIBP wire format
func (e *Encoder) encodeMessage(fieldValues map[uint16]interface{}) ([]byte, error) {
	// Calculate field count
	fieldCount := len(fieldValues)

	// Reserve space for header and offset table
	headerSize := HeaderSize
	offsetTableSize := fieldCount * OffsetSize
	dataStart := headerSize + offsetTableSize

	// Encode data section first to calculate offsets
	dataBytes, offsets, err := e.encodeDataSection(fieldValues)
	if err != nil {
		return nil, fmt.Errorf("failed to encode data section: %v", err)
	}

	// Create final buffer
	totalSize := dataStart + len(dataBytes)
	result := make([]byte, totalSize)

	// Encode header
	header := Header{
		Magic:      [4]byte{'C', 'I', 'B', 'P'},
		Version:    ProtocolVersion,
		Flags:      0, // No compression/encryption for now
		SchemaID:   e.schema.ID,
		FieldCount: uint16(fieldCount),
		DataLength: uint32(len(dataBytes)),
		Reserved:   0,
	}

	headerBytes := header.Encode()
	copy(result[0:HeaderSize], headerBytes)

	// Encode offset table
	offsetPos := HeaderSize
	for _, field := range e.schema.Fields {
		if offset, exists := offsets[field.Number]; exists {
			binary.LittleEndian.PutUint32(result[offsetPos:offsetPos+4], offset)
		} else {
			// Missing optional field
			binary.LittleEndian.PutUint32(result[offsetPos:offsetPos+4], MissingFieldOffset)
		}
		offsetPos += OffsetSize
	}

	// Copy data section
	copy(result[dataStart:], dataBytes)

	return result, nil
}

// encodeDataSection encodes all field data and returns data bytes and offset map
func (e *Encoder) encodeDataSection(fieldValues map[uint16]interface{}) ([]byte, map[uint16]uint32, error) {
	var dataBuf []byte
	offsets := make(map[uint16]uint32)

	// Encode fields in schema order
	for _, field := range e.schema.Fields {
		value, exists := fieldValues[field.Number]
		if !exists {
			continue // Optional field not present
		}

		// Record offset
		offsets[field.Number] = uint32(len(dataBuf))

		// Encode field value
		fieldData, err := e.encodeFieldValue(value, field.Type)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to encode field %d (%s): %v",
				field.Number, field.Name, err)
		}

		dataBuf = append(dataBuf, fieldData...)
	}

	return dataBuf, offsets, nil
}

// encodeFieldValue encodes a single field value based on its type
func (e *Encoder) encodeFieldValue(value interface{}, expectedType reflect.Type) ([]byte, error) {
	val := reflect.ValueOf(value)

	// Handle interface{} values
	if val.Type() != expectedType {
		// Try to convert
		if val.Type().ConvertibleTo(expectedType) {
			val = val.Convert(expectedType)
		} else {
			return nil, fmt.Errorf("type mismatch: expected %v, got %v", expectedType, val.Type())
		}
	}

	switch expectedType.Kind() {
	case reflect.Int8:
		return []byte{byte(val.Int())}, nil
	case reflect.Uint8:
		return []byte{byte(val.Uint())}, nil
	case reflect.Int16:
		buf := make([]byte, 2)
		binary.LittleEndian.PutUint16(buf, uint16(val.Int()))
		return buf, nil
	case reflect.Uint16:
		buf := make([]byte, 2)
		binary.LittleEndian.PutUint16(buf, uint16(val.Uint()))
		return buf, nil
	case reflect.Int32:
		buf := make([]byte, 4)
		binary.LittleEndian.PutUint32(buf, uint32(val.Int()))
		return buf, nil
	case reflect.Uint32:
		buf := make([]byte, 4)
		binary.LittleEndian.PutUint32(buf, uint32(val.Uint()))
		return buf, nil
	case reflect.Int64:
		buf := make([]byte, 8)
		binary.LittleEndian.PutUint64(buf, uint64(val.Int()))
		return buf, nil
	case reflect.Uint64:
		buf := make([]byte, 8)
		binary.LittleEndian.PutUint64(buf, val.Uint())
		return buf, nil
	case reflect.Float32:
		buf := make([]byte, 4)
		binary.LittleEndian.PutUint32(buf, math.Float32bits(float32(val.Float())))
		return buf, nil
	case reflect.Float64:
		buf := make([]byte, 8)
		binary.LittleEndian.PutUint64(buf, math.Float64bits(val.Float()))
		return buf, nil
	case reflect.Bool:
		if val.Bool() {
			return []byte{0x01}, nil
		}
		return []byte{0x00}, nil
	case reflect.String:
		str := val.String()
		strBytes := []byte(str)
		buf := make([]byte, 4+len(strBytes))
		binary.LittleEndian.PutUint32(buf[0:4], uint32(len(strBytes)))
		copy(buf[4:], strBytes)
		return buf, nil
	case reflect.Slice:
		if expectedType.Elem().Kind() == reflect.Uint8 {
			// []byte type
			bytes := val.Bytes()
			buf := make([]byte, 4+len(bytes))
			binary.LittleEndian.PutUint32(buf[0:4], uint32(len(bytes)))
			copy(buf[4:], bytes)
			return buf, nil
		} else {
			// Array of other types
			return e.encodeArray(val, expectedType.Elem())
		}
	default:
		return nil, fmt.Errorf("unsupported type: %v", expectedType)
	}
}

// encodeArray encodes an array/slice of values
func (e *Encoder) encodeArray(val reflect.Value, elemType reflect.Type) ([]byte, error) {
	count := val.Len()

	// Start with element count
	buf := make([]byte, 4)
	binary.LittleEndian.PutUint32(buf, uint32(count))

	// Encode each element
	for i := 0; i < count; i++ {
		elemVal := val.Index(i)
		elemData, err := e.encodeFieldValue(elemVal.Interface(), elemType)
		if err != nil {
			return nil, fmt.Errorf("failed to encode array element %d: %v", i, err)
		}
		buf = append(buf, elemData...)
	}

	return buf, nil
}

// isZeroValue checks if a reflect.Value is the zero value for its type
func isZeroValue(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0.0
	case reflect.String:
		return v.String() == ""
	case reflect.Slice, reflect.Map, reflect.Array:
		return v.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return v.IsNil()
	case reflect.Struct:
		// For structs, check if all fields are zero
		for i := 0; i < v.NumField(); i++ {
			if !isZeroValue(v.Field(i)) {
				return false
			}
		}
		return true
	default:
		// Use reflect.DeepEqual with zero value
		zero := reflect.Zero(v.Type())
		return reflect.DeepEqual(v.Interface(), zero.Interface())
	}
}

// EncodeToWriter encodes a value and writes it to a writer
func (e *Encoder) EncodeToWriter(v interface{}, writer func([]byte) error) error {
	data, err := e.Encode(v)
	if err != nil {
		return err
	}
	return writer(data)
}

// EstimateSize estimates the encoded size of a value (useful for buffer pre-allocation)
func (e *Encoder) EstimateSize(v interface{}) int {
	// Very rough estimate - in practice this could be more sophisticated
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	size := HeaderSize + len(e.schema.Fields)*OffsetSize

	for _, field := range e.schema.Fields {
		size += e.estimateFieldSize(field.Type)
	}

	return size
}

// estimateFieldSize provides a rough estimate of encoded field size
func (e *Encoder) estimateFieldSize(t reflect.Type) int {
	switch t.Kind() {
	case reflect.Int8, reflect.Uint8, reflect.Bool:
		return 1
	case reflect.Int16, reflect.Uint16:
		return 2
	case reflect.Int32, reflect.Uint32, reflect.Float32:
		return 4
	case reflect.Int64, reflect.Uint64, reflect.Float64:
		return 8
	case reflect.String:
		return 4 + 20 // Length prefix + estimated 20 chars
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Uint8 {
			return 4 + 100 // Length prefix + estimated 100 bytes
		}
		return 4 + 10*e.estimateFieldSize(t.Elem()) // Count + estimated 10 elements
	default:
		return 32 // Default estimate
	}
}

// Reset resets the encoder state for reuse
func (e *Encoder) Reset() {
	e.buf = e.buf[:0]
	e.pos = 0
}

// SetSchema updates the encoder schema
func (e *Encoder) SetSchema(schema *Schema) {
	e.schema = schema
}
