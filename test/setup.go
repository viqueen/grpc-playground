package test

import (
	"context"
	"net"
	"testing"

	projectmgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/projectmgt/v1"
	usermgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/usermgt/v1"
	apiprojectmgtv1 "github.com/viqueen/grpc-playground/internal/api/projectmgt/v1"
	apiusermgtv1 "github.com/viqueen/grpc-playground/internal/api/usermgt/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

type testClients struct {
	userClient    usermgtV1.UserServiceClient
	projectClient projectmgtV1.ProjectServiceClient
}

func setup(t *testing.T) testClients {
	listener := bufconn.Listen(bufSize)

	server := grpc.NewServer()
	userService := apiusermgtv1.Register(server, apiusermgtv1.Dependencies{})
	_ = apiprojectmgtv1.Register(server, apiprojectmgtv1.Dependencies{
		UserService: userService,
	})

	go func() {
		if err := server.Serve(listener); err != nil {
			t.Errorf("Server exited with error: %v", err)
		}
	}()

	conn, err := grpc.NewClient("passthrough://bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("Failed to create client connection: %v", err)
	}

	t.Cleanup(func() {
		_ = conn.Close()
		server.Stop()
		_ = listener.Close()
	})

	return testClients{
		userClient:    usermgtV1.NewUserServiceClient(conn),
		projectClient: projectmgtV1.NewProjectServiceClient(conn),
	}
}
