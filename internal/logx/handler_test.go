package logx

import (
	"errors"
	"log/slog"
	"testing"
	"time"
)

func TestRecordToEntryConvertsErrorDetailToString(t *testing.T) {
	record := slog.NewRecord(time.Now(), slog.LevelError, "操作失败", 0)
	record.AddAttrs(slog.Any("err", errors.New("连接源盘超时")))
	entry := recordToEntry(record, nil, nil)
	got, ok := entry.Details["err"].(string)
	if !ok || got != "连接源盘超时" {
		t.Fatalf("日志错误详情应为可读文本：%#v", entry.Details["err"])
	}
}

func TestRecordToEntryKeepsStructuredAnyDetail(t *testing.T) {
	meta := map[string]any{"season": 1}
	record := slog.NewRecord(time.Now(), slog.LevelInfo, "操作完成", 0)
	record.AddAttrs(slog.Any("meta", meta))
	entry := recordToEntry(record, nil, nil)
	got, ok := entry.Details["meta"].(map[string]any)
	if !ok || got["season"] != 1 {
		t.Fatalf("非 error 的结构化字段不应被改写：%#v", entry.Details["meta"])
	}
}
