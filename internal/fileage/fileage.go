package fileage

import (
	"io/fs"
	"path/filepath"
	"sort"
	"time"
)

// 扫描的边界类型。
const (
	Older   = iota // 早于某个时间
	Newer          // 晚于某个时间
	Between        // 介于两个时间之间
)

// Result 记录一个文件的基本信息。
type Result struct {
	Path    string
	Size    int64
	ModTime time.Time
	Age     time.Duration
}

// Scan 扫描目录下的文件，按条件筛选。
func Scan(dir string, mode int, before, after time.Duration, minSize int64) ([]Result, error) {
	now := time.Now()

	var results []Result
	err := filepathWalk(dir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if minSize > 0 && info.Size() < minSize {
			return nil
		}

		age := now.Sub(info.ModTime())
		r := Result{
			Path:    path,
			Size:    info.Size(),
			ModTime: info.ModTime(),
			Age:     age,
		}

		switch mode {
		case Older:
			if age > before {
				results = append(results, r)
			}
		case Newer:
			if age < after {
				results = append(results, r)
			}
		case Between:
			if age >= after && age <= before {
				results = append(results, r)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 默认按修改时间从新到老排
	sort.Slice(results, func(i, j int) bool {
		return results[i].ModTime.After(results[j].ModTime)
	})
	return results, nil
}

// 包一层 filepath.Walk，方便测试。
var filepathWalk = filepath.Walk
