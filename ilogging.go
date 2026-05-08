package ilogging

import (
	"log"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Ilogger *zap.Logger

func CreateLogger(logPath string) {
	hostName, hostErr := os.Hostname()
	if hostErr != nil {
		log.Fatal("Unable to find host name")
	}

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "date",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	logFolder := logPath + "i360/logstash/"
	logFile := logFolder + hostName + "_logstash.log"

	if err := os.MkdirAll(logFolder, os.ModePerm); err != nil {
		log.Fatal("Failed to create log directory", err)
	}

	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal("Failed to create log file", err)
	}
	file.Close()

	logger := &lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    100,
		MaxBackups: 100,
		MaxAge:     30,
		Compress:   true,
	}

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		zapcore.AddSync(logger),
		zapcore.InfoLevel,
	)

	Ilogger = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
	Ilogger.Info("App Logger initialization done for", zap.String("hostname", hostName))
}
