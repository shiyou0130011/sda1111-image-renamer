package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/shiyou0130011/sda1111-image-renamer/internal/dialog"
	"github.com/shiyou0130011/sda1111-image-renamer/internal/pngmeta"
	"github.com/shiyou0130011/sda1111-image-renamer/internal/renamer"
	"github.com/shiyou0130011/sda1111-image-renamer/internal/setting"
	"github.com/shiyou0130011/sda1111-image-renamer/internal/settingui"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// app is the state the window shows. Its view builds the interface from
// it, on the main thread, whenever the window needs a frame: after input,
// after Window.Update, and while something animates.
type app struct {
	window   *mygo.Window
	list     ui.ListState
	folder   string
	files    []pngmeta.File
	settings settingui.Modal
	renaming bool
}

func (a *app) selectFolder() {
	dialog.SelectFolder(a.window, func(path string) {
		files, err := pngmeta.ListReadablePNGFiles(path)
		if err != nil {
			slog.Error("read folder", "path", path, "err", err)
			files = nil
		}

		if a.window != nil {
			a.window.Update(func() {
				a.folder = path
				a.files = files
			})
			return
		}
		a.folder = path
		a.files = files
	})
}

func (a *app) renameFiles() {
	if a.renaming {
		return
	}
	folder := a.folder
	files := append([]pngmeta.File(nil), a.files...)
	if folder == "" || len(files) == 0 {
		return
	}

	renameCfg, err := setting.Load()
	if err != nil {
		slog.Error("load setting", "err", err)
		renameCfg = setting.Default()
	}

	a.renaming = true
	go func() {
		finish := func(refreshed []pngmeta.File, refreshErr error) {
			if a.window != nil {
				a.window.Update(func() {
					a.renaming = false
					if refreshErr != nil {
						slog.Error("read folder", "path", folder, "err", refreshErr)
						return
					}
					if a.folder == folder {
						a.files = refreshed
					}
				})
				return
			}
			a.renaming = false
			if refreshErr == nil && a.folder == folder {
				a.files = refreshed
			}
		}
		reserved := make(map[string]struct{}, len(files))
		for _, f := range files {
			reserved[strings.ToLower(f.Name)] = struct{}{}
		}

		for _, f := range files {
			oldPath := filepath.Join(folder, f.Name)
			newName := renamer.BuildFileName(renameCfg, f.Model, f.Seed, f.Prompt, filepath.Ext(f.Name))
			newName = sanitizeFileName(newName)
			if newName == "" || strings.EqualFold(newName, f.Name) {
				continue
			}

			newName = uniqueFileName(folder, newName, reserved)
			newPath := filepath.Join(folder, newName)
			if err := os.Rename(oldPath, newPath); err != nil {
				slog.Error("rename file", "from", f.Name, "to", newName, "err", err)
				continue
			}
			slog.Info("renamed file", "from", f.Name, "to", newName)

			delete(reserved, strings.ToLower(f.Name))
			reserved[strings.ToLower(newName)] = struct{}{}
		}

		refreshed, err := pngmeta.ListReadablePNGFiles(folder)
		finish(refreshed, err)
	}()
}

func (a *app) view(c *ui.Context) {
	c.SetTheme(ui.LightTheme())
	renameCfg, err := setting.Load()
	if err != nil {
		slog.Error("load setting", "err", err)
		renameCfg = setting.Default()
	}

	ui.Row(c).Fill().Children(func() {
		ui.Column(c).Width(260).Padding(12).Gap(12).Children(func() {
			ui.Column(c).Gap(8).Children(func() {
				if ui.Button(c, "選擇資料夾").Clicked() {
					a.selectFolder()
				}
				if ui.Button(c, "開啟設定檔").Clicked() {
					a.settings.Show()
				}
				if ui.Button(c, "改名").Clicked() {
					a.renameFiles()
				}
			})
		})

		ui.List(c, &a.list, len(a.files), func(i int) {
			f := a.files[i]
			renamed := renamer.BuildFileName(renameCfg, f.Model, f.Seed, f.Prompt, filepath.Ext(f.Name))
			ui.Row(c).Fill().Children(func() {
				ui.Text(c, f.Name).Grow(1).Padding(6, 12)
				ui.Text(c, renamed).Grow(1).Padding(6, 12)
			})
		}).Grow(1).Fill().Background(ui.Hex("#efefef")).Dividers(1, ui.Hex("#dddddd"))
	})

	a.settings.View(c)
}

func sanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}

	var b strings.Builder
	for _, r := range name {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			b.WriteRune('_')
			continue
		}
		b.WriteRune(r)
	}

	name = strings.TrimSpace(b.String())
	name = strings.TrimRight(name, ". ")
	return name
}

func uniqueFileName(folder, name string, reserved map[string]struct{}) string {
	lower := strings.ToLower(name)
	if _, exists := reserved[lower]; !exists {
		if _, err := os.Stat(filepath.Join(folder, name)); os.IsNotExist(err) {
			return name
		}
	}

	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s_%d%s", base, i, ext)
		lower := strings.ToLower(candidate)
		if _, exists := reserved[lower]; exists {
			continue
		}
		if _, err := os.Stat(filepath.Join(folder, candidate)); err == nil {
			continue
		} else if !os.IsNotExist(err) {
			slog.Error("stat file", "path", candidate, "err", err)
			continue
		}
		return candidate
	}
}

func main() {
	a := &app{
		settings: settingui.New(),
	}
	mygo.App.WhenReady(func() {
		a.window = mygo.NewWindow(mygo.WindowOptions{
			Title:     "sda1111-image-renamer",
			Width:     800,
			Height:    500,
			MinWidth:  480,
			MinHeight: 320,
			// Opens where the user left it last time.
			StateKey: "main",
			// The window shows the interface MyGo draws, not a web page.
			Content: ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		slog.Error("app run failed", "err", err)
		os.Exit(1)
	}
}
