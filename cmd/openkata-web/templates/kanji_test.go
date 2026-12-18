package templates

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"unicode"
)

// TestKanjiRangeCoversTemplates checks that every kanji the templates
// show is in kanjiRange. The kanji font file holds only those glyphs,
// so a kanji left out would be drawn in another font.
func TestKanjiRangeCoversTemplates(t *testing.T) {
	files, err := sourceFiles()
	if err != nil {
		t.Fatalf("sourceFiles() error = %v", err)
	}
	inRange := map[string]bool{}
	for _, cp := range strings.Split(kanjiRange, ",") {
		inRange[strings.ToUpper(strings.TrimSpace(cp))] = true
	}

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("ReadFile(%s) error = %v", file, err)
		}
		for _, r := range string(data) {
			if !unicode.Is(unicode.Han, r) {
				continue
			}
			if cp := fmt.Sprintf("U+%04X", r); !inRange[cp] {
				t.Errorf("%s shows %c (%s), which kanjiRange leaves out", file, r, cp)
			}
		}
	}
}
