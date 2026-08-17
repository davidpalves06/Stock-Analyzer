---
name: go-development
description: "Get best practices for developing applications with Go."
---

# Go Development Skill

This skill provides guidelines, best practices, and standard patterns for Go (Golang) development.

## Best Practices

### Code Quality & Style

- **Follow Effective Go**: Adhere to the official [Effective Go](https://golang.org/doc/effective_go.html) guidelines.
- **Use `gofmt`**: Always format your code using `go fmt` or `goimports`.
- **Meaningful Names**: Use short, descriptive names for variables (e.g., `i` for index, `r` for reader) and camelCase for multi-word names. Exported identifiers should start with an upper-case letter.
- **Keep Functions Small**: Functions should do one thing and do it well.
- **Handle Errors Explicitly**: Don't ignore errors. Use `if err != nil` and wrap errors with context if necessary using `%w`.
- **Avoid Globals**: Use dependency injection instead of global variables to make code more testable and maintainable.
- **Interfaces for Decoupling**: Define interfaces where they are used (consumer-side) rather than where they are implemented.

### Performance & Concurrency

- **Prefer Composition over Inheritance**: Go doesn't have classes; use embedding for composition.
- **Use Goroutines Wisely**: Don't start a goroutine without knowing how it will stop.
- **Prefer Channels for Communication**: "Do not communicate by sharing memory; instead, share memory by communicating."
- **Use `sync` package for Low-level Synchronization**: Use `sync.Mutex` or `sync.RWMutex` when simple state protection is needed.
- **Profile Your Code**: Use `pprof` to identify bottlenecks before optimizing.

### Testing

- **Implement tests for feature implemented**: When implementing new features or changing existing features, always create new tests or modify existings ones to validate behaviour
- **Write Table-Driven Tests**: Use slices of structs to run multiple test cases through the same logic.
- **Use `testify` for Assertions**: (Optional) Use `github.com/stretchr/testify` for cleaner assertions.
- **Mock Dependencies**: Use interfaces to mock external dependencies like databases or APIs.
- **Run Tests with `-race`**: Always run tests with the race detector enabled to find concurrency bugs.

## Project Structure Pattern

Following the [Standard Go Project Layout](https://github.com/golang-standards/project-layout):

```text
.
├── cmd/                # Main applications (entry points)
│   └── app-name/
│       └── main.go
├── internal/           # Private library code (not importable by other projects)
│   ├── api/            # API definition and routing
│   ├── service/        # Business logic
│   ├── repository/     # Data access layer
│   └── model/          # Domain models (DTOs)
├── pkg/                # Public library code (can be used by other projects)
├── configs/            # Configuration files
├── deployments/        # Docker, Kubernetes, etc.
├── scripts/            # Build, install, and analysis scripts
├── api/                # API contracts (OpenAPI/Swagger, Proto)
├── web/                # Web static assets, templates
├── go.mod              # Go module file
└── go.sum              # Go module checksums
```

## Post-Development Commands

Run these commands before committing your changes to ensure code quality and consistency:

1. **Format Code**:

   ```bash
   go fmt ./...
   ```

   _Ensures consistent styling._

2. **Tidy Modules**:

   ```bash
   go mod tidy
   ```

   _Removes unused dependencies and adds missing ones._

3. **Run Tests**:

   ```bash
   go test -v -race ./...
   ```

   _Runs all tests with the race detector enabled._

4. **Build Check**:
   ```bash
   go build ./...
   ```
   _Ensures the project compiles correctly._
