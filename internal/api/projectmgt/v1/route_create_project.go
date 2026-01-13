package api_projectmgt_v1

import (
	"context"
	"github.com/gofrs/uuid/v5"
	projectmgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/projectmgt/v1"
)

func (p *projectService) CreateProject(ctx context.Context, request *projectmgtV1.CreateProjectRequest) (*projectmgtV1.CreateProjectResponse, error) {
	project := &projectmgtV1.Project{
		Id:    uuid.Must(uuid.NewV4()).String(),
		Name:  request.GetName(),
		Owner: request.GetOwner(),
	}

	p.store.Create(project)

	return &projectmgtV1.CreateProjectResponse{
		Item: project,
	}, nil
}
