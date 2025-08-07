/**
 * @file: logger.go
 * @description: Настройка структурированного логирования
 * @dependencies: logrus, config
 * @created: 2024-01-15
 */

package logger

import (
	"io"
	"os"

	"github.com/sirupsen/logrus"

	"github.com/proxytracker/app/internal/config"
)

// NewLogger создает новый экземпляр логгера
func NewLogger(cfg *config.LoggingConfig) (*logrus.Logger, error) {
	logger := logrus.New()

	// Устанавливаем уровень логирования
	level, err := logrus.ParseLevel(cfg.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// Устанавливаем JSON формат для структурированного логирования
	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
	})

	// Настраиваем вывод в файл и консоль
	var writers []io.Writer

	// Всегда выводим в stdout
	writers = append(writers, os.Stdout)

	// Если указан путь к файлу, добавляем файловый вывод
	if cfg.FilePath != "" {
		file, err := os.OpenFile(cfg.FilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			// Если не можем открыть файл, логируем ошибку но продолжаем работу
			logger.WithError(err).Warn("Failed to open log file, using stdout only")
		} else {
			writers = append(writers, file)
		}
	}

	// Устанавливаем MultiWriter для записи в несколько выводов
	if len(writers) > 1 {
		logger.SetOutput(io.MultiWriter(writers...))
	} else {
		logger.SetOutput(writers[0])
	}

	// Добавляем базовые поля ко всем логам
	logger = logger.WithFields(logrus.Fields{
		"service": "proxytracker",
		"version": "1.0.0",
	}).Logger

	return logger, nil
}
