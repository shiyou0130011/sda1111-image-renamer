package settingui

import (
	"log"

	"ai-img-renamer/internal/setting"

	"github.com/egoist/mygo/ui"
)

// Modal stores state and renders the settings modal.
type Modal struct {
	Open       bool
	FileFormat string
}

// New returns a settings modal with default values.
func New() Modal {
	return Modal{
		FileFormat: setting.Default().FileFormat,
	}
}

// Show loads settings from the setting file and opens the modal.
func (m *Modal) Show() {
	s, err := setting.Load()
	if err != nil {
		log.Printf("load setting: %v", err)
		s = setting.Default()
	}
	m.FileFormat = s.FileFormat
	m.Open = true
}

func (m *Modal) saveFileFormat() {
	s, err := setting.Load()
	if err != nil {
		log.Printf("load setting: %v", err)
		s = setting.Default()
	}
	s.FileFormat = m.FileFormat
	if err := setting.Save(s); err != nil {
		log.Printf("save setting: %v", err)
	}
}

// View renders the settings modal.
func (m *Modal) View(c *ui.Context) {
	ui.Modal(c, &m.Open, func() {
		ui.Column(c).Width(520).Padding(24).Gap(16).Children(func() {
			ui.Row(c).Justify(ui.End).Children(func() {
				if ui.Button(c, "X").Clicked() {
					m.Open = false
				}
			})

			ui.Column(c).Gap(8).Children(func() {
				ui.Text(c, "改名檔案格式")
				if ui.TextInput(c, &m.FileFormat).Fill().Changed() {
					m.saveFileFormat()
				}
			})

			ui.Button(c, "提示詞對照表")

			ui.Row(c).Justify(ui.End).Children(func() {
				ui.Button(c, "還原成預設值")
			})
		})
	})
}
