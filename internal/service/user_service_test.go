package service

import (
	"testing"
	"time"
)

// TestCalculateAge verifies the dynamic age calculation business rule under different dates.
//
// Technical Interview Explanation:
// - Why unit test date calculations?
//   Date calculations are notoriously bug-prone due to leap years, timezone adjustments, and edge cases
//   (like birthdays occurring today vs. tomorrow). Unit testing with table-driven tests makes it easy
//   to prove correctness to an interviewer.
func TestCalculateAge(t *testing.T) {
	now := time.Now()

	tests := []struct {
		name     string
		dob      time.Time
		expected int
	}{
		{
			name:     "Birthday occurred earlier this year",
			dob:      time.Date(2000, now.Month()-1, now.Day(), 0, 0, 0, 0, time.UTC),
			expected: now.Year() - 2000,
		},
		{
			name:     "Birthday has not occurred yet this year",
			dob:      time.Date(2000, now.Month()+1, now.Day(), 0, 0, 0, 0, time.UTC),
			expected: now.Year() - 2000 - 1,
		},
		{
			name:     "Birthday is today",
			dob:      time.Date(1995, now.Month(), now.Day(), 0, 0, 0, 0, time.UTC),
			expected: now.Year() - 1995,
		},
		{
			name:     "Birthday is tomorrow (same month, next day)",
			dob:      time.Date(1995, now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC),
			expected: now.Year() - 1995 - 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateAge(tt.dob)
			if got != tt.expected {
				t.Errorf("calculateAge() = %v, want %v (for DOB %v relative to now %v)", got, tt.expected, tt.dob.Format("2006-01-02"), now.Format("2006-01-02"))
			}
		})
	}
}
