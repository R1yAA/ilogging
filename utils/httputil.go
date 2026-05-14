package utils

import "github.com/gin-gonic/gin"

func GetBasePath(ctx *gin.Context) string {
	fullURL := ctx.Request.RequestURI
	for i, c := range fullURL {
		if c == '?' {
			return fullURL[:i]
		}
	}
	return fullURL
}
