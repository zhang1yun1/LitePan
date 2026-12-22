//go:build fuse

package fuse

import (
	"context"
	"syscall"
	"testing"

	"litepan/internal/domain"
)

func TestNormalizeChildNameKeepsTrailingSpace(t *testing.T) {
	got, errno := normalizeChildName("电影 ")
	if errno != 0 || got != "电影 " {
		t.Fatalf("文件名应保留尾空格：%q errno=%v", got, errno)
	}
	if _, errno := normalizeChildName(" \t"); errno != syscall.EINVAL {
		t.Fatalf("空白文件名仍应拒绝，得到 errno=%v", errno)
	}
}

func TestRmdirSelectsExactTrailingSpaceDirectory(t *testing.T) {
	drv := &rmdirTestDriver{children: map[string][]domain.FileItem{
		"parent": {
			{ID: "plain", Name: "电影", IsDir: true},
			{ID: "space", Name: "电影 ", IsDir: true},
		},
	}}
	dir := newRmdirTestDir(t, drv)
	if errno := dir.Rmdir(context.Background(), "电影 "); errno != 0 {
		t.Fatalf("Rmdir errno = %v", errno)
	}
	if len(drv.deleted) != 1 || drv.deleted[0] != "space" {
		t.Fatalf("应只删除名称完全匹配「电影 」的目录，实际 %#v", drv.deleted)
	}
}
