package api_usermgt_v1

import (
	"context"
	"github.com/gofrs/uuid/v5"
	usermgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/usermgt/v1"
)

func (u *userService) CreateUser(ctx context.Context, request *usermgtV1.CreateUserRequest) (*usermgtV1.CreateUserResponse, error) {
	user := &usermgtV1.User{
		Id:   uuid.Must(uuid.NewV4()).String(),
		Name: request.GetName(),
	}

	u.store.Create(user)

	return &usermgtV1.CreateUserResponse{
		Item: user,
	}, nil
}
