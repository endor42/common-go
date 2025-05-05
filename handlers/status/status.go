package status

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type StatusResponse struct {
	Code   int    `json:"code"`
	Status string `json:"status"`
}

func GetStatus(c *gin.Context) {
	c.JSON(http.StatusOK, StatusResponse{Code: http.StatusOK, Status: http.StatusText(http.StatusOK)})
}
