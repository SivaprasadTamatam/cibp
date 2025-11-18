# CIBP Core Specification v1.0

## Purpose Statement

**CIBP (Compact Interoperable Binary Protocol) is a zero-copy, fixed-width binary serialization format designed for high-performance systems requiring minimal memory allocation, predictable access patterns, and cross-language interoperability.**

## Problem Statement

Existing serialization formats have critical limitations:

### JSON
- **Text-based overhead**: 2-10x larger than binary
- **Parse cost**: Requires full deserialization
- **Type ambiguity**: Numbers, strings, objects lack precision
- **Memory allocation**: Creates intermediate objects

### Protocol Buffers
- **Variable-length encoding**: Unpredictable access patterns
- **Parse overhead**: Requires deserialization for field access
- **Complex schema evolution**: Breaking changes common
- **Memory fragmentation**: Multiple allocations per message

### MessagePack
- **Variable-length fields**: No zero-copy access
- **Limited schema support**: No formal evolution strategy
- **Parse dependency**: Must decode to access fields

## CIBP Solution

### Core Principles

1. **Zero-Copy Access**: Read fields directly from wire format without deserialization
2. **Fixed-Width Layout**: Predictable memory access patterns for CPU cache efficiency
3. **Offset Tables**: Fast field lookups using pre-calculated positions
4. **Schema Evolution**: Built-in versioning and compatibility rules
5. **Cross-Language Consistency**: Identical behavior across all implementations

### Key Innovations

#### 1. Offset Table Architecture
- Pre-computed field positions enable O(1) field access
- No sequential parsing required
- Cache-friendly memory access patterns

#### 2. Fixed-Width Field Encoding
- All primitive types use standard widths (8, 16, 32, 64 bits)
- Variable-length data (strings, arrays) stored with length prefixes
- Predictable memory layout for vectorized operations

#### 3. Schema-First Design
- All messages require schema definition
- Schema ID embedded in wire format
- Forward/backward compatibility rules built-in

#### 4. Layered Security & Compression
- Optional compression layer (LZ4, RLE)
- Optional encryption layer (AES-GCM)
- Wire format remains parseable regardless of layers

## Performance Targets

| Metric | Target | Rationale |
|--------|--------|-----------|
| Encoding Speed | >1M msgs/sec | Real-time systems |
| Decoding Speed | >5M msgs/sec | Zero-copy advantage |
| Wire Size | 70-90% of Protobuf | Compact representation |
| Memory Allocations | 0 per decode | Zero-copy design |
| Cache Misses | <0.1 per field | Fixed-width layout |

## Use Cases

### Primary
- **High-frequency trading**: Microsecond latency requirements
- **IoT edge devices**: Limited memory and CPU
- **Database storage**: Compact on-disk format
- **Network protocols**: Minimal wire overhead
- **Game engines**: Real-time state synchronization

### Secondary
- **Microservices**: API communication
- **Message queues**: Persistent message format
- **Configuration files**: Structured data storage
- **Log aggregation**: Structured log format

## Design Constraints

### Hard Constraints
- Wire format must be platform-independent
- All field access must be O(1) complexity
- No dynamic memory allocation during decoding
- Schema evolution must preserve compatibility

### Soft Constraints
- Prefer simple implementations over complex optimizations
- Minimize external dependencies
- Support embedded systems (limited RAM/CPU)
- Enable vectorized operations where possible

## Success Metrics

### Technical Metrics
- **Throughput**: 10x faster than JSON, 3x faster than Protobuf
- **Latency**: Sub-microsecond field access
- **Size**: Competitive with MessagePack
- **Memory**: Zero allocations per decode operation

### Adoption Metrics
- **Language Support**: Go, C, Python, Rust implementations
- **Ecosystem Integration**: Database plugins, web frameworks
- **Community**: Active contributor base and user feedback

This specification serves as the foundation for all CIBP implementations and tools.