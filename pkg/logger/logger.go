package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

// NewLogger creates and configures a new logrus logger.
func NewLogger() *logrus.Logger {
	log := logrus.New()
	log.SetOutput(os.Stdout)
	log.SetFormatter(&logrus.JSONFormatter{})
	log.SetLevel(logrus.InfoLevel)
	return log
}
