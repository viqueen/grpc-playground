package api_projectmgt_v1

import projectmgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/projectmgt/v1"

type projectService struct {
	projectmgtV1.UnimplementedProjectServiceServer
}

func newProjectService() projectmgtV1.ProjectServiceServer {
	return &projectService{}
}
