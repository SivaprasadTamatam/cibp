# CIBP-IDL: Schema Definition Language v1.0

## Overview

CIBP-IDL (CIBP Interface Definition Language) is a simple, readable syntax for defining message schemas. Schema files use the `.cibp` extension and generate language-specific code for encoding/decoding.

## File Structure

```cibp
// Schema metadata
schema PersonAPI {
    version: 1.2.0
    namespace: com.example.api
    description: "User management API messages"
}

// Type definitions
struct Person {
    1: string name
    2: uint32 age  
    3: optional string email
    4: repeated Address addresses
}

struct Address {
    1: string street
    2: string city
    3: string zipcode
    4: optional string country = "USA"
}

// Enum definitions  
enum Status {
    UNKNOWN = 0
    ACTIVE = 1
    INACTIVE = 2
    SUSPENDED = 3
}
```

## Schema Declaration

Every `.cibp` file must start with a schema declaration:

```cibp
schema SchemaName {
    version: MAJOR.MINOR.PATCH
    namespace: reverse.domain.notation
    description: "Optional description"
    id: 12345  // Optional numeric ID (0-65535)
}
```

### Schema Properties

| Property | Required | Type | Description |
|----------|----------|------|-------------|
| `version` | Yes | Semantic Version | Schema version (x.y.z) |
| `namespace` | Yes | String | Reverse domain notation |
| `description` | No | String | Human-readable description |
| `id` | No | uint16 | Numeric schema identifier |

### Versioning Rules

1. **MAJOR**: Increment for breaking changes (removing fields, changing types)
2. **MINOR**: Increment for backward-compatible changes (adding optional fields)
3. **PATCH**: Increment for documentation/non-functional changes

## Type Definitions

### Primitive Types

| CIBP Type | Syntax | Description |
|-----------|--------|-------------|
| Signed Integers | `int8`, `int16`, `int32`, `int64` | Two's complement integers |
| Unsigned Integers | `uint8`, `uint16`, `uint32`, `uint64` | Unsigned integers |
| Floating Point | `float32`, `float64` | IEEE 754 floats |
| Boolean | `bool` | True/false values |
| String | `string` | UTF-8 encoded text |
| Binary | `bytes` | Raw binary data |

### Struct Definitions

```cibp
struct StructName {
    field_number: [modifiers] type field_name [= default_value]
}
```

#### Field Numbers
- Must be positive integers (1-65535)
- Must be unique within the struct
- Should not be reused after deletion for compatibility
- Can have gaps (recommended for future additions)

#### Field Modifiers

| Modifier | Description | Example |
|----------|-------------|---------|
| `optional` | Field may be absent | `3: optional string email` |
| `required` | Field must be present (default) | `1: string name` |
| `repeated` | Array of values | `4: repeated Address addresses` |

#### Default Values

Optional fields can specify default values:

```cibp
struct Config {
    1: optional uint32 timeout = 30
    2: optional bool enabled = true  
    3: optional string env = "production"
    4: optional float64 ratio = 1.5
}
```

### Enum Definitions

```cibp
enum EnumName {
    NAME1 = value1
    NAME2 = value2
    ...
}
```

#### Enum Rules
- Values must be non-negative integers
- First enum value should be 0 (unknown/default)
- Values need not be sequential
- Names must be UPPER_CASE with underscores

```cibp
enum HttpStatus {
    UNKNOWN = 0
    OK = 200
    NOT_FOUND = 404
    SERVER_ERROR = 500
}
```

### Array Types

Arrays use the `repeated` modifier:

```cibp
struct Message {
    1: repeated string tags          // Array of strings
    2: repeated uint32 scores        // Array of integers  
    3: repeated Person contacts      // Array of structs
}
```

### Nested Types

Structs can contain other structs:

```cibp
struct Company {
    1: string name
    2: Address headquarters
    3: repeated Person employees
}

struct Address {
    1: string street
    2: string city  
    3: string country
}

struct Person {
    1: string name
    2: uint32 age
}
```

## Comments

CIBP-IDL supports C-style comments:

```cibp
// Single-line comment

/*
 * Multi-line comment
 * can span multiple lines
 */

struct User {
    1: string name        // User's full name
    2: uint32 id         /* Unique identifier */
    3: optional string email  // Contact email
}
```

## Imports

Import definitions from other schema files:

```cibp
// Import specific types
import "common.cibp" (Address, PhoneNumber)

// Import all types  
import "types.cibp" (*)

// Import with alias
import "external.cibp" (User as ExternalUser)

schema MyAPI {
    version: 1.0.0
    namespace: com.mycompany.api
}

struct Employee {
    1: string name
    2: Address home_address  // From common.cibp
    3: ExternalUser account  // From external.cibp
}
```

## Complete Example

```cibp
// File: user-service.cibp

import "common.cibp" (Address, Timestamp)

schema UserService {
    version: 1.3.0
    namespace: com.company.userservice
    description: "User management service messages"
    id: 1001
}

enum UserRole {
    UNKNOWN = 0
    GUEST = 1
    USER = 2
    ADMIN = 3
    SUPER_ADMIN = 4
}

enum AccountStatus {
    UNKNOWN = 0
    ACTIVE = 1
    SUSPENDED = 2
    DELETED = 3
}

struct User {
    1: string username
    2: string email
    3: optional string full_name
    4: uint64 user_id
    5: UserRole role = USER
    6: AccountStatus status = ACTIVE
    7: Timestamp created_at
    8: optional Timestamp last_login
    9: repeated Address addresses
    10: optional bytes profile_picture
    11: repeated string tags
    12: optional UserPreferences preferences
}

struct UserPreferences {
    1: string timezone = "UTC"
    2: string language = "en"  
    3: bool email_notifications = true
    4: bool sms_notifications = false
    5: float32 ui_scale = 1.0
}

struct CreateUserRequest {
    1: string username
    2: string email
    3: string password
    4: optional string full_name
    5: optional UserRole role = USER
}

struct CreateUserResponse {
    1: bool success
    2: optional User user
    3: optional string error_message
    4: optional uint32 error_code
}
```

## Validation Rules

### Syntax Rules
1. Schema declaration must be first (after imports)
2. Field numbers must be positive and unique within struct
3. Enum values must be non-negative integers  
4. Type names must be PascalCase
5. Field names must be snake_case
6. Enum constants must be UPPER_CASE

### Semantic Rules
1. Imported types must exist in referenced files
2. Circular dependencies are not allowed
3. Default values must match field type
4. Required fields cannot have default values
5. Field numbers should not be reused within a struct

### Compatibility Rules
1. Adding optional fields is backward compatible
2. Removing fields breaks compatibility
3. Changing field types breaks compatibility  
4. Changing field numbers breaks compatibility
5. Adding enum values is backward compatible
6. Removing enum values may break compatibility

## Code Generation

The CIBP compiler generates language-specific code:

```bash
# Generate Go code
cibp generate --lang=go --input=user-service.cibp --output=./gen/

# Generate C code  
cibp generate --lang=c --input=user-service.cibp --output=./gen/

# Generate Python code
cibp generate --lang=python --input=user-service.cibp --output=./gen/
```

Generated code includes:
- Struct definitions
- Encoder functions
- Decoder functions  
- Validation functions
- Helper utilities

This schema definition language provides a clear, maintainable way to define CIBP message formats while ensuring cross-language compatibility.