package renamer

import (
	"testing"

	"github.com/shiyou0130011/sda1111-image-renamer/internal/setting"
)

func TestBuildPrompt(t *testing.T) {
	table := setting.PromptTable{
		{Key: "black and white", Value: "monochrome"},
		{Key: "beach", Value: "beach"},
		{Key: "1 girl", Value: "solo"},
	}

	got := BuildPrompt(table, "1 girl, black and white, on beach, drink juice")
	want := "monochrome_beach_solo"
	if got != want {
		t.Fatalf("BuildPrompt() = %q, want %q", got, want)
	}
}

func TestBuildPrompt_DeduplicateByValue(t *testing.T) {
	table := setting.PromptTable{
		{Key: "1 girl", Value: "solo"},
		{Key: "solo", Value: "solo"},
	}

	got := BuildPrompt(table, "1 girl, black and white, on beach, drink juice")
	want := "solo"
	if got != want {
		t.Fatalf("BuildPrompt() = %q, want %q", got, want)
	}
}

func TestBuildFileName(t *testing.T) {
	s := setting.Setting{
		FileFormat:   "{ MODEL }-{ SEED }-{ PROMPT }.{ EXT }",
		PromptLength: -1,
		Prompt: setting.PromptTable{
			{Key: "black and white", Value: "monochrome"},
			{Key: "beach", Value: "beach"},
			{Key: "1 girl", Value: "solo"},
		},
	}

	got := BuildFileName(s, "HALO", 1085462827, "1 girl, black and white, on beach, drink juice", "png")
	want := "HALO-1085462827-monochrome_beach_solo.png"
	if got != want {
		t.Fatalf("BuildFileName() = %q, want %q", got, want)
	}
}

func TestBuildFileName_PromptLength(t *testing.T) {
	s := setting.Setting{
		FileFormat:   "{ PROMPT }.{ EXT }",
		PromptLength: 4,
		Prompt: setting.PromptTable{
			{Key: "black and white", Value: "monochrome"},
		},
	}

	got := BuildFileName(s, "M", 1, "black and white", "png")
	want := "mono.png"
	if got != want {
		t.Fatalf("BuildFileName() = %q, want %q", got, want)
	}
}

func TestBuildPrompt_CommaSeparatedValue(t *testing.T) {
	table := setting.PromptTable{
		{Key: "Lorem", Value: "ipsum, dolor"},
	}

	got := BuildPrompt(table, "1 girl, Lorem,")
	want := "ipsum_dolor"
	if got != want {
		t.Fatalf("BuildPrompt() = %q, want %q", got, want)
	}
}

func TestBuildPrompt_CommaSeparatedValueDeduplicate(t *testing.T) {
	table := setting.PromptTable{
		{Key: "Lorem", Value: "ipsum, dolor"},
		{Key: "Ut", Value: "ipsum, mi"},
	}

	got := BuildPrompt(table, "1 girl, Lorem, Ut")
	want := "ipsum_dolor_mi"
	if got != want {
		t.Fatalf("BuildPrompt() = %q, want %q", got, want)
	}
}
