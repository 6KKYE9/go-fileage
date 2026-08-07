package fileage

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanOlder(t *testing.T) {
	dir := t.TempDir()
	old := filepath.Join(dir, "old.txt")
	os.WriteFile(old, []byte("x"), 0o644)
	// 把时间设老
	past := time.Now().Add(-10 * time.Hour)
	os.Chtimes(old, past, past)

	results, err := Scan(dir, Older, 5*time.Hour, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("应找到 1 个旧文件，实际 %d", len(results))
	}
	if results[0].Path != old {
		t.Fatalf("路径不对: %s", results[0].Path)
	}
}

func TestScanNewer(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("x"), 0o644)

	results, err := Scan(dir, Newer, 0, 1*time.Hour, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("应找到 1 个新文件")
	}
}

func TestScanBetween(t *testing.T) {
	dir := t.TempDir()
	mid := filepath.Join(dir, "mid.txt")
	os.WriteFile(mid, []byte("x"), 0o644)
	os.Chtimes(mid, time.Now().Add(-3*time.Hour), time.Now().Add(-3*time.Hour))

	results, err := Scan(dir, Between, 5*time.Hour, 1*time.Hour, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("应找到 1 个文件介于 1h-5h 之间")
	}
}

func TestScanMinSize(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "small.txt"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "big.txt"), []byte("hello world"), 0o644)

	results, err := Scan(dir, Newer, 0, 1*time.Hour, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 {
		t.Fatalf("最小 10 字节应只剩 big.txt")
	}
}

func TestScanSkipDirs(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "sub", "f.txt"), []byte("x"), 0o644)

	results, err := Scan(dir, Newer, 0, 1*time.Hour, 0)
	if err != nil {
		t.Fatal(err)
	}
	// 目录本身跳过，但里面的文件要扫到
	found := false
	for _, r := range results {
		if filepath.Base(r.Path) == "f.txt" {
			found = true
		}
	}
	if !found {
		t.Fatal("子目录里的文件没扫到")
	}
}

func TestSortNewestFirst(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.txt")
	b := filepath.Join(dir, "b.txt")
	os.WriteFile(a, []byte("x"), 0o644)
	os.WriteFile(b, []byte("x"), 0o644)
	os.Chtimes(a, time.Now().Add(-5*time.Minute), time.Now().Add(-5*time.Minute))

	results, err := Scan(dir, Newer, 0, 1*time.Hour, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) < 2 {
		t.Fatal("应有 2 个结果")
	}
	// b 比 a 新，b 应该在 a 前面
	if results[0].Path != b {
		t.Fatalf("最新的应排第一，实际 %s", results[0].Path)
	}
}

func TestEmptyDir(t *testing.T) {
	dir := t.TempDir()
	results, err := Scan(dir, Older, 1*time.Hour, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Fatal("空目录应无结果")
	}
}
