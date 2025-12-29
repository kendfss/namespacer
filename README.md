# namespacer

A high-performance, thread-safe Go library for generating non-colliding file
names with advanced file protection logic.

## Features

- **Thread-safe operations** - Multiple goroutines can safely use the same
  `NameSpacer` instance
- **Flexible naming patterns** - Customizable format strings with validation
- **Advanced file protection** - Sophisticated guard system to decide which
  files to protect
- **Cross-platform compatibility** - Works with any `fs.FS` implementation
- **Batch processing** - Process multiple files with configurable error handling
- **Backwards compatible** - Supports Go 1.16+ with compatibility shims for
  newer features

## Installation

```bash
go get github.com/kendfss/namespacer
```

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/kendfss/namespacer"
)

func main() {
    // Basic usage - creates "file_2.txt" if "file.txt" exists
    newPath, err := namespacer.Space("file.txt")
    if err != nil {
        panic(err)
    }
    fmt.Println(newPath)
    
    // Batch processing
    paths := []string{"file1.txt", "file2.txt", "file3.txt"}
    results, err := namespacer.All(paths, namespacer.ContinueOnError)
    if err != nil {
        // handle error (contains all errors joined)
    }
}
```

## Core Concepts

### NameSpacer

The main struct that handles name spacing operations. It's thread-safe and can
be configured with various options:

```go
ns := namespacer.New(
    namespacer.WithFormat(" (%d)"),  // Custom format: "file (2).txt"
    namespacer.WithIndex(3),         // Start numbering from 3
    namespacer.WithGuard(namespacer.GuardSizeBigger(100)),  // Protect files > 100 bytes
)
```

### Guards

Guards determine whether an existing file should be protected from being
overwritten:

```go
// Protect all existing files (default)
guard1 := namespacer.GuardNotNil

// Protect files larger than 1KB
guard2 := namespacer.GuardSizeBigger(1024)

// Combine guards: protect files that exist AND are larger than 1KB
guard3 := namespacer.GuardAnd(namespacer.GuardNotNil, namespacer.GuardSizeBigger(1024))

// Invert a guard: only overwrite files smaller than 100 bytes
guard4 := namespacer.GuardNot(namespacer.GuardSizeSmaller(100))
```

### Format Strings

The library supports a subset of Go's format verbs focused on integer
formatting:

```go
// Valid formats:
"%d"      // Decimal
"%x"      // Lowercase hex
"%X"      // Uppercase hex
"%b"      // Binary
"%o"      // Octal
"%p"      // Pointer (hex)
"%v"      // Default format

// With flags and width:
"%+d"     // Always show sign
"%-10d"   // Left-justified, width 10
"%010d"   // Zero-padded, width 10
"%#x"     // Add 0x prefix for hex
```

## Advanced Usage

### Custom File Systems

Use with any `fs.FS` implementation:

```go
memFS := fstest.MapFS{
    "existing.txt": &fstest.MapFile{},
}

ns := namespacer.New(namespacer.WithFS(memFS))
newPath, _ := ns.Space("existing.txt")
```

### Concurrent Usage

```go
ns := namespacer.New()
var wg sync.WaitGroup
results := make(chan string, 100)

for i := 0; i < 10; i++ {
    wg.Add(1)
    go func(path string) {
        defer wg.Done()
        newPath, _ := ns.Space(path)
        results <- newPath
    }(fmt.Sprintf("file%d.txt", i))
}

wg.Wait()
close(results)
```

### Error Handling Policies

```go
paths := []string{"a.txt", "b.txt", "c.txt"}

// Continue processing even if some files fail
results, err := ns.All(paths, namespacer.ContinueOnError)
if err != nil {
    // err contains all errors joined with newlines
}

// Stop at first error
results, err := ns.All(paths, namespacer.ReturnOnError)
```

## Performance

The library is optimized for performance with:

- Minimal allocations in hot paths
- Efficient file extension detection for compound extensions (.tar.gz, .tar.bz2,
  etc.)
- Thread-safe operations with read-write locks for high concurrency

## API Reference

### Main Functions

- `Space(path string, opts ...Option) (string, error)` - Get spaced version of a
  path
- `SpaceMust(path string, opts ...Option) string` - Panic on error version
- `All(paths []string, policy ErrorPolicy, opts ...Option) ([]string, error)` -
  Batch processing
- `Ext(path string) string` - Get file extension (handles compound extensions)

### Configuration Options

- `WithFormat(format string) (Option, error)` - Set naming pattern
- `WithIndex(index uint) Option` - Set starting index
- `WithFS(sys fs.FS) Option` - Set file system
- `WithGuard(guard Guard) Option` - Set protection logic
- `WithStat(stat func(fs.FS, string) (fs.FileInfo, error)) Option` - Custom stat
  function

### Guard Functions

- `GuardNotNil` - Protect existing files
- `GuardSizeEqual`, `GuardSizeSmaller`, `GuardSizeBigger` - Size-based
  protection
- `GuardNot`, `GuardOr`, `GuardAnd`, `GuardXor` - Guard combinators

## Examples

See [example_test.go](./example_test.go) for more usage examples.

## Compatibility

The library supports Go 1.16+. It automatically uses `errors.Join` when
available (Go 1.20+) and provides a compatibility implementation for older
versions.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Add tests for your changes
4. Ensure all tests pass: `go test ./...`
5. Submit a pull request

## License

[MIT](./LICENSE)

## Benchmarks

Run benchmarks with:

```bash
go test -bench=. -benchmem
```
