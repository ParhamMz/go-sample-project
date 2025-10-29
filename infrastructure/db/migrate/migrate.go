package main

import (
	"github.com/ParhamMz/go-sample-project/internal/user"

	"github.com/ParhamMz/go-sample-project/infrastructure/db"
	"github.com/ParhamMz/go-sample-project/initializers"
)

func init() {
	initializers.LoadEnv()
	db.DBConnection()
}

func main() {
	db.DB.AutoMigrate(&user.User{})
}
