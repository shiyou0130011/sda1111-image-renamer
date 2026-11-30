package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestView(t *testing.T) {
	a := &app{}
	tt := ui.NewTester(a.view, 800, 500)
	if !tt.HasText("選擇資料夾") {
		t.Errorf("missing 選擇資料夾 button, texts %q", tt.Texts())
	}
	if !tt.HasText("開啟設定檔") {
		t.Errorf("missing 開啟設定檔 button, texts %q", tt.Texts())
	}
}
