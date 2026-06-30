package hctx

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type RequestContext struct {
	Page   int
	Limit  int
	Offset int
}

func ExtractRequestCtx(c *gin.Context) (RequestContext, bool) {
	return RequestContext{}, true
}

func BadRequest(c *gin.Context, msg string) {
	c.JSON(http.StatusBadRequest, gin.H{
		"error": msg,
	})
}

func Unauthorized(c *gin.Context, msg string) {
	c.JSON(http.StatusUnauthorized, gin.H{
		"error": msg,
	})
}

func NotFound(c *gin.Context, msg string) {
	c.JSON(http.StatusNotFound, gin.H{
		"error": msg,
	})
}

func InternalServerError(c *gin.Context, msg string) {
	c.JSON(http.StatusInternalServerError, gin.H{
		"error": msg,
	})
}

func RespondOK(c *gin.Context, data any) {
	c.JSON(http.StatusOK, data)
}

func RespondCreated(c *gin.Context, data any, err error) {
	if err != nil {
		InternalServerError(c, err.Error())
		return
	}

	c.JSON(http.StatusCreated, data)
}

func Respond(c *gin.Context, data any, err error) {
	if err != nil {
		InternalServerError(c, err.Error())
		return
	}

	c.JSON(http.StatusOK, data)
}