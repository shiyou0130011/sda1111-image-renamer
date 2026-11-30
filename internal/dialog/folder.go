package dialog

import (
	"github.com/egoist/mygo"
	sqdialog "github.com/sqweek/dialog"
)

// SelectFolder opens a native folder selection dialog and calls onSelect with
// the chosen path. The dialog runs in a background goroutine so it does not
// block the UI thread.
func SelectFolder(parent *mygo.Window, onSelect func(path string)) {
	go func() {
		path, err := sqdialog.Directory().Title("選擇資料夾").Browse()
		if err != nil || path == "" {
			return
		}
		if onSelect != nil {
			onSelect(path)
		}
	}()
}
