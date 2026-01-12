# Crypto Package

Cryptographic utilities for the common-go library.

## UUID v7 Generation

This package provides UUID v7 (time-ordered UUID) generation according to the [IETF draft specification](https://datatracker.ietf.org/doc/html/draft-peabody-dispatch-new-uuid-format).

### Features

- **Time-ordered**: UUIDs are sortable by creation time
- **Monotonically increasing**: Within the same millisecond, UUIDs maintain uniqueness through random data
- **Database-friendly**: Better index performance than UUID v4 due to sequential nature
- **Globally unique**: Combines timestamp with cryptographically random data
- **RFC 4122 compliant**: Follows standard UUID format

### Usage

```go
import "github.com/endor42/common-go/crypto"

// Generate a UUID v7 (returns error if random generation fails)
uuid, err := crypto.GenerateUUIDv7()
if err != nil {
    log.Fatal(err)
}
fmt.Println(uuid) // e.g., "019bb1d5-de1c-71bf-b5cc-bdfb8ddc1eb8"

// Generate a UUID v7 (panics on error - use when failure is unrecoverable)
uuid := crypto.MustGenerateUUIDv7()
fmt.Println(uuid) // e.g., "019bb1d5-de1d-7491-8049-48f8867b400a"
```

### UUID v7 Structure

```
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                           unix_ts_ms                          |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|          unix_ts_ms           |  ver  |       rand_a          |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|var|                        rand_b                             |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                            rand_b                             |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

- **unix_ts_ms** (48 bits): Unix timestamp in milliseconds
- **ver** (4 bits): Version = 7 (0b0111)
- **rand_a** (12 bits): Random data
- **var** (2 bits): Variant = 0b10 (RFC 4122)
- **rand_b** (62 bits): Random data

### Benefits Over UUID v4

1. **Better Database Performance**
   - Sequential nature improves B-tree index performance
   - Reduces index fragmentation
   - Better cache locality

2. **Time-Ordered**
   - Can sort by UUID to get chronological order
   - Useful for pagination and time-based queries

3. **Debugging**
   - Timestamp embedded in UUID makes debugging easier
   - Can visually identify when a record was created

### Example: Database Primary Keys

```go
type User struct {
    ID        int    `db:"id"`           // Internal auto-increment ID
    PublicID  string `db:"public_id"`    // UUID v7 for public API
    Username  string `db:"username"`
    CreatedAt time.Time `db:"created_at"`
}

func CreateUser(username string) (*User, error) {
    publicID, err := crypto.GenerateUUIDv7()
    if err != nil {
        return nil, fmt.Errorf("failed to generate UUID: %w", err)
    }
    
    user := &User{
        PublicID:  publicID,
        Username:  username,
        CreatedAt: time.Now(),
    }
    
    // Insert into database...
    return user, nil
}
```

### Performance

Benchmark results on Apple M2 Pro:

```
BenchmarkGenerateUUIDv7-12    2229980    526.0 ns/op    184 B/op    7 allocs/op
```

- ~526 nanoseconds per UUID generation
- ~1.9 million UUIDs per second
- Suitable for high-throughput applications

### Thread Safety

UUID generation is thread-safe and can be called concurrently from multiple goroutines. The `crypto/rand` package used internally is safe for concurrent use.

### Testing

Run tests:
```bash
go test -v ./crypto/
```

Run benchmarks:
```bash
go test -bench=. -benchmem ./crypto/
```

