package user

import (
	"log"

	"github.com/ParhamMz/go-sample-project/infrastructure/db/gen/query"
	"github.com/gin-gonic/gin"
)

func ListUsers(ctx *gin.Context) {
	users, err := query.User.WithContext(ctx).Find()
	if err != nil {
		log.Fatal("Error listing users.")
	}

	ctx.JSON(200, gin.H{
		"users": users,
	})
}
