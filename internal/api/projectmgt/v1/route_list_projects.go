package api_projectmgt_v1

import (
	"context"
	projectmgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/projectmgt/v1"
)

func (p *projectService) ListProjects(ctx context.Context, request *projectmgtV1.ListProjectsRequest) (*projectmgtV1.ListProjectsResponse, error) {
	projects := p.store.List()

	return &projectmgtV1.ListProjectsResponse{
		Items: projects,
	}, nil
}
