package logger

import (
	"log"
	"os"

	"go.uber.org/zap"
)

var Log *zap.Logger

func Init(level string) {
	var err error
	if level == "debug" {
		Log, err = zap.NewDevelopment()
	} else {
		Log, err = zap.NewProduction()
	}
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
}

func Info(msg string) {
	if Log != nil {
		Log.Info(msg)
	}
}

func Fatal(msg string) {
	if Log != nil {
		Log.Fatal(msg)
	} else {
		os.Exit(1)
	}
}
