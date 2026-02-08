package models

import "github.com/gin-gonic/gin"

type CommonResponse struct {
	Status  bool        `json:"status"`
	Data    interface{} `json:"data"`
	Message string      `json:"message"`
}

func (cm CommonResponse) Success(context *gin.Context, httpStatus int, message string, data interface{}) {
	cm.Status = true
	cm.Message = message
	if data != nil {
		cm.Data = data
	} else {
		cm.Data = gin.H{}
	}
	context.JSON(httpStatus, cm)
}

func (cm CommonResponse) Failure(context *gin.Context, httpStatus int, message string) {
	cm.Status = false
	cm.Message = message
	cm.Data = gin.H{}
	context.JSON(httpStatus, cm)
}
