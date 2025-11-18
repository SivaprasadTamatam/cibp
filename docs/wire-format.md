# CIBP Wire Format Specification v1.0

## Overview

The CIBP wire format is designed for zero-copy field access using a fixed-width header, offset table, and packed data section. All multi-byte values use little-endian byte order for consistency.

## Wire Format Layout

```
[Header] [Offset Table] [Data Section] [Optional Blocks]
|  16B   |   N * 4B    |    Variable   |   Variable    |
```

## Header Structure (16 bytes)

| Offset | Size | Field | Description |
|--------|------|-------|-------------|
| 0-3    | 4B   | Magic | "CIBP" (0x43494250) |
| 4      | 1B   | Version | Protocol version (0x01) |
| 5      | 1B   | Flags | Feature flags (see below) |
| 6-7    | 2B   | Schema ID | Schema identifier (0-65535) |
| 8-9    | 2B   | Field Count | Number of fields in message |
| 10-13  | 4B   | Data Length | Length of data section in bytes |
| 14-15  | 2B   | Reserved | Must be zero |

### Flags Byte (Offset 5)

```
Bit 0: Compression enabled
Bit 1: Encryption enabled  
Bit 2: Extended schema ID (32-bit)
Bit 3: Checksums enabled
Bit 4-7: Reserved (must be 0)
```

## Offset Table Structure

The offset table immediately follows the header and contains one 32-bit little-endian offset per field:

| Field Index | Offset (4 bytes) | Description |
|-------------|------------------|-------------|
| 0 | uint32 | Byte offset to field 0 data |
| 1 | uint32 | Byte offset to field 1 data |
| ... | ... | ... |
| N-1 | uint32 | Byte offset to field N-1 data |

**Notes:**
- Offsets are relative to the start of the data section
- Fields must be stored in ascending offset order
- Unused field slots have offset 0xFFFFFFFF

## Data Section Structure

The data section contains field data packed sequentially. Field layout depends on type:

### Fixed-Width Fields
Stored directly at the specified offset with standard width:
- `int8`, `uint8`: 1 byte
- `int16`, `uint16`: 2 bytes  
- `int32`, `uint32`, `float32`: 4 bytes
- `int64`, `uint64`, `float64`: 8 bytes
- `bool`: 1 byte (0x00 = false, 0x01 = true)

### Variable-Width Fields

#### Strings
```
[Length: 4 bytes] [UTF-8 Data: N bytes]
```

#### Byte Arrays
```
[Length: 4 bytes] [Raw Data: N bytes]
```

#### Arrays
```
[Element Count: 4 bytes] [Element 0] [Element 1] ... [Element N-1]
```

#### Nested Structs
```
[Field Count: 2 bytes] [Nested Offset Table] [Nested Data]
```

## Field Access Algorithm

To read field N:
1. Read offset from `offset_table[N]`
2. If offset == 0xFFFFFFFF, field is not present
3. Jump to `data_section_start + offset`
4. Read field data according to schema type

## Optional Blocks

### Compression Block (if flag bit 0 set)
```
[Compression Type: 1 byte] [Original Size: 4 bytes] [Compressed Data]
```

Supported compression:
- 0x00: None
- 0x01: LZ4
- 0x02: RLE (Run-length encoding)

### Encryption Block (if flag bit 1 set)
```
[Cipher Type: 1 byte] [IV: 16 bytes] [Auth Tag: 16 bytes] [Encrypted Data]
```

Supported ciphers:
- 0x00: None
- 0x01: AES-256-GCM

### Checksum Block (if flag bit 3 set)
```
[Checksum Type: 1 byte] [Checksum: Variable]
```

Supported checksums:
- 0x00: None
- 0x01: CRC32 (4 bytes)
- 0x02: XXH64 (8 bytes)

## Example Wire Format

Message with 3 fields: `{name: "Alice", age: 30, active: true}`

Schema: Field 0=string, Field 1=uint32, Field 2=bool

```
Header (16 bytes):
  0x43 0x49 0x42 0x50  # Magic "CIBP"
  0x01                 # Version 1
  0x00                 # No flags  
  0x01 0x00            # Schema ID 1
  0x03 0x00            # 3 fields
  0x0F 0x00 0x00 0x00  # Data length 15
  0x00 0x00            # Reserved

Offset Table (12 bytes):
  0x00 0x00 0x00 0x00  # Field 0 at offset 0
  0x09 0x00 0x00 0x00  # Field 1 at offset 9  
  0x0D 0x00 0x00 0x00  # Field 2 at offset 13

Data Section (15 bytes):
  0x05 0x00 0x00 0x00  # String length 5
  0x41 0x6C 0x69 0x63 0x65  # "Alice"
  0x1E 0x00 0x00 0x00  # uint32: 30
  0x01                 # bool: true
```

Total message size: 43 bytes

## Validation Rules

1. Magic bytes must be exactly "CIBP"
2. Version must be supported by decoder
3. Field count must match offset table entries
4. Data length must match actual data section size
5. All offsets must be within data section bounds
6. Offsets must be in ascending order
7. Variable-length field lengths must not exceed remaining data

## Error Handling

Decoders should fail fast on:
- Invalid magic bytes
- Unsupported version
- Malformed headers
- Out-of-bounds offsets
- Invalid field lengths

This specification ensures consistent implementation across all CIBP decoders and enables reliable zero-copy field access.