package setting

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"
)

const (
	appDirName = "sda1111-image-renamer"
	fileName   = "setting.toml"
	dirPerm    = 0o755
	filePerm   = 0o644
)

// PromptEntry stores one prompt replacement mapping.
type PromptEntry struct {
	Key   string
	Value string
}

// PromptTable stores prompt replacement mappings in order.
type PromptTable []PromptEntry

// UnmarshalTOML parses a TOML table body into ordered prompt entries.
func (p *PromptTable) UnmarshalTOML(data []byte) error {
	var parser unstable.Parser
	parser.Reset(data)

	entries := make(PromptTable, 0)
	for parser.NextExpression() {
		expr := parser.Expression()
		if expr.Kind != unstable.KeyValue {
			continue
		}

		keyIt := expr.Key()
		if !keyIt.Next() {
			continue
		}
		keyNode := keyIt.Node()
		valueNode := expr.Value()
		if !keyNode.Valid() || !valueNode.Valid() || valueNode.Kind != unstable.String {
			continue
		}

		entries = append(entries, PromptEntry{
			Key:   string(keyNode.Data),
			Value: string(valueNode.Data),
		})
	}
	if err := parser.Error(); err != nil {
		return err
	}

	*p = entries
	return nil
}

// MarshalTOML marshals prompt entries as a TOML table body.
func (p PromptTable) MarshalTOML() ([]byte, error) {
	var buf bytes.Buffer
	for _, entry := range p {
		key, err := formatPromptKey(entry.Key)
		if err != nil {
			return nil, err
		}
		value, err := marshalTOMLString(entry.Value)
		if err != nil {
			return nil, err
		}
		fmt.Fprintf(&buf, "%s = %s\n", key, value)
	}
	return buf.Bytes(), nil
}

func formatPromptKey(key string) (string, error) {
	if isBareKey(key) {
		return key, nil
	}
	return marshalTOMLString(key)
}

func marshalTOMLString(v string) (string, error) {
	b, err := toml.Marshal(map[string]string{"v": v})
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(b))
	const prefix = "v = "
	if !strings.HasPrefix(s, prefix) {
		return "", fmt.Errorf("unexpected TOML string encoding: %q", s)
	}
	return strings.TrimPrefix(s, prefix), nil
}

func isBareKey(key string) bool {
	if key == "" {
		return false
	}
	for _, r := range key {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}

// Setting stores application settings persisted in setting.toml.
type Setting struct {
	FileFormat   string      `toml:"file-format" comment:"改名後的檔名格式"`
	PromptLength int         `toml:"prompt-length" comment:"{ PROMPT } 區塊的最大長度，-1 表示不限制長度"`
	Prompt       PromptTable `toml:"PROMPT" comment:"提示詞的轉換"`
}

// Default returns the default application settings.
func Default() Setting {
	return Setting{
		FileFormat:   "{ MODEL }-{ SEED }-{ PROMPT }.{ EXT }",
		PromptLength: -1,
		Prompt: PromptTable{
			{Key: "monochrome", Value: "monochrome"},
			{Key: "black and white", Value: "monochrome"},
			{Key: "sunny", Value: "sunny"},
			{Key: "hot spring", Value: "hot spring "},
		},
	}
}

// Path returns the absolute path to the setting file.
//
// The file is stored at %APPDATA%/sda1111-image-renamer/setting.toml on Windows.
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
	dec := toml.NewDecoder(bytes.NewReader(data))
	dec.EnableUnmarshalerInterface()
	if err := dec.Decode(&s); err != nil {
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

	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	enc.EnableMarshalerInterface()
	if err := enc.Encode(s); err != nil {
		return err
	}

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), filePerm); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
