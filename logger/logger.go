package logger

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	FileName     = "bloom-root.log"
	backupSuffix = ".1"
	maxFileSize  = 5 * 1024 * 1024
)

const (
	InfoEmoji    = "ℹ️"
	SuccessEmoji = "✅"
	WarningEmoji = "⚠️"
	ErrorEmoji   = "❌"
)

type Logger struct {
	mu      sync.Mutex
	file    *os.File
	path    string
	size    int64
	hashKey []byte
}

var defaultLogger = &Logger{}

func Init(storagePath string, hashKey []byte) error {
	if storagePath == "" {
		return errors.New("storage path is empty")
	}

	key := append([]byte(nil), hashKey...)

	if err := os.MkdirAll(storagePath, 0o700); err != nil {
		return err
	}

	path := filepath.Join(storagePath, FileName)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}

	var size int64
	if info, err := file.Stat(); err == nil {
		size = info.Size()
	}
	if size > maxFileSize {
		if err := file.Truncate(0); err == nil {
			size = 0
			_ = os.Remove(path + backupSuffix)
		}
	}

	defaultLogger.mu.Lock()
	previous := defaultLogger.file
	defaultLogger.file = file
	defaultLogger.path = path
	defaultLogger.size = size
	defaultLogger.hashKey = key
	defaultLogger.mu.Unlock()

	if previous != nil {
		_ = previous.Close()
	}

	Info("logger", "logging initialized", "file", FileName)

	return nil
}

func Close() error {
	defaultLogger.mu.Lock()
	defer defaultLogger.mu.Unlock()

	if defaultLogger.file == nil {
		return nil
	}

	line := defaultLogger.formatLine(SuccessEmoji, "logger", "logging stopped")
	_, _ = defaultLogger.file.WriteString(line)

	err := defaultLogger.file.Close()
	defaultLogger.file = nil
	defaultLogger.size = 0

	return err
}

func Info(component, message string, fields ...any) {
	defaultLogger.write(InfoEmoji, component, message, fields...)
}

func Success(component, message string, fields ...any) {
	defaultLogger.write(SuccessEmoji, component, message, fields...)
}

func Warn(component, message string, fields ...any) {
	defaultLogger.write(WarningEmoji, component, message, fields...)
}

func Error(component, message string, fields ...any) {
	defaultLogger.write(ErrorEmoji, component, message, fields...)
}

func (l *Logger) write(emoji, component, message string, fields ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.file == nil {
		return
	}

	line := l.formatLine(emoji, component, message, fields...)

	if l.size+int64(len(line)) > maxFileSize {
		l.rotateLocked()
		if l.file == nil {
			return
		}
	}

	n, _ := l.file.WriteString(line)
	l.size += int64(n)
}

func (l *Logger) rotateLocked() {
	if l.file == nil || l.path == "" {
		return
	}

	_ = l.file.Close()
	l.file = nil
	l.size = 0

	_ = os.Remove(l.path + backupSuffix)
	_ = os.Rename(l.path, l.path+backupSuffix)

	file, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}

	if info, err := file.Stat(); err == nil {
		l.size = info.Size()
	}
	l.file = file
}

func Clear() error {
	defaultLogger.mu.Lock()
	defer defaultLogger.mu.Unlock()

	if defaultLogger.path == "" {
		return nil
	}

	if defaultLogger.file != nil {
		_ = defaultLogger.file.Close()
		defaultLogger.file = nil
	}
	defaultLogger.size = 0

	var errs []error
	if err := os.Remove(defaultLogger.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		errs = append(errs, err)
	}
	if err := os.Remove(defaultLogger.path + backupSuffix); err != nil && !errors.Is(err, os.ErrNotExist) {
		errs = append(errs, err)
	}

	file, err := os.OpenFile(defaultLogger.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		errs = append(errs, err)
	} else {
		defaultLogger.file = file
	}

	return errors.Join(errs...)
}

func (l *Logger) formatLine(emoji, component, message string, fields ...any) string {
	var builder strings.Builder

	builder.WriteString(time.Now().UTC().Format("2006-01-02T15:04:05.000Z"))
	builder.WriteString(" ")
	builder.WriteString(emoji)
	builder.WriteString(" [")
	builder.WriteString(sanitize(component))
	builder.WriteString("] ")
	builder.WriteString(sanitize(message))

	for i := 0; i+1 < len(fields); i += 2 {
		key := sanitize(fmt.Sprint(fields[i]))
		value := fields[i+1]
		builder.WriteString(" ")
		builder.WriteString(key)
		builder.WriteString("=")
		if hashedField(key) {
			builder.WriteString(l.hashValue(fmt.Sprint(value)))
		} else {
			builder.WriteString(formatValue(value))
		}
	}

	builder.WriteString("\n")

	return builder.String()
}

func (l *Logger) hashValue(value string) string {
	if value == "" || value == "<nil>" {
		return value
	}
	if len(l.hashKey) == 0 {
		return "***"
	}

	mac := hmac.New(sha256.New, l.hashKey)
	mac.Write([]byte(value))

	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil)[:6])
}

func hashedField(key string) bool {
	key = strings.ToLower(key)
	return key == "id" || key == "fingerprint" || strings.HasSuffix(key, "_id")
}

func formatValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return "<nil>"
	case string:
		return sanitize(typed)
	case []byte:
		return fmt.Sprintf("<%d bytes>", len(typed))
	case error:
		return sanitize(typed.Error())
	case time.Time:
		return typed.UTC().Format(time.RFC3339Nano)
	case time.Duration:
		return typed.String()
	case bool:
		return fmt.Sprint(typed)
	case int, int8, int16, int32, int64:
		return fmt.Sprint(typed)
	case uint, uint8, uint16, uint32, uint64:
		return fmt.Sprint(typed)
	case float32, float64:
		return fmt.Sprint(typed)
	default:
		return sanitize(fmt.Sprint(typed))
	}
}

func sanitize(value string) string {
	value = strings.ReplaceAll(value, "\n", "\\n")
	value = strings.ReplaceAll(value, "\r", "\\r")

	if index := strings.IndexByte(value, '?'); index >= 0 {
		end := len(value)
		if space := strings.IndexAny(value[index:], " \t"); space >= 0 {
			end = index + space
		}
		value = value[:index] + "?[redacted]" + value[end:]
	}

	value = redact(value, "token")
	value = redact(value, "recovery_key")
	value = redact(value, "signature")
	value = redact(value, "authorization")
	value = redact(value, "password")

	if len(value) > 256 {
		value = value[:256] + "..."
	}

	return value
}

func redact(value, key string) string {
	lowerValue := strings.ToLower(value)
	lowerKey := strings.ToLower(key)
	searchFrom := 0

	for {
		index := strings.Index(lowerValue[searchFrom:], lowerKey+"=")
		if index < 0 {
			return value
		}
		index += searchFrom

		start := index + len(key) + 1
		end := start
		for end < len(value) && value[end] != ' ' && value[end] != '\t' && value[end] != '&' && value[end] != ',' {
			end++
		}

		value = value[:start] + "***" + value[end:]
		lowerValue = strings.ToLower(value)
		searchFrom = start + 3
	}
}
