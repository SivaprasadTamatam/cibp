# CIBP Architecture Guide

## Overview

CIBP (Compact Interoperable Binary Protocol) is designed with a multi-layered architecture that prioritizes performance, extensibility, and maintainability.

## Core Design Principles

### 1. Zero-Copy Philosophy
- Data should be accessible directly from the wire format without copying
- Field access must be O(1) complexity using offset tables
- String and binary data should return pointers to existing buffers

### 2. Schema-First Design
- All messages require schema definitions for type safety
- Schema evolution must be supported with forward/backward compatibility
- Code generation enables compile-time validation

### 3. Cross-Language Consistency
- Wire format is platform-independent (little-endian)
- Behavior must be identical across all language implementations
- Error handling should be consistent

### 4. Performance Optimization
- Fixed-width layout for cache-friendly access patterns
- Minimal allocations during encoding/decoding
- Vectorized operations where possible

## Architecture Layers

```
┌─────────────────────────────────────────────────────────┐
│                 Application Layer                        │
│  (User Code, Generated Structs, Business Logic)        │
└─────────────────────────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────┐
│                   API Layer                             │
│  (Convenience Functions, Schema Registry, Validation)   │
└─────────────────────────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────┐
│                 Core Engine                             │
│  (Encoder, Decoder, Schema Management)                 │
└─────────────────────────────────────────────────────────┘
                            │
┌─────────────────────────────────────────────────────────┐
│                Wire Format                              │
│  (Binary Layout, Header, Offset Table, Data)           │
└─────────────────────────────────────────────────────────┘
```

## Component Architecture

### Core Engine (`pkg/cibp/`)
- **cibp.go**: Core types, constants, and schema management
- **encoder.go**: High-performance message encoding
- **decoder.go**: Zero-copy message decoding  
- **api.go**: Convenience functions and utilities

### Schema Tools (`internal/`)
- **parser/**: CIBP-IDL schema file parsing
- **codegen/**: Multi-language code generation
- **utils/**: Shared utilities and helpers

### CLI Tools (`cmd/`)
- **cibpctl/**: Message inspection and validation
- **cibp-gen/**: Code generator from schema files

### Language Implementations (`implementations/`)
- **go/**: Reference Go implementation
- **c/**: High-performance C implementation (planned)
- **python/**: Python bindings (planned)
- **rust/**: Rust implementation (planned)

## Wire Format Architecture

### Header (16 bytes)
```
Offset | Size | Field       | Description
-------|------|-------------|------------------
0-3    | 4B   | Magic       | "CIBP" identifier
4      | 1B   | Version     | Protocol version
5      | 1B   | Flags       | Feature flags
6-7    | 2B   | Schema ID   | Message type
8-9    | 2B   | Field Count | Number of fields
10-13  | 4B   | Data Length | Payload size
14-15  | 2B   | Reserved    | Must be zero
```

### Offset Table
- One 32-bit little-endian offset per field
- Enables O(1) random field access
- 0xFFFFFFFF marks missing optional fields
- Sorted by field number for consistency

### Data Section
- Fixed-width primitives stored directly
- Variable-length data with length prefixes
- Arrays with element count + packed data
- Nested structures with their own offset tables

## Memory Layout Strategy

### Cache Optimization
- Fields stored in schema order for predictable access
- Fixed-width types naturally aligned
- Hot fields placed first when possible

### Allocation Strategy
- Encoding: Single buffer allocation with size estimation
- Decoding: Zero allocations for field access
- Strings/arrays: Return slices of original buffer

## Schema Evolution Model

### Compatible Changes
- Adding optional fields (any field number)
- Adding enum values (non-zero)
- Relaxing field requirements (required → optional)

### Breaking Changes  
- Removing fields
- Changing field types
- Changing field numbers
- Making optional fields required

### Versioning Strategy
- Semantic versioning for schemas
- Schema ID for runtime identification
- Version negotiation in applications

## Error Handling Strategy

### Fail-Fast Philosophy
- Invalid wire format detected immediately
- Schema mismatches caught at decode time
- Bounds checking on all operations

### Error Categories
- **Wire Format Errors**: Invalid headers, truncated data
- **Schema Errors**: Missing fields, type mismatches
- **Application Errors**: Business logic validation

## Performance Characteristics

### Encoding Performance
- Target: >500K messages/second
- Memory: <20 allocations per message
- Complexity: O(n) where n = field count

### Decoding Performance  
- Target: >750K messages/second
- Memory: 0 allocations for field access
- Complexity: O(1) for field access

### Memory Efficiency
- Wire format: 70-90% size of Protocol Buffers
- Runtime overhead: <100 bytes per decoder
- Cache efficiency: 95%+ hit rate for sequential access

## Extension Points

### Optional Features
- **Compression**: LZ4, RLE algorithms
- **Encryption**: AES-GCM with authentication
- **Checksums**: CRC32, XXH64 for integrity

### Custom Types
- User-defined structs and enums
- Embedded binary formats
- External schema references

## Implementation Guidelines

### Language Implementations
1. Start with core wire format parsing
2. Implement zero-copy field access
3. Add schema validation
4. Optimize for target language idioms

### Code Generation
1. Parse schema definitions
2. Generate language-specific types
3. Create encoder/decoder stubs
4. Add validation and tests

This architecture ensures CIBP remains performant, maintainable, and extensible across multiple programming languages and use cases.