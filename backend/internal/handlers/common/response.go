package common

import (
	"github.com/gin-gonic/gin"
)

const userIDKey = "user_id"

func Fail(c *gin.Context, err error) {
	_ = c.Error(err)
	c.Abort()
}

func Respond(c *gin.Context, status int, data any, err error) {
	if err != nil {
		Fail(c, err)
		return
	}
	c.JSON(status, data)
}

func RespondEmpty(c *gin.Context, status int, err error) {
	if err != nil {
		Fail(c, err)
		return
	}
	c.Status(status)
}

func UserID(c *gin.Context) int64 {
	value, _ := c.Get(userIDKey)
	id, _ := value.(int64)
	return id
}
