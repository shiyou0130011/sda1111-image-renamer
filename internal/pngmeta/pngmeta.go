package pngmeta

import (
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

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

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if !strings.EqualFold(filepath.Ext(entry.Name()), ".png") {
			continue
		}

		name := entry.Name()
		f, err := os.Open(filepath.Join(folder, name))
		if err != nil {
			log.Printf("無法讀取檔案 %q: %v", name, err)
			continue
		}

		_, _, _, metaErr := sda1111.GetImageMetadata(f)
		f.Close()
		if metaErr != nil {
			log.Printf("無法讀取檔案 %q: %v", name, metaErr)
			continue
		}

		files = append(files, name)
	}
	sort.Strings(files)
	return files, nil
}
