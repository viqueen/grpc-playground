package api_usermgt_v1

import usermgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/usermgt/v1"

type userService struct {
	usermgtV1.UnimplementedUserServiceServer
}

func newUserService() usermgtV1.UserServiceServer {
	return &userService{}
}
