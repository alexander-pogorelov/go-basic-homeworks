// Package logger содержит интерфейс логгера и его реализацию.
package logger

import (
	"fmt"

	"github.com/alexander-pogorelov/go-basic-homeworks/internal/model"
)

// Logger — приёмник событий.
type Logger interface {
	Log(event model.Event)
}

// StdLogger — простая реализация Logger: печатает событие в stdout.
type StdLogger struct{}

// Log выводит событие.
func (StdLogger) Log(event model.Event) {
	fmt.Println(event)
}
