package api_projectmgt_v1

import (
	"context"
	"github.com/gofrs/uuid/v5"
	projectmgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/projectmgt/v1"
	usermgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/usermgt/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (p *projectService) CreateProject(ctx context.Context, request *projectmgtV1.CreateProjectRequest) (*projectmgtV1.CreateProjectResponse, error) {
	if request.GetOwner() == nil {
		return nil, status.Error(codes.InvalidArgument, "owner is required")
	}

	_, err := p.userService.GetUser(ctx, &usermgtV1.GetUserRequest{
		Id: request.GetOwner().GetId(),
	})
	if err != nil {
		return nil, status.Errorf(codes.InvalidArgument, "owner with id %s not found", request.GetOwner().GetId())
	}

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
