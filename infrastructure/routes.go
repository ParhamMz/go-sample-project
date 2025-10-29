package infrastructure

import (
	"github.com/ParhamMz/go-sample-project/internal/user"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(app *gin.Engine) {
	user.UserRouter(app)
	// Add more here
}
