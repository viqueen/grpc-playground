package api_projectmgt_v1

import (
	projectmgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/projectmgt/v1"
	usermgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/usermgt/v1"
	"google.golang.org/grpc"
)

type projectService struct {
	projectmgtV1.UnimplementedProjectServiceServer
	store       *projectStore
	userService usermgtV1.UserServiceServer
}

func newProjectService(deps Dependencies) projectmgtV1.ProjectServiceServer {
	return &projectService{
		store:       newProjectStore(),
		userService: deps.UserService,
	}
}

type Dependencies struct {
	UserService usermgtV1.UserServiceServer
}

func Register(server *grpc.Server, deps Dependencies) projectmgtV1.ProjectServiceServer {
	service := newProjectService(deps)
	projectmgtV1.RegisterProjectServiceServer(server, service)
	return service
}
