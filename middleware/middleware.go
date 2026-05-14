package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/R1yAA/ilogging/constants"
	"github.com/R1yAA/ilogging/error"
	"github.com/R1yAA/ilogging/logstash"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	errors2 "github.com/pkg/errors"

	utils "github.com/R1yAA/ilogging/utils"
)

func LogstashHandler(ctx *gin.Context) {
	ctx.Set(constants.TRACE_ID, uuid.NewString())
	logstash.UpdateLogstashData(ctx, "uri", utils.GetBasePath(ctx))
	logstash.UpdateLogstashData(ctx, constants.START_TIME, time.Now())

	ctx.Next()

	ctx.Writer.Status()
	logstash.UpdateLogstashData(ctx, "statusCode", ctx.Writer.Status())

	val, ok := ctx.Get(constants.LOGSTASH_DATA)
	originalData, _ := val.(logstash.LogstashData)

	logstashData := make(logstash.LogstashData, len(originalData))
	for k, v := range originalData {
		logstashData[k] = v
	}

	val, ok = ctx.Get(constants.INTERNAL_STATUS_CODE)
	internalStatusCode, _ := val.(string)
	if ok {
		logstashData[constants.INTERNAL_STATUS_CODE] = internalStatusCode
	}

	val, ok = ctx.Get(constants.PANIC)
	if ok {
		logstashData[constants.PANIC] = true
	}

	go func(data map[string]interface{}) {
		logstash.AppendLogstashToLogFile(data)
	}(logstashData)
}

func ErrorAndTraceIdHandler(ctx *gin.Context) {
	ctx.Next()

	val, ok := ctx.Get(constants.INTERNAL_STATUS_CODE)
	internalStatusCode, _ := val.(string)
	if !ok || internalStatusCode == "" {
		internalStatusCode = "NA"
	}

	if panicVal, exists := ctx.Get(constants.PANIC); exists && panicVal != nil {
		var panicErr error
		switch v := panicVal.(type) {
		case error:
			panicErr = v
		case string:
			panicErr = errors.New(v)
		default:
			panicErr = fmt.Errorf("%v", v)
		}

		logstash.UpdateLogstashData(ctx, constants.ERROR_MESSAGE, panicErr.Error())
		logstash.UpdateLogstashData(ctx, "stackTrace", fmt.Sprintf("%+v", panicErr))
		ctx.JSON(http.StatusInternalServerError, ierror.NewError(ctx, panicErr, internalStatusCode))
		return
	}

	if ctx.Errors != nil {
		lastErr := ctx.Errors.Last().Err

		var ginErr *gin.Error
		if errors.As(lastErr, &ginErr) {
			logstash.UpdateLogstashData(ctx, constants.ERROR_MESSAGE, ginErr.Error())
			logstash.UpdateLogstashData(ctx, "stackTrace", errors2.WithStack(lastErr))
			ctx.JSON(http.StatusInternalServerError, ierror.NewGinError(ginErr, ctx, internalStatusCode))
		} else {
			logstash.UpdateLogstashData(ctx, constants.ERROR_MESSAGE, lastErr.Error())
			logstash.UpdateLogstashData(ctx, "stackTrace", errors2.WithStack(lastErr))
			ctx.JSON(http.StatusInternalServerError, ierror.NewError(ctx, lastErr, internalStatusCode))
		}
	}
}

func PanicRecoveryHandler(ctx *gin.Context) {
	defer func() {
		if r := recover(); r != nil {
			ctx.Set(constants.PANIC, r)
			ctx.Next()
		}
	}()
	ctx.Next()
}
