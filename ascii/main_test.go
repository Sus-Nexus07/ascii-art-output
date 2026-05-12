package ascii

import (
	"os"
	"strings"
	"testing"
)

func init() {
	os.Chdir("..")
}

func TestReadBannerStandard(t *testing.T) {
	bannerMap, err := ReadBanner("standard")
	if err != nil {
		t.Fatalf("ReadBanner failed: %v", err)
	}
	if len(bannerMap) != 95 {
		t.Errorf("expected 95 characters, got %d", len(bannerMap))
	}
}

func TestReadBannerShadow(t *testing.T) {
	_, err := ReadBanner("shadow")
	if err != nil {
		t.Fatalf("ReadBanner shadow failed: %v", err)
	}
}

func TestReadBannerThinkertoy(t *testing.T) {
	_, err := ReadBanner("thinkertoy")
	if err != nil {
		t.Fatalf("ReadBanner thinkertoy failed: %v", err)
	}
}

func TestReadBannerInvalid(t *testing.T) {
	_, err := ReadBanner("fakebanner")
	if err == nil {
		t.Error("expected error for invalid banner, got nil")
	}
}

func TestRenderEmpty(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	// ✅ updated: now handles two return values
	output, err := Render("", bannerMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output != "" {
		t.Errorf("expected empty output, got: %q", output)
	}
}

func TestRenderNewlineOnly(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	// now handles two return values
	output, err := Render("\\n", bannerMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if output != "\n" {
		t.Errorf("expected single newline, got: %q", output)
	}
}

func TestRenderHello(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	// now handles two return values
	output, err := Render("Hello", bannerMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if len(lines) != 8 {
		t.Errorf("expected 8 lines for 'Hello', got %d", len(lines))
	}
}

func TestRenderNewlineSplit(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	// now handles two return values
	output, err := Render("Hello\\nThere", bannerMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if len(lines) != 16 {
		t.Errorf("expected 16 lines for 'Hello\\nThere', got %d", len(lines))
	}
}

func TestRenderDoubleNewline(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	// now handles two return values
	output, err := Render("Hello\\n\\nThere", bannerMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if len(lines) != 17 {
		t.Errorf("expected 17 lines for 'Hello\\n\\nThere', got %d", len(lines))
	}
}

func TestRenderUnsupportedCharacter(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	_, err := Render("Hello🔥", bannerMap)
	if err == nil {
		t.Error("expected error for unsupported character, got nil")
	}
}

func TestRenderSupportedCharactersOnly(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	_, err := Render("Hello", bannerMap)
	if err != nil {
		t.Errorf("expected no error for valid input, got: %v", err)
	}
}

func TestRenderRealNewlineInInput(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	// real newline character, not the literal \n the user would type
	_, err := Render("Hello\nWorld", bannerMap)
	if err == nil {
		t.Error("expected error for real newline in input, got nil")
	}
}

func TestRenderWhitespaceOnly(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	output, err := Render("   ", bannerMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// whitespace-only should produce blank art lines, not error
	// but main.go will exit early before reaching Render
	if output == "" {
		t.Log("whitespace-only input rendered empty — handled at main level")
	}
}

func TestRenderSpacesProduceOutput(t *testing.T) {
	bannerMap, _ := ReadBanner("standard")
	output, err := Render(" ", bannerMap)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := strings.Split(strings.TrimRight(output, "\n"), "\n")
	if len(lines) != 8 {
		t.Errorf("expected 8 lines for space input, got %d", len(lines))
	}
}

func TestOutputFileCreation(t *testing.T) {
	bannerMap, err := ReadBanner("standard")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	output, err := Render("hello", bannerMap)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}

	file, err := os.Create("test_output.txt")
	if err != nil {
		t.Fatalf("Error:%v", err)
	}
	defer file.Close()
	_, err = file.WriteString(output)
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	content, err := os.ReadFile("test_output.txt")
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if string(content) != output {
		t.Errorf("expected %q, got %q", output, string(content))
	}
	os.Remove("test_output.txt")
}
