package output

import "testing"

func TestFormatWeight(t *testing.T) {
	kg := 100.0
	tests := []struct {
		name  string
		kg    *float64
		units string
		want  string
	}{
		{name: "metric", kg: &kg, units: "metric", want: "100.0 kg"},
		{name: "imperial", kg: &kg, units: "imperial", want: "220.5 lbs"},
		{name: "nil", kg: nil, units: "metric", want: "-"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatWeight(tt.kg, tt.units); got != tt.want {
				t.Errorf("FormatWeight(%v, %q) = %q, want %q", tt.kg, tt.units, got, tt.want)
			}
		})
	}
}
