package grades

import "github.com/FEBEN-G/School-Management-System/models"

// computeGradeFromScales returns a grade letter given a percent and grade scales.
// Expects scales to have MinScore/MaxScore as percentages (0-100).
func computeGradeFromScales(percent float64, scales []models.GradeScale) string {
	for _, s := range scales {
		if percent >= s.MinScore && percent <= s.MaxScore {
			return s.GradeLetter
		}
	}
	return ""
}
