package dto

import (
	"time"

	ilogging "github.com/R1yAA/ilogging"
	"github.com/R1yAA/ilogging/constants"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type LogstashData map[string]interface{}

func UpdateLogstashData(ctx *gin.Context, key string, value interface{}) {
	val, ok := ctx.Get(constants.LOGSTASH_DATA)
	logstashData, _ := val.(LogstashData)

	if !ok {
		logstashData = make(LogstashData)
		val, _ := ctx.Get(constants.TRACE_ID)
		logstashData[constants.TRACE_ID] = val.(string)
		ctx.Set(constants.LOGSTASH_DATA, logstashData)
	}

	logstashData[key] = value
}

func AppendLogstashToLogFile(logstashData LogstashData) {
	logstashData[constants.END_TIME] = time.Now()

	if len(logstashData) == 0 {
		return
	}

	startTime, ok := logstashData[constants.START_TIME].(time.Time)
	if ok {
		logstashData[constants.TIME_TAKEN] = time.Since(startTime).Milliseconds()
	}

	if logstashData[constants.ERROR_MESSAGE] != nil {
		ilogging.Ilogger.Error("logstash", zap.Any("data", logstashData))
	} else {
		ilogging.Ilogger.Info("logstash", zap.Any("data", logstashData))
	}
}
