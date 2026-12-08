package main

import (
	"log/slog"
	"testing"
)

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		input   string
		want    slog.Level
		wantErr bool
	}{
		{input: "debug", want: slog.LevelDebug},
		{input: "info", want: slog.LevelInfo},
		{input: "warn", want: slog.LevelWarn},
		{input: "error", want: slog.LevelError},
		{input: "DeBuG", want: slog.LevelDebug},
		{input: "INFO", want: slog.LevelInfo},
		{input: "warning", wantErr: true},
		{input: "info+1", wantErr: true},
		{input: "", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			got, err := parseLogLevel(test.input)
			if test.wantErr {
				if err == nil {
					t.Fatalf("parseLogLevel(%q) accepted an invalid level", test.input)
				}
				return
			}
			if err != nil || got != test.want {
				t.Fatalf("parseLogLevel(%q) = (%v, %v), want (%v, nil)", test.input, got, err, test.want)
			}
		})
	}
}
