package cibp

import (
	"encoding/binary"
	"fmt"
	"math"
	"reflect"
	"unsafe"
)

// Decoder handles decoding of CIBP wire format to Go values
type Decoder struct {
	schema    *Schema
	data      []byte
	header    *Header
	offsets   []uint32
	dataStart int
}

// NewDecoder creates a new decoder with the given schema
func NewDecoder(schema *Schema) *Decoder {
	return &Decoder{
		schema: schema,
	}
}

// Decode decodes CIBP wire format data into a Go value
func (d *Decoder) Decode(data []byte, v interface{}) error {
	if d.schema == nil {
		return ErrSchemaRequired
	}

	// Parse message structure
	if err := d.parseMessage(data); err != nil {
		return fmt.Errorf("failed to parse message: %v", err)
	}

	// Decode into target value
	return d.decodeInto(v)
}

// parseMessage parses the CIBP message structure
func (d *Decoder) parseMessage(data []byte) error {
	d.data = data

	// Decode header
	header, err := DecodeHeader(data)
	if err != nil {
		return err
	}
	d.header = header

	// Verify schema compatibility
	if d.schema.ID != 0 && header.SchemaID != d.schema.ID {
		return fmt.Errorf("schema ID mismatch: expected %d, got %d",
			d.schema.ID, header.SchemaID)
	}

	// Parse offset table
	offsetTableStart := HeaderSize
	offsetTableSize := int(header.FieldCount) * OffsetSize

	if len(data) < offsetTableStart+offsetTableSize {
		return fmt.Errorf("insufficient data for offset table")
	}

	d.offsets = make([]uint32, header.FieldCount)
	for i := 0; i < int(header.FieldCount); i++ {
		offset := binary.LittleEndian.Uint32(data[offsetTableStart+i*OffsetSize:])
		d.offsets[i] = offset
	}

	// Calculate data section start
	d.dataStart = offsetTableStart + offsetTableSize

	// Validate data section size
	if len(data) < d.dataStart+int(header.DataLength) {
		return fmt.Errorf("insufficient data for data section")
	}

	return nil
}

// decodeInto decodes the parsed message into the target value
func (d *Decoder) decodeInto(v interface{}) error {
	val := reflect.ValueOf(v)
	if val.Kind() != reflect.Ptr {
		return fmt.Errorf("decode target must be a pointer, got %v", val.Kind())
	}

	if val.IsNil() {
		return fmt.Errorf("decode target cannot be nil pointer")
	}

	elem := val.Elem()
	if elem.Kind() != reflect.Struct {
		return fmt.Errorf("can only decode into struct types, got %v", elem.Kind())
	}

	structType := elem.Type()

	// Decode each struct field
	for i := 0; i < elem.NumField(); i++ {
		field := structType.Field(i)
		fieldVal := elem.Field(i)

		if !fieldVal.CanSet() {
			continue // Skip unexported fields
		}

		// Parse CIBP field tag
		tag := field.Tag.Get("cibp")
		if tag == "" {
			continue // Skip fields without CIBP tags
		}

		var fieldNum uint16
		if _, err := fmt.Sscanf(tag, "%d", &fieldNum); err != nil {
			return fmt.Errorf("invalid field tag %s: %v", tag, err)
		}

		// Get schema field info
		schemaField, exists := d.schema.GetField(fieldNum)
		if !exists {
			continue // Skip fields not in schema (forward compatibility)
		}

		// Find field index in offset table
		fieldIndex := -1
		for idx, sf := range d.schema.Fields {
			if sf.Number == fieldNum {
				fieldIndex = idx
				break
			}
		}

		if fieldIndex == -1 {
			continue
		}

		if fieldIndex >= len(d.offsets) {
			if schemaField.Required {
				return fmt.Errorf("required field %d (%s) is missing",
					fieldNum, schemaField.Name)
			}
			continue
		}

		offset := d.offsets[fieldIndex]

		// Check if field is present
		if offset == MissingFieldOffset {
			if schemaField.Required {
				return fmt.Errorf("required field %d (%s) is missing",
					fieldNum, schemaField.Name)
			}
			// Set default value for optional field
			if schemaField.Default != nil {
				defaultVal := reflect.ValueOf(schemaField.Default)
				if defaultVal.Type().AssignableTo(fieldVal.Type()) {
					fieldVal.Set(defaultVal)
				}
			}
			continue
		}

		// Decode field value
		if err := d.decodeFieldAt(int(offset), fieldVal, schemaField.Type); err != nil {
			return fmt.Errorf("failed to decode field %d (%s): %v",
				fieldNum, schemaField.Name, err)
		}
	}

	return nil
}

// decodeFieldAt decodes a field value at the specified offset
func (d *Decoder) decodeFieldAt(offset int, target reflect.Value, expectedType reflect.Type) error {
	dataPos := d.dataStart + offset

	if dataPos >= len(d.data) {
		return ErrInvalidOffset
	}

	switch expectedType.Kind() {
	case reflect.Int8:
		if dataPos+1 > len(d.data) {
			return ErrInvalidOffset
		}
		target.SetInt(int64(int8(d.data[dataPos])))

	case reflect.Uint8:
		if dataPos+1 > len(d.data) {
			return ErrInvalidOffset
		}
		target.SetUint(uint64(d.data[dataPos]))

	case reflect.Int16:
		if dataPos+2 > len(d.data) {
			return ErrInvalidOffset
		}
		val := binary.LittleEndian.Uint16(d.data[dataPos:])
		target.SetInt(int64(int16(val)))

	case reflect.Uint16:
		if dataPos+2 > len(d.data) {
			return ErrInvalidOffset
		}
		val := binary.LittleEndian.Uint16(d.data[dataPos:])
		target.SetUint(uint64(val))

	case reflect.Int32:
		if dataPos+4 > len(d.data) {
			return ErrInvalidOffset
		}
		val := binary.LittleEndian.Uint32(d.data[dataPos:])
		target.SetInt(int64(int32(val)))

	case reflect.Uint32:
		if dataPos+4 > len(d.data) {
			return ErrInvalidOffset
		}
		val := binary.LittleEndian.Uint32(d.data[dataPos:])
		target.SetUint(uint64(val))

	case reflect.Int64:
		if dataPos+8 > len(d.data) {
			return ErrInvalidOffset
		}
		val := binary.LittleEndian.Uint64(d.data[dataPos:])
		target.SetInt(int64(val))

	case reflect.Uint64:
		if dataPos+8 > len(d.data) {
			return ErrInvalidOffset
		}
		val := binary.LittleEndian.Uint64(d.data[dataPos:])
		target.SetUint(val)

	case reflect.Float32:
		if dataPos+4 > len(d.data) {
			return ErrInvalidOffset
		}
		bits := binary.LittleEndian.Uint32(d.data[dataPos:])
		val := math.Float32frombits(bits)
		target.SetFloat(float64(val))

	case reflect.Float64:
		if dataPos+8 > len(d.data) {
			return ErrInvalidOffset
		}
		bits := binary.LittleEndian.Uint64(d.data[dataPos:])
		val := math.Float64frombits(bits)
		target.SetFloat(val)

	case reflect.Bool:
		if dataPos+1 > len(d.data) {
			return ErrInvalidOffset
		}
		b := d.data[dataPos]
		if b != 0x00 && b != 0x01 {
			return fmt.Errorf("invalid bool value: 0x%02x", b)
		}
		target.SetBool(b == 0x01)

	case reflect.String:
		str, err := d.decodeString(dataPos)
		if err != nil {
			return err
		}
		target.SetString(str)

	case reflect.Slice:
		if expectedType.Elem().Kind() == reflect.Uint8 {
			// []byte type
			bytes, err := d.decodeBytes(dataPos)
			if err != nil {
				return err
			}
			target.SetBytes(bytes)
		} else {
			// Array of other types
			slice, err := d.decodeArray(dataPos, expectedType.Elem())
			if err != nil {
				return err
			}
			target.Set(slice)
		}

	default:
		return fmt.Errorf("unsupported type: %v", expectedType)
	}

	return nil
}

// decodeString decodes a string at the specified position
func (d *Decoder) decodeString(pos int) (string, error) {
	if pos+4 > len(d.data) {
		return "", ErrInvalidOffset
	}

	length := binary.LittleEndian.Uint32(d.data[pos:])
	if pos+4+int(length) > len(d.data) {
		return "", ErrInvalidOffset
	}

	// Zero-copy string creation (unsafe but efficient)
	strBytes := d.data[pos+4 : pos+4+int(length)]
	return *(*string)(unsafe.Pointer(&strBytes)), nil
}

// decodeBytes decodes a byte array at the specified position
func (d *Decoder) decodeBytes(pos int) ([]byte, error) {
	if pos+4 > len(d.data) {
		return nil, ErrInvalidOffset
	}

	length := binary.LittleEndian.Uint32(d.data[pos:])
	if pos+4+int(length) > len(d.data) {
		return nil, ErrInvalidOffset
	}

	// Return slice of existing data (zero-copy)
	return d.data[pos+4 : pos+4+int(length)], nil
}

// decodeArray decodes an array at the specified position
func (d *Decoder) decodeArray(pos int, elemType reflect.Type) (reflect.Value, error) {
	if pos+4 > len(d.data) {
		return reflect.Value{}, ErrInvalidOffset
	}

	count := binary.LittleEndian.Uint32(d.data[pos:])

	// Create slice to hold elements
	sliceType := reflect.SliceOf(elemType)
	slice := reflect.MakeSlice(sliceType, int(count), int(count))

	// Decode each element
	elemPos := pos + 4
	for i := 0; i < int(count); i++ {
		elem := slice.Index(i)

		if err := d.decodeFieldAt(elemPos-d.dataStart, elem, elemType); err != nil {
			return reflect.Value{}, fmt.Errorf("failed to decode array element %d: %v", i, err)
		}

		// Advance position by element size
		elemSize, err := d.getEncodedSize(elemPos-d.dataStart, elemType)
		if err != nil {
			return reflect.Value{}, fmt.Errorf("failed to calculate element size: %v", err)
		}
		elemPos += elemSize
	}

	return slice, nil
}

// getEncodedSize calculates the encoded size of a value at the given position
func (d *Decoder) getEncodedSize(offset int, fieldType reflect.Type) (int, error) {
	switch fieldType.Kind() {
	case reflect.Int8, reflect.Uint8, reflect.Bool:
		return 1, nil
	case reflect.Int16, reflect.Uint16:
		return 2, nil
	case reflect.Int32, reflect.Uint32, reflect.Float32:
		return 4, nil
	case reflect.Int64, reflect.Uint64, reflect.Float64:
		return 8, nil
	case reflect.String, reflect.Slice:
		// Variable length - need to read length prefix
		pos := d.dataStart + offset
		if pos+4 > len(d.data) {
			return 0, ErrInvalidOffset
		}
		length := binary.LittleEndian.Uint32(d.data[pos:])
		return 4 + int(length), nil
	default:
		return 0, fmt.Errorf("cannot calculate size for type %v", fieldType)
	}
}

// GetField provides zero-copy access to a field by number
func (d *Decoder) GetField(fieldNum uint16) (interface{}, error) {
	if d.header == nil {
		return nil, fmt.Errorf("no message loaded")
	}

	schemaField, exists := d.schema.GetField(fieldNum)
	if !exists {
		return nil, ErrFieldNotFound
	}

	// Find field index
	fieldIndex := -1
	for idx, sf := range d.schema.Fields {
		if sf.Number == fieldNum {
			fieldIndex = idx
			break
		}
	}

	if fieldIndex == -1 || fieldIndex >= len(d.offsets) {
		if schemaField.Required {
			return nil, fmt.Errorf("required field %d is missing", fieldNum)
		}
		return schemaField.Default, nil
	}

	offset := d.offsets[fieldIndex]
	if offset == MissingFieldOffset {
		return schemaField.Default, nil
	}

	return d.getFieldValue(int(offset), schemaField.Type)
}

// getFieldValue gets a field value without copying (zero-copy)
func (d *Decoder) getFieldValue(offset int, fieldType reflect.Type) (interface{}, error) {
	dataPos := d.dataStart + offset

	switch fieldType.Kind() {
	case reflect.String:
		return d.decodeString(dataPos)
	case reflect.Slice:
		if fieldType.Elem().Kind() == reflect.Uint8 {
			return d.decodeBytes(dataPos)
		}
		// For other slice types, we need to decode into a proper slice
		slice, err := d.decodeArray(dataPos, fieldType.Elem())
		if err != nil {
			return nil, err
		}
		return slice.Interface(), nil
	default:
		// For primitive types, create a temporary value and decode into it
		temp := reflect.New(fieldType).Elem()
		if err := d.decodeFieldAt(offset, temp, fieldType); err != nil {
			return nil, err
		}
		return temp.Interface(), nil
	}
}

// GetHeader returns the decoded message header
func (d *Decoder) GetHeader() *Header {
	return d.header
}

// GetSchema returns the decoder schema
func (d *Decoder) GetSchema() *Schema {
	return d.schema
}

// Reset resets the decoder state for reuse
func (d *Decoder) Reset() {
	d.data = nil
	d.header = nil
	d.offsets = nil
	d.dataStart = 0
}

// SetSchema updates the decoder schema
func (d *Decoder) SetSchema(schema *Schema) {
	d.schema = schema
}

// Validate performs deep validation of the decoded message
func (d *Decoder) Validate() error {
	if d.header == nil {
		return fmt.Errorf("no message loaded")
	}

	// Validate header
	if err := d.header.Validate(); err != nil {
		return fmt.Errorf("invalid header: %v", err)
	}

	// Validate all field offsets are within bounds
	for i, offset := range d.offsets {
		if offset != MissingFieldOffset {
			if int(offset) >= int(d.header.DataLength) {
				return fmt.Errorf("field %d offset %d exceeds data length %d",
					i, offset, d.header.DataLength)
			}
		}
	}

	// Validate all required fields are present
	for _, field := range d.schema.Fields {
		if field.Required {
			fieldIndex := -1
			for idx, sf := range d.schema.Fields {
				if sf.Number == field.Number {
					fieldIndex = idx
					break
				}
			}

			if fieldIndex == -1 || fieldIndex >= len(d.offsets) ||
				d.offsets[fieldIndex] == MissingFieldOffset {
				return fmt.Errorf("required field %d (%s) is missing",
					field.Number, field.Name)
			}
		}
	}

	return nil
}
