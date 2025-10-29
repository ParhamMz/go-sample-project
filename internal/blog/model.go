package blog

import (
	"time"

	"github.com/ParhamMz/go-sample-project/internal/user"
)

type Blog struct {
	ID        int
	CreatedAt time.Time
	UpdatedAt time.Time
	Author    user.User `gorm:"embedded;embeddedPrefix:user_"`
	Title     string
	Body      string
}
