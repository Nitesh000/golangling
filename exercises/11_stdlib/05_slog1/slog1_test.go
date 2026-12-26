package slog1

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func lines(t *testing.T, buf *bytes.Buffer) []map[string]any {
	t.Helper()
	var out []map[string]any
	for l := range strings.Lines(buf.String()) {
		m := map[string]any{}
		if err := json.Unmarshal([]byte(l), &m); err != nil {
			t.Fatalf("not JSON: %s", l)
		}
		out = append(out, m)
	}
	return out
}

func TestLogger(t *testing.T) {
	var buf bytes.Buffer
	l := NewLogger(&buf, slog.LevelInfo, "shop")
	l.Debug("noise")
	l.Info("login", "user", "ada", "password", "hunter2")
	got := lines(t, &buf)
	if len(got) != 1 {
		t.Fatalf("%d lines logged, want 1 (debug messages are below the level)", len(got))
	}
	if got[0]["service"] != "shop" || got[0]["user"] != "ada" {
		t.Errorf("line = %v, want service=shop and user=ada", got[0])
	}
	if got[0]["password"] != "[hidden]" {
		t.Errorf("password = %v, want [hidden]", got[0]["password"])
	}
}

func TestLogPayment(t *testing.T) {
	var buf bytes.Buffer
	l := NewLogger(&buf, slog.LevelInfo, "shop")
	LogPayment(l, 7, 1250)
	LogPayment(l, 8, -100)
	got := lines(t, &buf)
	if len(got) != 2 {
		t.Fatalf("%d lines logged, want 2", len(got))
	}
	if g := got[0]; g["msg"] != "payment" || g["level"] != "INFO" || g["id"] != 7.0 || g["cents"] != 1250.0 {
		t.Errorf("first line = %v", g)
	}
	if g := got[1]; g["msg"] != "refund" || g["level"] != "WARN" || g["cents"] != -100.0 {
		t.Errorf("second line = %v", g)
	}
}
