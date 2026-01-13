package api_projectmgt_v1

import (
	"sync"

	projectmgtV1 "github.com/viqueen/grpc-playground/api/go-sdk/projectmgt/v1"
)

type projectStore struct {
	mu       sync.RWMutex
	projects map[string]*projectmgtV1.Project
}

func newProjectStore() *projectStore {
	return &projectStore{
		projects: make(map[string]*projectmgtV1.Project),
	}
}

func (s *projectStore) Create(project *projectmgtV1.Project) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.projects[project.Id] = project
}

func (s *projectStore) List() []*projectmgtV1.Project {
	s.mu.RLock()
	defer s.mu.RUnlock()

	projects := make([]*projectmgtV1.Project, 0, len(s.projects))
	for _, project := range s.projects {
		projects = append(projects, project)
	}
	return projects
}
