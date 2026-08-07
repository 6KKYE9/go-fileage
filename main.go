package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"go-fileage/internal/fileage"
)

func run() error {
	dir := flag.String("d", ".", "要扫描的目录")
	older := flag.Duration("older", 0, "早于多久的文件（如 24h）")
	newer := flag.Duration("newer", 0, "晚于多久的文件")
	between := flag.String("between", "", "时间范围，格式 FROM,TO（如 1h,24h）")
	minSize := flag.Int64("min-size", 0, "最小文件大小（字节）")
	jsonOut := flag.Bool("json", false, "JSON 输出")
	flag.Parse()

	var mode int
	var before, after time.Duration

	switch {
	case *older > 0 && *newer == 0 && *between == "":
		mode = fileage.Older
		before = *older
	case *newer > 0 && *older == 0 && *between == "":
		mode = fileage.Newer
		after = *newer
	case *between != "" && *older == 0 && *newer == 0:
		from, to, err := parseBetween(*between)
		if err != nil {
			return err
		}
		mode = fileage.Between
		after = from
		before = to
	default:
		return fmt.Errorf("请用 -older/-newer/-between 选一个")
	}

	results, err := fileage.Scan(*dir, mode, before, after, *minSize)
	if err != nil {
		return err
	}

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(results)
	}

	for _, r := range results {
		fmt.Printf("%-12s  %-50s  %s\n", formatSize(r.Size), r.Age.Truncate(time.Second), r.Path)
	}
	return nil
}

func parseBetween(s string) (time.Duration, time.Duration, error) {
	var from, to time.Duration
	if _, err := fmt.Sscanf(s, "%v,%v", &from, &to); err != nil {
		return 0, 0, fmt.Errorf("-between 格式不对，要 FROM,TO（如 1h,24h）")
	}
	if from >= to {
		return 0, 0, fmt.Errorf("FROM 必须小于 TO")
	}
	return from, to, nil
}

func formatSize(n int64) string {
	switch {
	case n >= 1<<30:
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "错误:", err)
		os.Exit(1)
	}
}
