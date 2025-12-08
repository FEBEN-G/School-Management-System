package grades

import (
	"testing"

	"github.com/FEBEN-G/School-Management-System/models"
	"github.com/stretchr/testify/assert"
)

func TestComputeGradeFromScales(t *testing.T) {
	scales := []models.GradeScale{
		{MinScore: 90, MaxScore: 100, GradeLetter: "A"},
		{MinScore: 80, MaxScore: 89.9, GradeLetter: "B"},
		{MinScore: 70, MaxScore: 79.9, GradeLetter: "C"},
		{MinScore: 60, MaxScore: 69.9, GradeLetter: "D"},
		{MinScore: 0, MaxScore: 59.9, GradeLetter: "F"},
	}

	assert.Equal(t, "A", computeGradeFromScales(95, scales))
	assert.Equal(t, "B", computeGradeFromScales(85, scales))
	assert.Equal(t, "C", computeGradeFromScales(75, scales))
	assert.Equal(t, "D", computeGradeFromScales(65, scales))
	assert.Equal(t, "F", computeGradeFromScales(10, scales))
	assert.Equal(t, "", computeGradeFromScales(-5, scales))
	assert.Equal(t, "", computeGradeFromScales(105, scales))
}
