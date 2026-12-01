package pngmeta

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/shiyou0130011/sda1111"
)

// ListReadablePNGFiles returns sorted PNG file names in folder whose metadata
// can be read by sda1111. Files that cannot be opened or parsed are logged and
// excluded from the result.
func ListReadablePNGFiles(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.EqualFold(filepath.Ext(entry.Name()), ".png") {
			names = append(names, entry.Name())
		}
	}

	limit := runtime.GOMAXPROCS(0)
	if limit < 1 {
		limit = 1
	}
	if limit > 8 {
		limit = 8
	}

	sem := make(chan struct{}, limit)
	var wg sync.WaitGroup
	var mu sync.Mutex
	files := make([]string, 0, len(names))

	for _, name := range names {
		name := name
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			f, err := os.Open(filepath.Join(folder, name))
			if err != nil {
				log.Printf("無法讀取檔案 %q: %v", name, err)
				return
			}

			_, _, _, metaErr := sda1111.GetImageMetadata(f)
			f.Close()
			if metaErr != nil {
				log.Printf("無法讀取檔案 %q: %v", name, metaErr)
				return
			}

			mu.Lock()
			files = append(files, name)
			mu.Unlock()
		}()
	}

	wg.Wait()
	sort.Strings(files)
	return files, nil
}
