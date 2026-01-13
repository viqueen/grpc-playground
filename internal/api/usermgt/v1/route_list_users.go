package api_usermgt_v1

import (
	"context"
	usermgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/usermgt/v1"
)

func (u *userService) ListUsers(ctx context.Context, request *usermgtV1.ListUsersRequest) (*usermgtV1.ListUsersResponse, error) {
	users := u.store.List()

	return &usermgtV1.ListUsersResponse{
		Items: users,
	}, nil
}
