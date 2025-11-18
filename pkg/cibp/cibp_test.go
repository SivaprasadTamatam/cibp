package cibp

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test message types
type Person struct {
	Name   string `cibp:"1"`
	Age    uint32 `cibp:"2"`
	Active bool   `cibp:"3"`
}

type Employee struct {
	ID       uint64   `cibp:"1"`
	Name     string   `cibp:"2"`
	Salary   float64  `cibp:"3"`
	Benefits []string `cibp:"4"`
	Manager  *Person  `cibp:"5" cibp_optional:"true"`
}

type Config struct {
	Timeout uint32 `cibp:"1" cibp_default:"30"`
	Debug   bool   `cibp:"2" cibp_default:"false"`
	Host    string `cibp:"3" cibp_default:"localhost"`
}

func TestHeader(t *testing.T) {
	t.Run("Encode and Decode", func(t *testing.T) {
		header := Header{
			Magic:      [4]byte{'C', 'I', 'B', 'P'},
			Version:    ProtocolVersion,
			Flags:      0x05, // Some test flags
			SchemaID:   1234,
			FieldCount: 5,
			DataLength: 1024,
			Reserved:   0,
		}

		// Encode
		data := header.Encode()
		assert.Len(t, data, HeaderSize)

		// Decode
		decoded, err := DecodeHeader(data)
		require.NoError(t, err)

		assert.Equal(t, header.Magic, decoded.Magic)
		assert.Equal(t, header.Version, decoded.Version)
		assert.Equal(t, header.Flags, decoded.Flags)
		assert.Equal(t, header.SchemaID, decoded.SchemaID)
		assert.Equal(t, header.FieldCount, decoded.FieldCount)
		assert.Equal(t, header.DataLength, decoded.DataLength)
		assert.Equal(t, header.Reserved, decoded.Reserved)
	})

	t.Run("Invalid Magic", func(t *testing.T) {
		header := Header{Magic: [4]byte{'X', 'Y', 'Z', 'W'}}
		data := header.Encode()

		_, err := DecodeHeader(data)
		assert.ErrorIs(t, err, ErrInvalidMagic)
	})

	t.Run("Unsupported Version", func(t *testing.T) {
		header := Header{
			Magic:   [4]byte{'C', 'I', 'B', 'P'},
			Version: 0xFF, // Unsupported version
		}
		data := header.Encode()

		_, err := DecodeHeader(data)
		assert.ErrorIs(t, err, ErrUnsupportedVersion)
	})

	t.Run("Truncated Data", func(t *testing.T) {
		data := []byte{0x43, 0x49, 0x42} // Incomplete header

		_, err := DecodeHeader(data)
		assert.ErrorIs(t, err, ErrInvalidHeader)
	})
}

func TestSchema(t *testing.T) {
	t.Run("Create and Validate", func(t *testing.T) {
		schema := NewSchema(1, "1.0.0", "test.example")

		err := schema.AddField(1, "name", reflect.TypeOf(""), true, nil)
		require.NoError(t, err)

		err = schema.AddField(2, "age", reflect.TypeOf(uint32(0)), true, nil)
		require.NoError(t, err)

		err = schema.AddField(3, "active", reflect.TypeOf(true), false, false)
		require.NoError(t, err)

		assert.NoError(t, schema.Validate())
		assert.Len(t, schema.Fields, 3)

		// Test field lookup
		field, exists := schema.GetField(1)
		assert.True(t, exists)
		assert.Equal(t, "name", field.Name)

		field, exists = schema.GetFieldByName("age")
		assert.True(t, exists)
		assert.Equal(t, uint16(2), field.Number)
	})

	t.Run("Duplicate Field Number", func(t *testing.T) {
		schema := NewSchema(1, "1.0.0", "test.example")

		err := schema.AddField(1, "name", reflect.TypeOf(""), true, nil)
		require.NoError(t, err)

		err = schema.AddField(1, "age", reflect.TypeOf(uint32(0)), true, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
	})

	t.Run("Duplicate Field Name", func(t *testing.T) {
		schema := NewSchema(1, "1.0.0", "test.example")

		err := schema.AddField(1, "name", reflect.TypeOf(""), true, nil)
		require.NoError(t, err)

		err = schema.AddField(2, "name", reflect.TypeOf(uint32(0)), true, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
	})
}

func TestEncodeDecodeBasic(t *testing.T) {
	// Create schema
	schema := NewSchema(1, "1.0.0", "test.Person")
	schema.AddField(1, "Name", reflect.TypeOf(""), true, nil)
	schema.AddField(2, "Age", reflect.TypeOf(uint32(0)), true, nil)
	schema.AddField(3, "Active", reflect.TypeOf(true), false, false)

	person := Person{
		Name:   "Alice",
		Age:    30,
		Active: true,
	}

	t.Run("Basic Encode/Decode", func(t *testing.T) {
		// Encode
		encoder := NewEncoder(schema)
		data, err := encoder.Encode(person)
		require.NoError(t, err)
		assert.Greater(t, len(data), HeaderSize)

		// Verify header
		header, err := DecodeHeader(data)
		require.NoError(t, err)
		assert.Equal(t, schema.ID, header.SchemaID)
		assert.Equal(t, uint16(3), header.FieldCount)

		// Decode
		decoder := NewDecoder(schema)
		var decoded Person
		err = decoder.Decode(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, person.Name, decoded.Name)
		assert.Equal(t, person.Age, decoded.Age)
		assert.Equal(t, person.Active, decoded.Active)
	})

	t.Run("Zero Copy Field Access", func(t *testing.T) {
		encoder := NewEncoder(schema)
		data, err := encoder.Encode(person)
		require.NoError(t, err)

		decoder := NewDecoder(schema)
		err = decoder.parseMessage(data)
		require.NoError(t, err)

		// Test zero-copy field access
		name, err := decoder.GetField(1)
		require.NoError(t, err)
		assert.Equal(t, "Alice", name)

		age, err := decoder.GetField(2)
		require.NoError(t, err)
		assert.Equal(t, uint32(30), age)

		active, err := decoder.GetField(3)
		require.NoError(t, err)
		assert.Equal(t, true, active)
	})
}

func TestPrimitiveTypes(t *testing.T) {
	type AllTypes struct {
		I8  int8    `cibp:"1"`
		U8  uint8   `cibp:"2"`
		I16 int16   `cibp:"3"`
		U16 uint16  `cibp:"4"`
		I32 int32   `cibp:"5"`
		U32 uint32  `cibp:"6"`
		I64 int64   `cibp:"7"`
		U64 uint64  `cibp:"8"`
		F32 float32 `cibp:"9"`
		F64 float64 `cibp:"10"`
		B   bool    `cibp:"11"`
		S   string  `cibp:"12"`
		By  []byte  `cibp:"13"`
	}

	schema := NewSchema(2, "1.0.0", "test.AllTypes")
	schema.AddField(1, "I8", reflect.TypeOf(int8(0)), true, nil)
	schema.AddField(2, "U8", reflect.TypeOf(uint8(0)), true, nil)
	schema.AddField(3, "I16", reflect.TypeOf(int16(0)), true, nil)
	schema.AddField(4, "U16", reflect.TypeOf(uint16(0)), true, nil)
	schema.AddField(5, "I32", reflect.TypeOf(int32(0)), true, nil)
	schema.AddField(6, "U32", reflect.TypeOf(uint32(0)), true, nil)
	schema.AddField(7, "I64", reflect.TypeOf(int64(0)), true, nil)
	schema.AddField(8, "U64", reflect.TypeOf(uint64(0)), true, nil)
	schema.AddField(9, "F32", reflect.TypeOf(float32(0)), true, nil)
	schema.AddField(10, "F64", reflect.TypeOf(float64(0)), true, nil)
	schema.AddField(11, "B", reflect.TypeOf(true), true, nil)
	schema.AddField(12, "S", reflect.TypeOf(""), true, nil)
	schema.AddField(13, "By", reflect.TypeOf([]byte{}), true, nil)

	original := AllTypes{
		I8:  -123,
		U8:  200,
		I16: -30000,
		U16: 50000,
		I32: -2000000000,
		U32: 4000000000,
		I64: -9000000000000000000,
		U64: 18000000000000000000,
		F32: 3.14159,
		F64: 2.718281828,
		B:   true,
		S:   "Hello, CIBP! 🚀",
		By:  []byte{0x01, 0x02, 0x03, 0xFF, 0xFE},
	}

	encoder := NewEncoder(schema)
	data, err := encoder.Encode(original)
	require.NoError(t, err)

	decoder := NewDecoder(schema)
	var decoded AllTypes
	err = decoder.Decode(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, original.I8, decoded.I8)
	assert.Equal(t, original.U8, decoded.U8)
	assert.Equal(t, original.I16, decoded.I16)
	assert.Equal(t, original.U16, decoded.U16)
	assert.Equal(t, original.I32, decoded.I32)
	assert.Equal(t, original.U32, decoded.U32)
	assert.Equal(t, original.I64, decoded.I64)
	assert.Equal(t, original.U64, decoded.U64)
	assert.InDelta(t, original.F32, decoded.F32, 0.00001)
	assert.InDelta(t, original.F64, decoded.F64, 0.00000001)
	assert.Equal(t, original.B, decoded.B)
	assert.Equal(t, original.S, decoded.S)
	assert.Equal(t, original.By, decoded.By)
}

func TestArrays(t *testing.T) {
	type ArrayMessage struct {
		Numbers []uint32 `cibp:"1"`
		Words   []string `cibp:"2"`
		Flags   []bool   `cibp:"3"`
	}

	schema := NewSchema(3, "1.0.0", "test.ArrayMessage")
	schema.AddField(1, "Numbers", reflect.TypeOf([]uint32{}), true, nil)
	schema.AddField(2, "Words", reflect.TypeOf([]string{}), true, nil)
	schema.AddField(3, "Flags", reflect.TypeOf([]bool{}), true, nil)

	original := ArrayMessage{
		Numbers: []uint32{1, 2, 3, 4, 5},
		Words:   []string{"hello", "world", "test"},
		Flags:   []bool{true, false, true, false},
	}

	encoder := NewEncoder(schema)
	data, err := encoder.Encode(original)
	require.NoError(t, err)

	decoder := NewDecoder(schema)
	var decoded ArrayMessage
	err = decoder.Decode(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, original.Numbers, decoded.Numbers)
	assert.Equal(t, original.Words, decoded.Words)
	assert.Equal(t, original.Flags, decoded.Flags)
}

func TestOptionalFields(t *testing.T) {
	type OptionalMessage struct {
		Required string `cibp:"1"`
		Optional string `cibp:"2"`
	}

	schema := NewSchema(4, "1.0.0", "test.OptionalMessage")
	schema.AddField(1, "Required", reflect.TypeOf(""), true, nil)
	schema.AddField(2, "Optional", reflect.TypeOf(""), false, "default_value")

	t.Run("With Optional Field", func(t *testing.T) {
		original := OptionalMessage{
			Required: "required",
			Optional: "optional value",
		}

		encoder := NewEncoder(schema)
		data, err := encoder.Encode(original)
		require.NoError(t, err)

		decoder := NewDecoder(schema)
		var decoded OptionalMessage
		err = decoder.Decode(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original.Required, decoded.Required)
		assert.Equal(t, original.Optional, decoded.Optional)
	})

	t.Run("Without Optional Field", func(t *testing.T) {
		original := OptionalMessage{
			Required: "required",
			Optional: "",
		}

		encoder := NewEncoder(schema)
		data, err := encoder.Encode(original)
		require.NoError(t, err)

		decoder := NewDecoder(schema)
		var decoded OptionalMessage
		err = decoder.Decode(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original.Required, decoded.Required)
	})
}

func TestConvenienceAPI(t *testing.T) {
	// Test SchemaFromStruct
	schema, err := SchemaFromStruct(100, "1.0.0", Person{})
	require.NoError(t, err)
	assert.Equal(t, uint16(100), schema.ID)

	person := Person{Name: "Bob", Age: 25, Active: true}

	t.Run("Global Encode/Decode", func(t *testing.T) {
		// This should work now that we registered the schema
		data, err := EncodeWithSchema(schema, person)
		require.NoError(t, err)

		var decoded Person
		err = DecodeWithSchema(schema, data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, person, decoded)
	})

	t.Run("Message Info", func(t *testing.T) {
		data, err := EncodeWithSchema(schema, person)
		require.NoError(t, err)

		info, err := GetMessageInfo(data)
		require.NoError(t, err)

		assert.Equal(t, uint16(100), info.SchemaID)
		assert.Equal(t, uint8(ProtocolVersion), info.Version)
		assert.True(t, info.HasSchema)
		assert.Greater(t, info.MessageSize, 0)
	})

	t.Run("Message Validation", func(t *testing.T) {
		data, err := EncodeWithSchema(schema, person)
		require.NoError(t, err)

		// Valid message
		assert.NoError(t, ValidateMessage(data))

		// Truncated message
		assert.Error(t, ValidateMessage(data[:10]))

		// Corrupted header
		corruptData := make([]byte, len(data))
		copy(corruptData, data)
		corruptData[0] = 0xFF // Corrupt magic
		assert.Error(t, ValidateMessage(corruptData))
	})
}

func TestErrorCases(t *testing.T) {
	schema := NewSchema(5, "1.0.0", "test.ErrorCases")
	schema.AddField(1, "Name", reflect.TypeOf(""), true, nil)

	t.Run("Missing Required Field", func(t *testing.T) {
		type Incomplete struct {
			// Missing Name field
			Other string `cibp:"99"`
		}

		encoder := NewEncoder(schema)
		incomplete := Incomplete{Other: "test"}
		_, err := encoder.Encode(incomplete)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "field 99 not found in schema")
	})

	t.Run("Schema Mismatch", func(t *testing.T) {
		// Encode with one schema
		person := Person{Name: "Test", Age: 30, Active: true}
		personSchema := NewSchema(10, "1.0.0", "test.Person")
		personSchema.AddField(1, "Name", reflect.TypeOf(""), true, nil)
		personSchema.AddField(2, "Age", reflect.TypeOf(uint32(0)), true, nil)
		personSchema.AddField(3, "Active", reflect.TypeOf(true), true, nil)

		encoder := NewEncoder(personSchema)
		data, err := encoder.Encode(person)
		require.NoError(t, err)

		// Try to decode with different schema
		wrongSchema := NewSchema(999, "1.0.0", "test.Wrong")
		decoder := NewDecoder(wrongSchema)
		var result Person
		err = decoder.Decode(data, &result)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "schema ID mismatch")
	})
}

func BenchmarkEncode(b *testing.B) {
	schema := NewSchema(100, "1.0.0", "bench.Person")
	schema.AddField(1, "Name", reflect.TypeOf(""), true, nil)
	schema.AddField(2, "Age", reflect.TypeOf(uint32(0)), true, nil)
	schema.AddField(3, "Active", reflect.TypeOf(true), true, nil)

	person := Person{Name: "Benchmark User", Age: 42, Active: true}
	encoder := NewEncoder(schema)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, err := encoder.Encode(person)
		if err != nil {
			b.Fatal(err)
		}
		encoder.Reset()
	}
}

func BenchmarkDecode(b *testing.B) {
	schema := NewSchema(100, "1.0.0", "bench.Person")
	schema.AddField(1, "Name", reflect.TypeOf(""), true, nil)
	schema.AddField(2, "Age", reflect.TypeOf(uint32(0)), true, nil)
	schema.AddField(3, "Active", reflect.TypeOf(true), true, nil)

	person := Person{Name: "Benchmark User", Age: 42, Active: true}
	encoder := NewEncoder(schema)
	data, err := encoder.Encode(person)
	if err != nil {
		b.Fatal(err)
	}

	decoder := NewDecoder(schema)
	var result Person

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		err := decoder.Decode(data, &result)
		if err != nil {
			b.Fatal(err)
		}
		decoder.Reset()
	}
}
