package api_projectmgt_v1

import (
	projectmgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/projectmgt/v1"
	"google.golang.org/grpc"
)

type projectService struct {
	projectmgtV1.UnimplementedProjectServiceServer
	store *projectStore
}

func newProjectService() projectmgtV1.ProjectServiceServer {
	return &projectService{
		store: newProjectStore(),
	}
}

type Dependencies struct{}

func Register(server *grpc.Server, deps Dependencies) {
	service := newProjectService()
	projectmgtV1.RegisterProjectServiceServer(server, service)
}
