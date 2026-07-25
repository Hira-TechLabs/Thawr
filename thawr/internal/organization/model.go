package organization

import "time"

type Organization struct {
	ID          string    `yaml:"id"`
	Name        string    `yaml:"name"`
	DisplayName string    `yaml:"displayName"`
	Status      string    `yaml:"status"`
	CreatedAt   time.Time `yaml:"createdAt"`
}
