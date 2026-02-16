package utils

import (
    "github.com/gin-gonic/gin"
    "math-platform/internal/dto/response"
)

func Success(c *gin.Context, code int, message string, data interface{}) {
    c.JSON(code, response.Response{
        Success: true,
        Message: message,
        Data:    data,
    })
}

func Error(c *gin.Context, code int, errCode, message string) {
    c.JSON(code, response.Response{
        Success: false,
        Error: &response.ErrorDetail{
            Code:    errCode,
            Message: message,
        },
    })
}