package logger

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/rs/zerolog"
)

func TestParseLevel(t *testing.T) {
	cases := map[string]zerolog.Level{"debug": zerolog.DebugLevel, "WARN": zerolog.WarnLevel, "warning": zerolog.WarnLevel, " error ": zerolog.ErrorLevel, "info": zerolog.InfoLevel, "": zerolog.InfoLevel, "bogus": zerolog.InfoLevel}
	for in, want := range cases {
		if got := ParseLevel(in); got != want {
			t.Errorf("ParseLevel(%q) = %v, want %v", in, got, want)
		}
	}
}

// Regression: the old logger forced the global level to info, so debug never printed.
func TestDebugLevelIsHonoured(t *testing.T) {
	var buf bytes.Buffer
	NewWithWriter(&buf, "debug").Debug("hello %s", "world")
	if !strings.Contains(buf.String(), "hello world") {
		t.Fatalf("debug line missing: %q", buf.String())
	}
}

func TestLevelFilters(t *testing.T) {
	var buf bytes.Buffer
	l := NewWithWriter(&buf, "warn")
	l.Info("hidden")
	l.Warn("shown")
	if strings.Contains(buf.String(), "hidden") || !strings.Contains(buf.String(), "shown") {
		t.Fatalf("unexpected output: %q", buf.String())
	}
}

func TestErrorFieldsAndCaller(t *testing.T) {
	var buf bytes.Buffer
	NewWithWriter(&buf, "info").Error("boom", errors.New("cause"))
	var line map[string]any
	if err := json.Unmarshal(buf.Bytes(), &line); err != nil {
		t.Fatal(err)
	}
	if line["error"] != "cause" || line["message"] != "boom" || line["level"] != "error" {
		t.Fatalf("unexpected fields: %v", line)
	}
	if c, _ := line["caller"].(string); !strings.Contains(c, "logger_test.go") {
		t.Fatalf("caller should point at the call site, got %q", c)
	}
}

func TestNoFormatWithoutArgs(t *testing.T) {
	var buf bytes.Buffer
	NewWithWriter(&buf, "info").Info("100% literal")
	if !strings.Contains(buf.String(), "100% literal") {
		t.Fatalf("message mangled: %q", buf.String())
	}
}
