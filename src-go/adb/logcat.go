package adb

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
)

// LogEntry represents a single logcat entry.
type LogEntry struct {
	Timestamp string `json:"timestamp"`
	PID       int    `json:"pid"`
	TID       int    `json:"tid"`
	Level     string `json:"level"`
	Tag       string `json:"tag"`
	Message   string `json:"message"`
}

// LogcatFilter defines optional filters when reading logs.
type LogcatFilter struct {
	Package string // not used in adb call, filtered in Go
	Tag     string // filter by tag
	Level   string // minimum level (V/D/I/W/E/F/A)
}

// Config holds ADB configuration.
type Config struct {
	Path string // explicit ADB path; if empty, auto-detected
}

// AdbPath returns the resolved ADB path (explicit or auto-detected).
// Caches the result after first resolution.
var adbPathCache string

var userConfig Config

// SetConfig applies user-provided configuration.
// If Path is empty, auto-detection is used.
func SetConfig(cfg Config) {
	userConfig = cfg
	adbPathCache = "" // invalidate cache
}

// resolveAdbPath returns the ADB path to use.
func resolveAdbPath() (string, error) {
	if userConfig.Path != "" {
		return userConfig.Path, nil
	}

	// Try PATH first
	if path, err := exec.LookPath("adb"); err == nil {
		return path, nil
	}

	// Search common locations
	home, _ := os.UserHomeDir()
	var candidates []string

	switch runtime.GOOS {
	case "darwin":
		candidates = []string{
			filepath.Join(home, "Library/Android/sdk/platform-tools/adb"),
			"/usr/local/android-sdk/platform-tools/adb",
			"/opt/android-sdk/platform-tools/adb",
		}
	case "linux":
		candidates = []string{
			filepath.Join(home, "Android/Sdk/platform-tools/adb"),
			"/usr/local/android-sdk/platform-tools/adb",
			"/opt/android-sdk/platform-tools/adb",
			"/usr/lib/android-sdk/platform-tools/adb",
		}
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		candidates = []string{
			filepath.Join(localAppData, "Android/Sdk/platform-tools/adb.exe"),
			filepath.Join(localAppData, "Android/Sdk cmdline-tools/latest/platform-tools/adb.exe"),
			"C:\\Users\\"+home+"\\AppData\\Local\\Android\\Sdk\\platform-tools\\adb.exe",
		}
	}

	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path, nil
		}
	}

	return "", &AdbNotFoundError{}
}

// AdbNotFoundError indicates ADB could not be located.
type AdbNotFoundError struct{}

func (e *AdbNotFoundError) Error() string {
	return "adb not found: not in PATH and not in common SDK locations"
}

// threadtimeRegex parses lines in threadtime format.
var threadtimeRegex = regexp.MustCompile(
	`^(\d{2}-\d{2}\s+\d{2}:\d{2}:\d{2}\.\d{3})\s+(\d+)\s+(\d+)\s+([VDIWEFA])\s+([^:]+):\s*(.*)$`,
)

// ReadLogs executes `adb logcat -v threadtime -d` and returns parsed entries.
func ReadLogs(filter LogcatFilter, limit int) ([]LogEntry, error) {
	path, err := resolveAdbPath()
	if err != nil {
		return nil, err
	}

	cmd := exec.Command(path, "logcat", "-v", "threadtime", "-d")
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}

	return parseLogcatOutput(out.String(), filter, limit), nil
}

// StreamLogs returns a fixed batch of recent log entries.
func StreamLogs(filter LogcatFilter, batchSize int) ([]LogEntry, error) {
	return ReadLogs(filter, batchSize)
}

// ClearLogs executes `adb logcat -c` to clear the log buffer.
func ClearLogs() error {
	path, err := resolveAdbPath()
	if err != nil {
		return err
	}
	cmd := exec.Command(path, "logcat", "-c")
	return cmd.Run()
}

// SetLogLevel sets the minimum log level for a given tag using setprop.
func SetLogLevel(level string, tag string) error {
	path, err := resolveAdbPath()
	if err != nil {
		return err
	}
	prop := "log.tag." + tag
	cmd := exec.Command(path, "shell", "setprop", prop, level)
	return cmd.Run()
}

// parseLogcatOutput parses raw logcat output and applies filters.
func parseLogcatOutput(output string, filter LogcatFilter, limit int) []LogEntry {
	scanner := bufio.NewScanner(bytes.NewReader([]byte(output)))
	var entries []LogEntry

	minLevel := levelToInt(filter.Level)

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			continue
		}

		matches := threadtimeRegex.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		timestamp := matches[1]
		pid, _ := strconv.Atoi(matches[2])
		tid, _ := strconv.Atoi(matches[3])
		lvl := matches[4]
		tag := strings.TrimSpace(matches[5])
		msg := matches[6]

		if minLevel > 0 && levelToInt(lvl) < minLevel {
			continue
		}
		if filter.Tag != "" && strings.TrimSpace(tag) != filter.Tag {
			continue
		}

		entries = append(entries, LogEntry{
			Timestamp: timestamp,
			PID:       pid,
			TID:       tid,
			Level:     lvl,
			Tag:       tag,
			Message:   msg,
		})

		if limit > 0 && len(entries) >= limit {
			break
		}
	}

	return entries
}

// levelToInt converts a single-char level to numeric priority.
func levelToInt(level string) int {
	switch level {
	case "V":
		return 1
	case "D":
		return 2
	case "I":
		return 3
	case "W":
		return 4
	case "E":
		return 5
	case "F":
		return 6
	case "A":
		return 7
	default:
		return 0
	}
}
