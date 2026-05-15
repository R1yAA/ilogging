package ierror

import (
	"net/http"

	"github.com/R1yAA/ilogging/constants"
	"github.com/gin-gonic/gin"
)

type IErrorResponse struct {
	Message      string `json:"message"`
	ErrorCode    string `json:"errorcode"`
	ErrorTitle   string `json:"errortitle"`
	ErrorMessage string `json:"errormessage"`
	TraceId      string `json:"traceId"`
}

func NewGinError(ginErr *gin.Error, ctx *gin.Context, errorCode string) IErrorResponse {
	ctx.Status(http.StatusInternalServerError)

	traceID, _ := ctx.Get(constants.TRACE_ID)

	return IErrorResponse{
		Message:      "Oops! Something went wrong.",
		ErrorCode:    errorCode,
		ErrorTitle:   ginErr.Error(),
		ErrorMessage: ginErr.Error(),
		TraceId:      traceID.(string),
	}
}

func NewError(ctx *gin.Context, err error, errorCode string) IErrorResponse {
	ctx.Status(http.StatusInternalServerError)

	traceID, _ := ctx.Get(constants.TRACE_ID)

	return IErrorResponse{
		Message:      "Oops! Something went wrong.",
		ErrorCode:    errorCode,
		ErrorTitle:   "Internal Server Error",
		ErrorMessage: err.Error(),
		TraceId:      traceID.(string),
	}
}
