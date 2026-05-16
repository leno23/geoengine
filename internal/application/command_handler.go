package application

import (
	"context"

	"github.com/yourcompany/geoengine/internal/domain"
)

type CommandHandler interface {
	Handle(ctx context.Context, cmd Command) error
}

type Command interface {
	Execute() error
}

type PersistCommand struct {
	Entity *domain.SpatialEntity
	Repo   domain.SpatialRepository
}

func (c *PersistCommand) Execute() error {
	return c.Repo.Persist(context.Background(), c.Entity)
}

type DeleteCommand struct {
	ID   string
	Repo domain.SpatialRepository
}

func (c *DeleteCommand) Execute() error {
	return c.Repo.Purge(context.Background(), c.ID)
}
