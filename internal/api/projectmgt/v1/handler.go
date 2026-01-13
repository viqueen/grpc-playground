package api_projectmgt_v1

import projectmgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/projectmgt/v1"

type projectService struct {
	projectmgtV1.UnimplementedProjectServiceServer
	store *projectStore
}

func newProjectService() projectmgtV1.ProjectServiceServer {
	return &projectService{
		store: newProjectStore(),
	}
}
