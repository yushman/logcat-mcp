package adb

import (
	"reflect"
	"testing"
)

const goldenLogcatOutput = `04-27 10:30:15.123  1234  5678 D MyTag: Debug message one
04-27 10:30:16.456  1234  5678 I MyTag: Info message two
04-27 10:30:17.789  1234  5678 W MyTag: Warning message three
04-27 10:30:18.012  1234  5678 E MyTag: Error message four
04-27 10:30:19.345  1234  5678 D OtherTag: Different tag
04-27 10:30:20.678  1234  5678 V MyTag: Verbose message five
04-27 10:30:21.901  1234  5678 F MyTag: Fatal message six
`

func TestParseLogcatOutput(t *testing.T) {
	entries := parseLogcatOutput(goldenLogcatOutput, LogcatFilter{}, 0)

	if len(entries) != 7 {
		t.Errorf("expected 7 entries, got %d", len(entries))
	}

	// First entry
	if entries[0].Timestamp != "04-27 10:30:15.123" {
		t.Errorf("unexpected timestamp: %s", entries[0].Timestamp)
	}
	if entries[0].PID != 1234 {
		t.Errorf("unexpected pid: %d", entries[0].PID)
	}
	if entries[0].TID != 5678 {
		t.Errorf("unexpected tid: %d", entries[0].TID)
	}
	if entries[0].Level != "D" {
		t.Errorf("unexpected level: %s", entries[0].Level)
	}
	if entries[0].Tag != "MyTag" {
		t.Errorf("unexpected tag: %s", entries[0].Tag)
	}
	if entries[0].Message != "Debug message one" {
		t.Errorf("unexpected message: %s", entries[0].Message)
	}
}

func TestLevelToInt(t *testing.T) {
	tests := []struct {
		level  string
		expect int
	}{
		{"V", 1},
		{"D", 2},
		{"I", 3},
		{"W", 4},
		{"E", 5},
		{"F", 6},
		{"A", 7},
		{"X", 0},
	}

	for _, tc := range tests {
		if got := levelToInt(tc.level); got != tc.expect {
			t.Errorf("levelToInt(%s) = %d, want %d", tc.level, got, tc.expect)
		}
	}
}

func TestLevelFiltering(t *testing.T) {
	entries := parseLogcatOutput(goldenLogcatOutput, LogcatFilter{Level: "I"}, 0)

	// Should include I, W, E, F but not V, D
	if len(entries) != 4 {
		t.Errorf("expected 4 entries (I/W/E/F), got %d", len(entries))
	}
	for _, e := range entries {
		if levelToInt(e.Level) < levelToInt("I") {
			t.Errorf("entry with level %s should have been filtered out", e.Level)
		}
	}
}

func TestTagFiltering(t *testing.T) {
	entries := parseLogcatOutput(goldenLogcatOutput, LogcatFilter{Tag: "MyTag"}, 0)

	if len(entries) != 6 {
		t.Errorf("expected 6 entries with tag MyTag, got %d", len(entries))
	}
	for _, e := range entries {
		if e.Tag != "MyTag" {
			t.Errorf("unexpected tag: %s", e.Tag)
		}
	}
}

func TestLimitTruncation(t *testing.T) {
	entries := parseLogcatOutput(goldenLogcatOutput, LogcatFilter{}, 3)

	if len(entries) != 3 {
		t.Errorf("expected 3 entries, got %d", len(entries))
	}
}

func TestLogEntryFields(t *testing.T) {
	entries := parseLogcatOutput(goldenLogcatOutput, LogcatFilter{}, 1)

	if len(entries) != 1 {
		t.Fatal("expected 1 entry")
	}

	e := entries[0]
	if e.Timestamp == "" || e.PID == 0 || e.TID == 0 || e.Level == "" || e.Tag == "" || e.Message == "" {
		t.Errorf("LogEntry has empty fields: %+v", e)
	}
}

func TestEmptyOutput(t *testing.T) {
	entries := parseLogcatOutput("", LogcatFilter{}, 0)
	if len(entries) != 0 {
		t.Errorf("expected 0 entries, got %d", len(entries))
	}
}

func TestUnparseableLinesSkipped(t *testing.T) {
	mixed := "not a logcat line\n04-27 10:30:15.123  1234  5678 D MyTag: valid line\n"
	entries := parseLogcatOutput(mixed, LogcatFilter{}, 0)

	if len(entries) != 1 {
		t.Errorf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Message != "valid line" {
		t.Errorf("unexpected message: %s", entries[0].Message)
	}
}

func TestLogEntryStruct(t *testing.T) {
	e := LogEntry{
		Timestamp: "04-27 10:30:15.123",
		PID:       1234,
		TID:       5678,
		Level:     "D",
		Tag:       "MyTag",
		Message:   "Test",
	}

	if e.Timestamp != "04-27 10:30:15.123" {
		t.Errorf("unexpected timestamp: %s", e.Timestamp)
	}
	if !reflect.DeepEqual(e, LogEntry{Timestamp: "04-27 10:30:15.123", PID: 1234, TID: 5678, Level: "D", Tag: "MyTag", Message: "Test"}) {
		t.Errorf("LogEntry mismatch")
	}
}
