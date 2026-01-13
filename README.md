# gRPC Playground

A Go-based gRPC server demonstrating efficient service-to-service communication patterns using dependency injection.

## Overview

This project implements two gRPC services (User Management and Project Management) that demonstrate how to handle inter-service dependencies within a single gRPC server without network overhead.

## Architecture

### Services

- **UserService** (`usermgt.v1`): Manages user creation, retrieval, and listing
- **ProjectService** (`projectmgt.v1`): Manages project creation and listing with owner validation

### Key Pattern: In-Process Service Dependencies

A notable feature of this architecture is how `ProjectService` depends on `UserService` **without making network calls**. This is achieved through dependency injection of the service implementation rather than a gRPC client.

#### Traditional Approach (Over-the-Wire)
```go
// ❌ This would require network calls even within the same process
type projectService struct {
    userClient usermgtV1.UserServiceClient  // gRPC client
}

// Network overhead: gRPC call -> serialization -> network -> deserialization
```

#### Our Approach (In-Process)
```go
// ✅ Direct method invocation - no network overhead
type projectService struct {
    userService usermgtV1.UserServiceServer  // Direct server implementation
}

// Direct call: local method invocation on the same object
_, err := p.userService.GetUser(ctx, &usermgtV1.GetUserRequest{
    Id: request.GetOwner().GetId(),
})
```

### How It Works

**1. Service Registration** (`cmd/server/setup_router.go`)
```go
func setupRouter(cfg config.Config, deps *dependencies) *grpc.Server {
    server := grpc.NewServer()

    // Register UserService and capture the implementation
    userService := apiusermgtv1.Register(server, apiusermgtv1.Dependencies{})

    // Inject UserService implementation into ProjectService
    apiprojectmgtv1.Register(server, apiprojectmgtv1.Dependencies{
        UserService: userService,
    })

    return server
}
```

**2. Dependency Declaration** (`internal/api/projectmgt/v1/handler.go`)
```go
type Dependencies struct {
    UserService usermgtV1.UserServiceServer  // Server interface, not client
}

type projectService struct {
    projectmgtV1.UnimplementedProjectServiceServer
    store       *projectStore
    userService usermgtV1.UserServiceServer  // Injected dependency
}
```

**3. Direct Invocation** (`internal/api/projectmgt/v1/route_create_project.go`)
```go
func (p *projectService) CreateProject(ctx context.Context, request *projectmgtV1.CreateProjectRequest) (*projectmgtV1.CreateProjectResponse, error) {
    // Validate owner exists - this is a direct method call, not a network call
    _, err := p.userService.GetUser(ctx, &usermgtV1.GetUserRequest{
        Id: request.GetOwner().GetId(),
    })
    if err != nil {
        return nil, status.Errorf(codes.InvalidArgument, "owner with id %s not found", request.GetOwner().GetId())
    }

    // Create project only if owner is valid
    project := &projectmgtV1.Project{...}
    p.store.Create(project)

    return &projectmgtV1.CreateProjectResponse{Item: project}, nil
}
```

### Benefits

1. **Zero Network Overhead**: Service-to-service calls within the same server are direct method invocations
2. **Type Safety**: Compile-time verification of dependencies
3. **Testability**: Easy to inject mock implementations for testing
4. **Shared Context**: Same request context flows through the call chain
5. **Shared State**: Services can share in-memory state (stores, caches, etc.)
6. **Performance**: Eliminates serialization/deserialization and network latency

## Project Structure

```
.
├── api/go-sdk/              # Generated gRPC code
│   ├── projectmgt/v1/       # Project service protobuf definitions
│   └── usermgt/v1/          # User service protobuf definitions
├── cmd/server/              # Server entry point
│   ├── main.go              # Application bootstrap
│   ├── setup_router.go      # Service registration and wiring
│   ├── start_server.go      # gRPC server lifecycle
│   └── setup_*.go           # Connections and dependencies
├── config/                  # Configuration management
│   └── load.go              # Environment-based config
├── internal/api/            # Service implementations
│   ├── projectmgt/v1/       # Project service logic
│   │   ├── handler.go       # Service registration and dependencies
│   │   ├── store.go         # In-memory project storage
│   │   └── route_*.go       # RPC method implementations
│   └── usermgt/v1/          # User service logic
│       ├── handler.go       # Service registration
│       ├── store.go         # In-memory user storage
│       └── route_*.go       # RPC method implementations
└── test/                    # Test utilities
    └── setup.go             # Test server with bufconn
```

## Running the Server

### Environment Variables

```bash
# Server configuration
SERVER_HOST=localhost
SERVER_PORT=50051

# Database configuration (future use)
DATABASE_HOST=localhost
DATABASE_PORT=5432
DATABASE_NAME=template
DATABASE_USER=template
DATABASE_PASSWORD=template
DATABASE_SSL_MODE=disable

# Environment
ENV_NAME=development
```

### Start the Server

```bash
go run ./cmd/server
```

The server will start on `localhost:50051` by default.

## Testing

The test setup demonstrates the same dependency injection pattern using `bufconn` for in-memory gRPC testing.

### Test Setup (`test/setup.go`)

```go
func setup(t *testing.T) testClients {
    listener := bufconn.Listen(bufSize)
    server := grpc.NewServer()

    // Same wiring pattern as production
    userService := apiusermgtv1.Register(server, apiusermgtv1.Dependencies{})
    apiprojectmgtv1.Register(server, apiprojectmgtv1.Dependencies{
        UserService: userService,
    })

    // In-memory gRPC connection
    conn, _ := grpc.NewClient("passthrough://bufnet",
        grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
            return listener.Dial()
        }),
        grpc.WithTransportCredentials(insecure.NewCredentials()),
    )

    return testClients{
        userClient:    usermgtV1.NewUserServiceClient(conn),
        projectClient: projectmgtV1.NewProjectServiceClient(conn),
    }
}
```

### Run Tests

```bash
go test ./...
```

## API Examples

### Create User

```bash
grpcurl -plaintext -d '{"name": "John Doe"}' \
  localhost:50051 usermgt.v1.UserService/CreateUser
```

### Create Project (with Owner Validation)

```bash
# This validates that the owner exists before creating the project
grpcurl -plaintext -d '{"name": "My Project", "owner": {"id": "user-uuid"}}' \
  localhost:50051 projectmgt.v1.ProjectService/CreateProject
```

If the owner doesn't exist, you'll get an `InvalidArgument` error without creating the project.

## Dependencies

- `google.golang.org/grpc` - gRPC framework
- `google.golang.org/protobuf` - Protocol buffers
- `github.com/gofrs/uuid/v5` - UUID generation
- `github.com/joho/godotenv` - Environment variable management
- `buf.build/gen/go/bufbuild/protovalidate` - Proto validation

## Design Decisions

### Why Server Injection Instead of Client Injection?

When services are co-located in the same process, injecting the server implementation (`UserServiceServer`) instead of creating a client (`UserServiceClient`) provides:

1. **Direct method calls** - No marshaling, unmarshaling, or network I/O
2. **Shared memory** - Services can share in-memory caches and stores
3. **Single transaction context** - The same context flows through all layers
4. **Simpler debugging** - Stack traces show the entire call chain
5. **Better performance** - Eliminates all gRPC overhead for internal calls

### When to Use Client vs Server Injection

- **Server Injection** (this pattern): Services in the same process
- **Client Injection**: Services in different processes/containers that must communicate over the network

## Future Enhancements

- Database integration (currently using in-memory stores)
- Authentication and authorization
- Metrics and observability
- API Gateway for HTTP/JSON translation
- Service discovery for distributed deployment
