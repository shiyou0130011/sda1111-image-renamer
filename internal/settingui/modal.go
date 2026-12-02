package settingui

import (
	"log"

	"ai-img-renamer/internal/setting"

	"github.com/egoist/mygo/ui"
)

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

func (m *Modal) showPrompt() {
	s, err := setting.Load()
	if err != nil {
		log.Printf("load setting: %v", err)
		s = setting.Default()
	}
	m.PromptEntries = append(setting.PromptTable(nil), s.Prompt...)
	m.PromptOpen = true
}

func (m *Modal) savePrompt() {
	s, err := setting.Load()
	if err != nil {
		log.Printf("load setting: %v", err)
		s = setting.Default()
	}
	s.Prompt = append(setting.PromptTable(nil), m.PromptEntries...)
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

			ui.Text(c, "改名檔案格式規則")
			ui.Text(c, "可在格式中使用以下佔位符：")
			ui.Text(c, "{ MODEL }：模型名稱")
			ui.Text(c, "{ SEED }：種子")
			ui.Text(c, "{ PROMPT }：由 [PROMPT] 對照表產生")
			ui.Text(c, "{ EXT }：檔案副檔名")

			ui.Text(c, "{ PROMPT } 產生規則：")
			ui.Text(c, "1. 依 [PROMPT] 對照表由上到下掃描。")
			ui.Text(c, "2. 若 prompt 中的標籤命中 key，則輸出對應 value。")
			ui.Text(c, "3. 若 value 包含逗號，會分割為多個詞依序輸出。")
			ui.Text(c, "4. 多個命中結果以 _ 串接。")
			ui.Text(c, "5. 若不同 key 對應到相同 value，只保留一次。")
		})
	})
}
