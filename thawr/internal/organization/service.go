package organization

import (
	"errors"
	"os"
	"path/filepath"
)

type Service struct {
	Workspace string
}

func NewService(workspace string) *Service {
	return &Service{
		Workspace: workspace,
	}
}

func (s *Service) Create(name string) error {
	if name == "" {
		return errors.New("organization name is required")
	}

	orgPath := filepath.Join(
		s.Workspace,
		"organizations",
		name,
	)

	if _, err := os.Stat(orgPath); err == nil {
		return errors.New("organization already exists")
	}

	dirs := []string{
		orgPath,
		filepath.Join(orgPath, "applications"),
		filepath.Join(orgPath, "resources"),
		filepath.Join(orgPath, "services"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	return nil
}
