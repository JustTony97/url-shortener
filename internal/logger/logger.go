// Package logger инициализирует и предоставляет глобальный логгер приложения.
package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

// Log является глобальным экземпляром логгера.
var Log *logrus.Logger

// InitLogger настраивает глобальный логгер для вывода в stdout на уровне InfoLevel.
func InitLogger() {
	Log = logrus.New()
	Log.SetOutput(os.Stdout)
	Log.SetLevel(logrus.InfoLevel)
}
