package setting

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

const (
	appDirName = "ai-img-renamer"
	fileName   = "setting.toml"
	dirPerm    = 0o755
	filePerm   = 0o644
)

// Setting stores application settings persisted in setting.toml.
type Setting struct {
	FileFormat   string            `toml:"file-format" comment:"改名後的檔名格式"`
	PromptLength int               `toml:"prompt-length" comment:"{ PROMPT } 區塊的最大長度，-1 表示不限制長度"`
	Prompt       map[string]string `toml:"PROMPT" comment:"提示詞的轉換"`
}

// Default returns the default application settings.
func Default() Setting {
	return Setting{
		FileFormat:   "{ MODEL }-{ SEED }-{ PROMPT }.{ EXT }",
		PromptLength: -1,
		Prompt: map[string]string{
			"monochrome":     "monochrome",
			"black and white": "monochrome",
			"sunny":          "sunny",
			"hot spring":     "hot spring ",
		},
	}
}

// Path returns the absolute path to the setting file.
//
// The file is stored at %APPDATA%/ai-img-renamer/setting.toml on Windows.
func Path() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, appDirName, fileName), nil
}

// Load reads settings from the default setting file.
// If the file does not exist, Default is returned with a nil error.
func Load() (Setting, error) {
	path, err := Path()
	if err != nil {
		return Setting{}, err
	}
	return LoadFrom(path)
}

// LoadFrom reads settings from path.
// If the file does not exist, Default is returned with a nil error.
func LoadFrom(path string) (Setting, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Setting{}, err
	}

	s := Default()
	if err := toml.Unmarshal(data, &s); err != nil {
		return Setting{}, err
	}
	return s, nil
}

// Save writes settings to the default setting file.
func Save(s Setting) error {
	path, err := Path()
	if err != nil {
		return err
	}
	return SaveTo(path, s)
}

// SaveTo writes settings to path, creating parent directories as needed.
func SaveTo(path string, s Setting) error {
	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return err
	}

	data, err := toml.Marshal(s)
	if err != nil {
		return err
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, filePerm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
