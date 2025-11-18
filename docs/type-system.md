# CIBP Field Type System v1.0

## Overview

CIBP supports a rich set of primitive and complex types optimized for zero-copy access and cross-language interoperability. All types have well-defined wire representations and memory layouts.

## Primitive Types

### Integer Types

| Type | Size | Range | Wire Format |
|------|------|-------|-------------|
| `int8` | 1 byte | -128 to 127 | Two's complement |
| `uint8` | 1 byte | 0 to 255 | Unsigned |
| `int16` | 2 bytes | -32,768 to 32,767 | Little-endian two's complement |
| `uint16` | 2 bytes | 0 to 65,535 | Little-endian unsigned |
| `int32` | 4 bytes | -2^31 to 2^31-1 | Little-endian two's complement |
| `uint32` | 4 bytes | 0 to 2^32-1 | Little-endian unsigned |
| `int64` | 8 bytes | -2^63 to 2^63-1 | Little-endian two's complement |
| `uint64` | 8 bytes | 0 to 2^64-1 | Little-endian unsigned |

**Notes:**
- All integer types use standard bit widths for cross-platform compatibility
- Signed integers use two's complement representation
- Little-endian byte order is used consistently

### Floating Point Types

| Type | Size | Format | Range |
|------|------|--------|-------|
| `float32` | 4 bytes | IEEE 754 single precision | ±1.18e-38 to ±3.40e+38 |
| `float64` | 8 bytes | IEEE 754 double precision | ±2.23e-308 to ±1.80e+308 |

**Notes:**
- Full IEEE 754 compliance including NaN and infinity handling
- Little-endian byte order for consistency

### Boolean Type

| Type | Size | Values | Wire Format |
|------|------|--------|-------------|
| `bool` | 1 byte | true/false | 0x01 = true, 0x00 = false |

**Notes:**
- Only 0x00 and 0x01 are valid values
- Decoders should reject other byte values

## String and Binary Types

### String Type

| Component | Size | Description |
|-----------|------|-------------|
| Length | 4 bytes | UTF-8 byte length (uint32, little-endian) |
| Data | N bytes | UTF-8 encoded string data |

**Validation Rules:**
- Length must not exceed remaining data section size
- Data must be valid UTF-8 encoding
- Maximum string length: 2^32-1 bytes
- Empty strings have length 0 with no data bytes

**Zero-Copy Access:**
- Decoder returns pointer to UTF-8 data and length
- No memory allocation or copying required

### Bytes Type

| Component | Size | Description |
|-----------|------|-------------|
| Length | 4 bytes | Binary data length (uint32, little-endian) |
| Data | N bytes | Raw binary data |

**Notes:**
- No validation of data contents
- Maximum length: 2^32-1 bytes
- Zero-copy access like strings

## Array Types

Arrays store homogeneous collections of any CIBP type.

### Array Wire Format

| Component | Size | Description |
|-----------|------|-------------|
| Element Count | 4 bytes | Number of elements (uint32, little-endian) |
| Element 0 | Variable | First element data |
| Element 1 | Variable | Second element data |
| ... | ... | ... |
| Element N-1 | Variable | Last element data |

### Fixed-Size Arrays

For primitive types, elements are stored sequentially:

```
Array<int32> with [10, 20, 30]:
  0x03 0x00 0x00 0x00  # Count: 3
  0x0A 0x00 0x00 0x00  # Element 0: 10
  0x14 0x00 0x00 0x00  # Element 1: 20
  0x1E 0x00 0x00 0x00  # Element 2: 30
```

### Variable-Size Arrays

For strings, bytes, and nested types, elements are stored with their own headers:

```
Array<string> with ["hi", "bye"]:
  0x02 0x00 0x00 0x00  # Count: 2
  0x02 0x00 0x00 0x00  # Element 0 length: 2
  0x68 0x69            # Element 0 data: "hi"
  0x03 0x00 0x00 0x00  # Element 1 length: 3
  0x62 0x79 0x65       # Element 1 data: "bye"
```

## Struct Types

Structs represent nested objects with named fields.

### Struct Wire Format

| Component | Size | Description |
|-----------|------|-------------|
| Field Count | 2 bytes | Number of fields (uint16, little-endian) |
| Offset Table | Field Count * 4 bytes | Field offsets (relative to struct data start) |
| Field Data | Variable | Packed field data |

### Example Struct

```go
type Person struct {
    Name string  // Field 0
    Age  uint32  // Field 1
}
```

Wire format for `{Name: "Bob", Age: 25}`:

```
0x02 0x00              # Field count: 2
0x00 0x00 0x00 0x00    # Field 0 offset: 0
0x07 0x00 0x00 0x00    # Field 1 offset: 7

# Field 0 (string "Bob"):
0x03 0x00 0x00 0x00    # Length: 3
0x42 0x6F 0x62         # Data: "Bob"

# Field 1 (uint32 25):
0x19 0x00 0x00 0x00    # Value: 25
```

## Optional Fields

Fields can be marked as optional in the schema. Optional fields use special handling:

### Present Optional Field
- Normal offset in offset table
- Data stored as usual

### Missing Optional Field
- Offset value: 0xFFFFFFFF
- No data stored in data section
- Decoder returns default value or null

## Type Mapping Guidelines

### Go Language Mapping

| CIBP Type | Go Type |
|-----------|---------|
| `int8` | `int8` |
| `uint8` | `uint8` |
| `int16` | `int16` |
| `uint16` | `uint16` |
| `int32` | `int32` |
| `uint32` | `uint32` |
| `int64` | `int64` |
| `uint64` | `uint64` |
| `float32` | `float32` |
| `float64` | `float64` |
| `bool` | `bool` |
| `string` | `string` |
| `bytes` | `[]byte` |
| `Array<T>` | `[]T` |
| Struct | `struct` |

### C Language Mapping

| CIBP Type | C Type |
|-----------|--------|
| `int8` | `int8_t` |
| `uint8` | `uint8_t` |
| `int16` | `int16_t` |
| `uint16` | `uint16_t` |
| `int32` | `int32_t` |
| `uint32` | `uint32_t` |
| `int64` | `int64_t` |
| `uint64` | `uint64_t` |
| `float32` | `float` |
| `float64` | `double` |
| `bool` | `bool` (C99) |
| `string` | `cibp_string_t` (pointer + length) |
| `bytes` | `cibp_bytes_t` (pointer + length) |

## Type Safety

### Validation Requirements

1. **Bounds Checking**: All array/string lengths must be validated
2. **Type Alignment**: Multi-byte types must be properly aligned
3. **UTF-8 Validation**: String data must be valid UTF-8
4. **Float Validation**: Handle NaN and infinity values consistently
5. **Enum Validation**: Check enum values against schema definitions

### Error Handling

Decoders must fail on:
- Invalid array/string lengths
- Malformed UTF-8 in strings
- Out-of-range enum values
- Type mismatches during access

This type system ensures predictable, efficient, and safe data access across all CIBP implementations.