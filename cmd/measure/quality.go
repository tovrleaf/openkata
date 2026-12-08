package main

import (
	"fmt"
	"io"
	"strconv"

	"github.com/tovrleaf/openkata/internal/measurements"
)

// recordQuality writes the quality score of a review for the skill
// version, with the hash of the SKILL.md that was reviewed.
func recordQuality(skillDir, score, tag string, out io.Writer) error {
	n, err := strconv.Atoi(score)
	if err != nil || n < 0 || n > 100 {
		return fmt.Errorf("score %q: want a whole number from 0 to 100", score)
	}
	src, err := loadSkill(skillDir, tag)
	if err != nil {
		return err
	}
	path, err := writeFile(src.dir, measurements.QualityDir, measurements.Quality{
		SkillVersion: src.version,
		Score:        n,
		SkillSHA256:  measurements.Hash(src.content),
	})
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s %s: quality %d, %s\n", src.name, src.version, n, path)
	return nil
}
