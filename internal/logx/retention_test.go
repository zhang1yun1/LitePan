package logx

import (
	"testing"
	"time"
)

func TestLogRetentionThresholdUsesLocalCalendarDay(t *testing.T) {
	loc := time.FixedZone("CST", 8*3600)
	now := time.Date(2026, 12, 22, 9, 30, 0, 0, loc)
	if got, want := logRetentionThreshold(now, 1), time.Date(2026, 12, 22, 0, 0, 0, 0, loc); !got.Equal(want) {
		t.Fatalf("保留 1 天的截止点 = %v，期望本地零点 %v", got, want)
	}
	if got, want := logRetentionThreshold(now, 3), time.Date(2026, 12, 20, 0, 0, 0, 0, loc); !got.Equal(want) {
		t.Fatalf("保留 3 天的截止点 = %v，期望本地零点 %v", got, want)
	}
}
