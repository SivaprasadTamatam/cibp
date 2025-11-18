# CIBP Quick Start Tutorial

## Introduction

This tutorial will guide you through using CIBP (Compact Interoperable Binary Protocol) for high-performance binary serialization in Go.

## Prerequisites

- Go 1.20 or later
- Basic understanding of struct serialization

## Installation

```bash
go get github.com/SivaprasadTamatam/cibp/pkg/cibp
```

## Step 1: Define Your Data Structure

Start by defining a Go struct with CIBP field tags:

```go
package main

import (
    "fmt"
    "log"
    "reflect"
    
    "github.com/SivaprasadTamatam/cibp/pkg/cibp"
)

// User represents a user account
type User struct {
    ID       uint64  `cibp:"1"`
    Username string  `cibp:"2"`
    Email    string  `cibp:"3"`
    Age      uint32  `cibp:"4"`
    Active   bool    `cibp:"5"`
}
```

**Field Tags:** Each field needs a unique `cibp:"N"` tag where N is the field number (1-65535).

## Step 2: Create a Schema

CIBP requires a schema definition for type safety and evolution:

```go
func createUserSchema() *cibp.Schema {
    schema := cibp.NewSchema(1, "1.0.0", "example.User")
    
    // Add fields: (number, name, type, required, default)
    schema.AddField(1, "ID", reflect.TypeOf(uint64(0)), true, nil)
    schema.AddField(2, "Username", reflect.TypeOf(""), true, nil)
    schema.AddField(3, "Email", reflect.TypeOf(""), true, nil)
    schema.AddField(4, "Age", reflect.TypeOf(uint32(0)), true, nil)
    schema.AddField(5, "Active", reflect.TypeOf(true), false, false) // Optional
    
    return schema
}
```

**Schema Parameters:**
- `ID`: Unique schema identifier (0-65535)
- `Version`: Semantic version string
- `Namespace`: Unique namespace (e.g., package path)

## Step 3: Encode Data

Create and encode your data structure:

```go
func main() {
    // Create schema
    schema := createUserSchema()
    
    // Create user data
    user := User{
        ID:       12345,
        Username: "alice",
        Email:    "alice@example.com",
        Age:      28,
        Active:   true,
    }
    
    // Create encoder
    encoder := cibp.NewEncoder(schema)
    
    // Encode to binary
    data, err := encoder.Encode(user)
    if err != nil {
        log.Fatal("Encode failed:", err)
    }
    
    fmt.Printf("User encoded to %d bytes\n", len(data))
    
    // ... continue with decoding
}
```

## Step 4: Decode Data

Decode the binary data back to a Go struct:

```go
    // Create decoder
    decoder := cibp.NewDecoder(schema)
    
    // Decode from binary
    var decodedUser User
    err = decoder.Decode(data, &decodedUser)
    if err != nil {
        log.Fatal("Decode failed:", err)
    }
    
    fmt.Printf("Original:  %+v\n", user)
    fmt.Printf("Decoded:   %+v\n", decodedUser)
    fmt.Printf("Match: %t\n", user == decodedUser)
```

## Step 5: Zero-Copy Field Access

Access individual fields without full deserialization:

```go
    // Access specific fields efficiently
    username, err := decoder.GetField(2) // Username field
    if err != nil {
        log.Fatal("Field access failed:", err)
    }
    
    email, err := decoder.GetField(3) // Email field
    if err != nil {
        log.Fatal("Field access failed:", err)
    }
    
    fmt.Printf("Username: %s\n", username)
    fmt.Printf("Email: %s\n", email)
```

## Complete Example

Here's the full working example:

```go
package main

import (
    "fmt"
    "log"
    "reflect"
    
    "github.com/SivaprasadTamatam/cibp/pkg/cibp"
)

type User struct {
    ID       uint64  `cibp:"1"`
    Username string  `cibp:"2"`
    Email    string  `cibp:"3"`
    Age      uint32  `cibp:"4"`
    Active   bool    `cibp:"5"`
}

func createUserSchema() *cibp.Schema {
    schema := cibp.NewSchema(1, "1.0.0", "example.User")
    schema.AddField(1, "ID", reflect.TypeOf(uint64(0)), true, nil)
    schema.AddField(2, "Username", reflect.TypeOf(""), true, nil)
    schema.AddField(3, "Email", reflect.TypeOf(""), true, nil)
    schema.AddField(4, "Age", reflect.TypeOf(uint32(0)), true, nil)
    schema.AddField(5, "Active", reflect.TypeOf(true), false, false)
    return schema
}

func main() {
    schema := createUserSchema()
    
    user := User{
        ID:       12345,
        Username: "alice",
        Email:    "alice@example.com", 
        Age:      28,
        Active:   true,
    }
    
    // Encode
    encoder := cibp.NewEncoder(schema)
    data, err := encoder.Encode(user)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Encoded: %d bytes\n", len(data))
    
    // Decode
    decoder := cibp.NewDecoder(schema)
    var decoded User
    err = decoder.Decode(data, &decoded)
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Success: %t\n", user == decoded)
}
```

## Advanced Features

### Arrays and Slices

```go
type Message struct {
    ID    uint32   `cibp:"1"`
    Tags  []string `cibp:"2"`
    Data  []byte   `cibp:"3"`
}

// In schema:
schema.AddField(2, "Tags", reflect.TypeOf([]string{}), true, nil)
schema.AddField(3, "Data", reflect.TypeOf([]byte{}), true, nil)
```

### Optional Fields with Defaults

```go
type Config struct {
    Host    string `cibp:"1"`
    Port    uint32 `cibp:"2" cibp_optional:"true" cibp_default:"8080"`
    Debug   bool   `cibp:"3" cibp_optional:"true" cibp_default:"false"`
}

// In schema:
schema.AddField(2, "Port", reflect.TypeOf(uint32(0)), false, uint32(8080))
schema.AddField(3, "Debug", reflect.TypeOf(true), false, false)
```

### Message Validation

```go
// Validate wire format
err := cibp.ValidateMessage(data)
if err != nil {
    log.Fatal("Invalid message:", err)
}

// Get message information
info, err := cibp.GetMessageInfo(data)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Schema ID: %d, Fields: %d\n", info.SchemaID, info.FieldCount)
```

## Performance Tips

1. **Reuse encoders/decoders** for better allocation patterns
2. **Pre-allocate buffers** using `encoder.EstimateSize()`
3. **Use zero-copy field access** for hot paths
4. **Batch operations** when processing multiple messages

## Next Steps

- Learn about [schema evolution](schema-evolution.md)
- Explore [CLI tools](cli-tools.md) for debugging
- Check out [benchmarking guide](benchmarking.md)
- See [production deployment](deployment.md) best practices

## Troubleshooting

### Common Errors

**"field not found in schema"**
- Ensure struct field has correct `cibp:"N"` tag
- Verify field number exists in schema definition

**"required field is missing"**
- Check that all required fields are set in struct
- Consider making field optional if appropriate

**"schema ID mismatch"**
- Ensure encoder and decoder use same schema
- Check schema ID matches between systems

**"invalid header format"**
- Verify data is valid CIBP format
- Check for data corruption during transmission