package dialog

import "github.com/egoist/mygo"

// SelectFolder opens a native folder selection dialog and calls onSelect with
// the chosen path. The dialog runs in a background goroutine so it does not
// block the UI thread.
func SelectFolder(parent *mygo.Window, onSelect func(path string)) {
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:    parent,
			Title:     "選擇資料夾",
			Directory: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		if onSelect != nil {
			onSelect(paths[0])
		}
	}()
}
