package ascii

import (
	"fmt"
	"os"
	"strings"
)

func ReadBanner(bannerName string) (map[rune][8]string, error) {
	// Builds the file path and reads whole file into memory, e.g., "banners/standard.txt"
	bannerFile := "banners/" + bannerName + ".txt"

	data, err := os.ReadFile(bannerFile)
	if err != nil {
		return nil, fmt.Errorf("could not open banner '%s': %v", bannerName, err)
	}

	// Fixing line endings and splitting into lines
	content := strings.ReplaceAll(string(data), "\r\n", "\n")
	lines := strings.Split(content, "\n")

	// validate the file has the expected number of lines
	// Each of the 95 characters (ascii printable characters 32-126) needs 9 lines (8 art + 1 blank separator)
	// Plus 1 leading blank line at the top = 856 total
	expectedLines := 855
	if len(lines) < expectedLines || len(lines) > expectedLines {
		return nil, fmt.Errorf(
			"banner '%s' appears corrupted: expected at least %d lines, got %d (a line may have been deleted)",
			bannerName, expectedLines, len(lines))
	}
	// Building the character map
	bannerMap := make(map[rune][8]string)
	charCode := rune(32)

	for i := 1; i+8 <= len(lines); i += 9 {
		var block [8]string
		for j := 0; j < 8; j++ {
			block[j] = lines[i+j]
		}
		bannerMap[charCode] = block
		charCode++
	}

	// validate we actually parsed the expected 95 characters (ascii printable characters 32-126)
	if len(bannerMap) != 95 {
		return nil, fmt.Errorf("banner '%s' appears corrupted: expected 95 characters, only parsed %d (a line may have been deleted)",
			bannerName, len(bannerMap))
	}

	return bannerMap, nil
}

func Render(input string, bannerMap map[rune][8]string) (string, error) {
	// splitting on literal \n
	segments := strings.Split(input, "\\n")

	var result strings.Builder
	// Handling empty segments
	for i, segment := range segments {
		if segment == "" {
			if i > 0 { // write newline for all empty segments EXCEPT the very first
				result.WriteString("\n")
			}
			continue
		}

		// Rendering each character row by row
		for line := 0; line < 8; line++ {
			for _, ch := range segment {
				block, ok := bannerMap[ch]
				if !ok {
					return "", fmt.Errorf("character %q is not supported (only printable ASCII characters are allowed)", ch)
				}
				result.WriteString(block[line])
			}
			result.WriteString("\n")
		}
	}

	return result.String(), nil
}
