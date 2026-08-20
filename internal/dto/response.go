package dto

import "github.com/gin-gonic/gin"

type Response[T any] struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data T      `json:"data,omitempty"`
}

func Success[T any](c *gin.Context, data T) {
	c.JSON(200, Response[T]{
		Code: 0,
		Msg:  "success",
		Data: data,
	})
}

func Fail(c *gin.Context, httpStatus int, code int, msg string) {
	c.JSON(httpStatus, Response[any]{
		Code: code,
		Msg:  msg,
	})
}
