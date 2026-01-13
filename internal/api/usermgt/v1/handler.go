package api_usermgt_v1

import (
	usermgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/usermgt/v1"
	"google.golang.org/grpc"
)

type userService struct {
	usermgtV1.UnimplementedUserServiceServer
	store *userStore
}

func newUserService() usermgtV1.UserServiceServer {
	return &userService{
		store: newUserStore(),
	}
}

type Dependencies struct{}

func Register(server *grpc.Server, _ Dependencies) {
	service := newUserService()
	usermgtV1.RegisterUserServiceServer(server, service)
}
