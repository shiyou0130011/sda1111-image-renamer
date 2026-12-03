package settingui

import (
	_ "embed"
	"log/slog"
	"strings"

	"github.com/shiyou0130011/sda1111-image-renamer/internal/setting"

	"github.com/egoist/mygo/ui"
)

//go:embed format_help.txt
var formatHelpText string

// Modal stores state and renders the settings modal.
type Modal struct {
	Open           bool
	FileFormat     string
	FormatHelpOpen bool
	PromptOpen     bool
	PromptEntries  setting.PromptTable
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
		slog.Error("load setting", "err", err)
		s = setting.Default()
	}
	m.FileFormat = s.FileFormat
	m.Open = true
}

func (m *Modal) saveFileFormat() {
	s, err := setting.Load()
	if err != nil {
		slog.Error("load setting", "err", err)
		s = setting.Default()
	}
	s.FileFormat = m.FileFormat
	if err := setting.Save(s); err != nil {
		slog.Error("save setting", "err", err)
	}
}

func (m *Modal) showPrompt() {
	s, err := setting.Load()
	if err != nil {
		slog.Error("load setting", "err", err)
		s = setting.Default()
	}
	m.PromptEntries = append(setting.PromptTable(nil), s.Prompt...)
	m.PromptOpen = true
}

func (m *Modal) savePrompt() {
	s, err := setting.Load()
	if err != nil {
		slog.Error("load setting", "err", err)
		s = setting.Default()
	}
	s.Prompt = append(setting.PromptTable(nil), m.PromptEntries...)
	if err := setting.Save(s); err != nil {
		slog.Error("save setting", "err", err)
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
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "改名檔案格式")
					if ui.Button(c, "說明").Clicked() {
						m.FormatHelpOpen = true
					}
				})
				if ui.TextInput(c, &m.FileFormat).Fill().Changed() {
					m.saveFileFormat()
				}
			})

			if ui.Button(c, "提示詞對照表").Clicked() {
				m.showPrompt()
			}

			ui.Row(c).Justify(ui.End).Children(func() {
				ui.Button(c, "還原成預設值")
			})
		})
	})

	m.promptView(c)
	m.formatHelpView(c)
}

func (m *Modal) promptView(c *ui.Context) {
	ui.Modal(c, &m.PromptOpen, func() {
		ui.Column(c).Width(760).Padding(24).Gap(16).Children(func() {
			ui.Row(c).Justify(ui.End).Children(func() {
				if ui.Button(c, "X").Clicked() {
					m.PromptOpen = false
				}
			})

			ui.Scroll(c).MaxHeight(360).KeepScrollbars(true).Children(func() {
				ui.Column(c).Gap(8).Children(func() {
					action := -1
					for i := 0; i < len(m.PromptEntries); i++ {
						idx := i
						moved := ""
						deleted := false
						ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
							if ui.TextInput(c, &m.PromptEntries[idx].Key).Width(220).Changed() {
								m.savePrompt()
							}
							if ui.TextInput(c, &m.PromptEntries[idx].Value).Width(220).Changed() {
								m.savePrompt()
							}
							if ui.Button(c, "↑").Clicked() && idx > 0 {
								moved = "up"
							}
							if ui.Button(c, "↓").Clicked() && idx < len(m.PromptEntries)-1 {
								moved = "down"
							}
							if ui.Button(c, "X").Clicked() {
								deleted = true
							}
						})
						if deleted {
							m.PromptEntries = append(m.PromptEntries[:idx], m.PromptEntries[idx+1:]...)
							m.savePrompt()
							action = idx
							break
						}
						if moved == "up" {
							m.PromptEntries[idx-1], m.PromptEntries[idx] = m.PromptEntries[idx], m.PromptEntries[idx-1]
							m.savePrompt()
							action = idx
							break
						}
						if moved == "down" {
							m.PromptEntries[idx], m.PromptEntries[idx+1] = m.PromptEntries[idx+1], m.PromptEntries[idx]
							m.savePrompt()
							action = idx
							break
						}
					}
					_ = action
				})
			})

			if ui.Button(c, "新增").Clicked() {
				m.PromptEntries = append(m.PromptEntries, setting.PromptEntry{})
				m.savePrompt()
			}
		})
	})
}

func (m *Modal) formatHelpView(c *ui.Context) {
	ui.Modal(c, &m.FormatHelpOpen, func() {
		ui.Column(c).Width(560).Padding(24).Gap(12).Children(func() {
			ui.Row(c).Justify(ui.End).Children(func() {
				if ui.Button(c, "X").Clicked() {
					m.FormatHelpOpen = false
				}
			})

			for _, line := range strings.Split(strings.ReplaceAll(strings.TrimRight(formatHelpText, "\r\n"), "\r\n", "\n"), "\n") {
				ui.Text(c, line)
			}
		})
	})
}
