package domain

import (
	"testing"
	"time"
)

func TestParseRetentionDuration(t *testing.T) {
	tests := []struct {
		input   string
		want    time.Duration
		wantErr bool
	}{
		{"30d", 30 * 24 * time.Hour, false},
		{"720h", 720 * time.Hour, false},
		{"48h30m", 48*time.Hour + 30*time.Minute, false},
		{"0d", 0, true},
		{"-5d", 0, true},
		{"abc", 0, true},
		{"", 0, true},
	}
	for _, test := range tests {
		got, err := ParseRetentionDuration(test.input)
		if (err != nil) != test.wantErr {
			t.Fatalf("ParseRetentionDuration(%q) error = %v, wantErr %v", test.input, err, test.wantErr)
		}
		if !test.wantErr && got != test.want {
			t.Fatalf("ParseRetentionDuration(%q) = %v, want %v", test.input, got, test.want)
		}
	}
}

func TestFormatRetentionDuration(t *testing.T) {
	if got := FormatRetentionDuration(48 * time.Hour); got != "2d" {
		t.Fatalf("FormatRetentionDuration(48h) = %q, want 2d", got)
	}
	if got := FormatRetentionDuration(30 * time.Hour); got != "30h0m0s" {
		t.Fatalf("FormatRetentionDuration(30h) = %q, want 30h0m0s", got)
	}
}
