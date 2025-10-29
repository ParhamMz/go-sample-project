package main

import (
	"github.com/ParhamMz/go-sample-project/infrastructure"
	"github.com/ParhamMz/go-sample-project/infrastructure/db"
	"github.com/ParhamMz/go-sample-project/initializers"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnv()
	db.DBConnection()
}

func main() {
	router := gin.Default()

	infrastructure.RegisterRoutes(router)

	router.Run()
}
