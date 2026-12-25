package output

import "fmt"

// kgToLbs converts kilograms to pounds.
const kgToLbs = 2.20462

// FormatWeight formats a weight stored in kilograms for display in the given
// units ("imperial" shows pounds, anything else kilograms). A nil weight is "-".
func FormatWeight(kg *float64, units string) string {
	if kg == nil {
		return "-"
	}
	if units == "imperial" {
		return fmt.Sprintf("%.1f lbs", *kg*kgToLbs)
	}
	return fmt.Sprintf("%.1f kg", *kg)
}
