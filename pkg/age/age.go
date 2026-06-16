// Package age provides utilities for calculating a person's age in
// completed years from their date of birth.
package age

import "time"

// Calculate returns the age in completed years as of the current time.
//
// It correctly handles the case where the birthday has not yet occurred
// in the current calendar year, as well as people born on Feb 29 of a
// leap year (their "birthday" is treated as Mar 1 in non-leap years).
//
// Negative results (future DOB) are clamped to 0.
func Calculate(dob time.Time) int {
	now := time.Now()

	years := now.Year() - dob.Year()

	// If birthday hasn't occurred yet this year, subtract 1.
	// For Feb 29 birthdays in a non-leap year, Go's time.Date normalises
	// Feb 29 to Mar 1, which gives the correct behaviour.
	birthdayThisYear := time.Date(now.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, time.UTC)
	if now.Before(birthdayThisYear) {
		years--
	}

	if years < 0 {
		return 0
	}
	return years
}
