package test

import (
	"context"
	"github.com/gofrs/uuid/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	projectmgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/projectmgt/v1"
	usermgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/usermgt/v1"
	"testing"
)

func TestServer(t *testing.T) {
	clients := setup(t)
	ctx := context.Background()

	// create 2 users
	userOne, err := clients.userClient.CreateUser(ctx, &usermgtV1.CreateUserRequest{
		Name: "User One",
	})
	require.NoError(t, err)
	userTwo, err := clients.userClient.CreateUser(ctx, &usermgtV1.CreateUserRequest{
		Name: "User Two",
	})
	require.NoError(t, err)

	listUsersResponse, err := clients.userClient.ListUsers(ctx, &usermgtV1.ListUsersRequest{})
	require.NoError(t, err)
	assert.Len(t, listUsersResponse.GetItems(), 2)
	assert.Equal(t, listUsersResponse.GetNextPageToken(), "")
	assert.Contains(t, listUsersResponse.GetItems(), userOne.GetItem())
	assert.Contains(t, listUsersResponse.GetItems(), userTwo.GetItem())

	// create 1 project with known owner
	projectOne, err := clients.projectClient.CreateProject(ctx, &projectmgtV1.CreateProjectRequest{
		Name:  "Project One",
		Owner: &usermgtV1.UserRef{Id: userOne.GetItem().GetId()},
	})
	require.NoError(t, err)

	projectTwo, err := clients.projectClient.CreateProject(ctx, &projectmgtV1.CreateProjectRequest{
		Name:  "Project Two",
		Owner: &usermgtV1.UserRef{Id: uuid.Must(uuid.NewV4()).String()},
	})
	require.Error(t, err)
	require.Nil(t, projectTwo)

	listProjectsResponse, err := clients.projectClient.ListProjects(ctx, &projectmgtV1.ListProjectsRequest{})
	require.NoError(t, err)
	assert.Len(t, listProjectsResponse.GetItems(), 1)
	assert.Equal(t, listProjectsResponse.GetNextPageToken(), "")
	assert.Contains(t, listProjectsResponse.GetItems(), projectOne.GetItem())
}
