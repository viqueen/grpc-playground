package api_usermgt_v1

import (
	"context"
	usermgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/usermgt/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (u *userService) GetUser(ctx context.Context, request *usermgtV1.GetUserRequest) (*usermgtV1.GetUserResponse, error) {
	user, ok := u.store.Get(request.GetId())
	if !ok {
		return nil, status.Errorf(codes.NotFound, "user with id %s not found", request.Id)
	}

	return &usermgtV1.GetUserResponse{
		Item: user,
	}, nil
}
