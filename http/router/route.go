package router

import "github.com/gin-gonic/gin"

type Route struct {
	Methods     []string
	Path        string
	HandlerFunc gin.HandlerFunc
}
