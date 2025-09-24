package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

func LoadLogger() *logrus.Logger {
	log := logrus.New()
	logrus.SetFormatter(&logrus.JSONFormatter{})
	log.SetLevel(logrus.InfoLevel)
	//log.SetLevel(logrus.DebugLevel)

	log.SetOutput(os.Stdout)

	return log
}
