package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	dto "github.com/lemondseven/girl-band-oshi-server/internal/dto/common"
)

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, &dto.ResponseSuccess[any]{
		Code:    http.StatusOK,
		Message: "Nothing wrong with this API",
		Data:    nil,
	})
}
