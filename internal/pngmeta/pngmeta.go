package pngmeta

import (
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"

	"github.com/shiyou0130011/sda1111"
)

// File stores a readable PNG file and its image metadata.
type File struct {
	Name   string
	Prompt string
	Seed   int64
	Model  string
}

// ListReadablePNGFiles returns sorted PNG files in folder whose metadata can be
// read by sda1111. Files that cannot be opened or parsed are logged and
// excluded from the result.
func ListReadablePNGFiles(folder string) ([]File, error) {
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
	files := make([]File, 0, len(names))

	for _, name := range names {
		name := name
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()

			f, err := os.Open(filepath.Join(folder, name))
			if err != nil {
				slog.Error("read png file", "file", name, "err", err)
				return
			}

			prompt, seed, model, metaErr := sda1111.GetImageMetadata(f)
			f.Close()
			if metaErr != nil {
				slog.Error("read png metadata", "file", name, "err", metaErr)
				return
			}

			mu.Lock()
			files = append(files, File{
				Name:   name,
				Prompt: prompt,
				Seed:   seed,
				Model:  model,
			})
			mu.Unlock()
		}()
	}

	wg.Wait()
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	return files, nil
}
