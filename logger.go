// Copyright 2015 Nevio Vesic
// Please check out LICENSE file for more information about what you CAN and what you CANNOT do!
// Basically in short this is a free software for you to do whatever you want to do BUT copyright must be included!
// I didn't write all of this code so you could say it's yours.
// MIT License

package goesl

import (
	"os"

	"github.com/sirupsen/logrus"
)

var (
	// Logger exposes the underlying logrus logger for direct configuration
	// Use Logger.SetLevel(logrus.DebugLevel), Logger.SetFormatter(), etc.
	Logger = logrus.New()
)

// Convenience functions for backward compatibility
func Debug(message string, args ...interface{}) {
	Logger.Debugf(message, args...)
}

func Error(message string, args ...interface{}) {
	Logger.Errorf(message, args...)
}

func Notice(message string, args ...interface{}) {
	Logger.Infof(message, args...)
}

func Info(message string, args ...interface{}) {
	Logger.Infof(message, args...)
}

func Warning(message string, args ...interface{}) {
	Logger.Warnf(message, args...)
}

func Warn(message string, args ...interface{}) {
	Logger.Warnf(message, args...)
}

func Fatal(message string, args ...interface{}) {
	Logger.Fatalf(message, args...)
}

func Panic(message string, args ...interface{}) {
	Logger.Panicf(message, args...)
}

func Trace(message string, args ...interface{}) {
	Logger.Tracef(message, args...)
}

func init() {
	// Set default configuration
	Logger.SetOutput(os.Stderr)
	Logger.SetLevel(logrus.InfoLevel)
	Logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "15:04:05.000",
	})

	// Check for environment variable to set log level
	if level := os.Getenv("GOESL_LOG_LEVEL"); level != "" {
		if logLevel, err := logrus.ParseLevel(level); err == nil {
			Logger.SetLevel(logLevel)
		} else {
			Logger.Warnf("Invalid log level '%s', defaulting to info: %v", level, err)
		}
	}

	// Check for environment variable to set log format
	if format := os.Getenv("GOESL_LOG_FORMAT"); format != "" {
		switch format {
		case "json":
			Logger.SetFormatter(&logrus.JSONFormatter{})
		case "text":
			Logger.SetFormatter(&logrus.TextFormatter{
				FullTimestamp:   true,
				TimestampFormat: "15:04:05.000",
			})
		}
	}
}
