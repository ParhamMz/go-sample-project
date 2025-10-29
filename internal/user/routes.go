package user

import (
	"github.com/gin-gonic/gin"
)

func UserRouter(r *gin.Engine) {
	{
		v1 := r.Group("v1/")
		v1.GET("users/", ListUsers)
	}
}
