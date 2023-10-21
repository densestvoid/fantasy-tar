package users

import "github.com/google/uuid"

type User struct {
	ID             uuid.UUID
	Email          string
	HashedPassword string
}

func (u User) String() string {
	return u.Email
}

type Player struct {
	ID     uuid.UUID
	UserID uuid.UUID
	Name   string
}

func (p Player) String() string {
	return p.Name
}

type Session struct {
	ID           uuid.UUID
	User         User
	Player       Player
	AdminEnabled bool
}
