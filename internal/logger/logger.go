package logger

import (
	"log"
	"os"
	"sync"
	"time"

	"github.com/umanit/toggl-redmine/internal/app"
	"github.com/wailsapp/wails/v2/pkg/logger"
)

const timestampLayout = "2006-01-02 15:04:05.000"

// timestampedFileLogger écrit dans un fichier en préfixant chaque message par la date et l'heure.
// Le logger fichier de Wails n'horodate pas ses messages, d'où cette implémentation dédiée.
type timestampedFileLogger struct {
	filename string
	mu       sync.Mutex
}

func Create() logger.Logger {
	return &timestampedFileLogger{filename: app.GetLogsPath()}
}

func (l *timestampedFileLogger) write(line string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	f, err := os.OpenFile(l.filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	if _, err := f.WriteString(line); err != nil {
		log.Fatal(err)
	}
}

func (l *timestampedFileLogger) log(level, message string) {
	l.write(time.Now().Format(timestampLayout) + " | " + level + " | " + message + "\n")
}

func (l *timestampedFileLogger) Print(message string) {
	l.write(time.Now().Format(timestampLayout) + " | " + message)
}

func (l *timestampedFileLogger) Trace(message string)   { l.log("TRACE", message) }
func (l *timestampedFileLogger) Debug(message string)   { l.log("DEBUG", message) }
func (l *timestampedFileLogger) Info(message string)    { l.log("INFO ", message) }
func (l *timestampedFileLogger) Warning(message string) { l.log("WARN ", message) }
func (l *timestampedFileLogger) Error(message string)   { l.log("ERROR", message) }

func (l *timestampedFileLogger) Fatal(message string) {
	l.log("FATAL", message)
	os.Exit(1)
}
