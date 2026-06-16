package service

import (
	"testing"
	"time"
)

func TestCalculateAge(t *testing.T) {
	tests := []struct {
		name string
		dob  time.Time
		now  time.Time
		want int
	}{
		{
			name: "birthday already passed this year",
			dob:  time.Date(1990, 5, 10, 0, 0, 0, 0, time.UTC),
			now:  time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
			want: 36,
		},
		{
			name: "birthday not yet reached this year",
			dob:  time.Date(1990, 8, 10, 0, 0, 0, 0, time.UTC),
			now:  time.Date(2026, 6, 16, 0, 0, 0, 0, time.UTC),
			want: 35,
		},
		{
			name: "birthday is today",
			dob:  time.Date(1990, 6, 16, 0, 0, 0, 0, time.UTC),
			now:  time.Date(2026, 6, 16, 12, 0, 0, 0, time.UTC),
			want: 36,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := calculateAgeAt(tt.dob, tt.now); got != tt.want {
				t.Fatalf("calculateAgeAt() = %d, want %d", got, tt.want)
			}
		})
	}
}
