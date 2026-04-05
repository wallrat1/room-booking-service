package service

import (
	"errors"
	"strings"
	"testing"
	"time"

	"room-booking-service/internal/entity"
)

func TestBuildSlotsForRange(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		schedule entity.Schedule
		from     time.Time
		to       time.Time
		wantLen  int
		wantErr  error
	}{
		{
			name:     "invalid start format",
			schedule: entity.Schedule{DaysOfWeek: []int{1}, StartTime: "bad", EndTime: "10:00"},
			from:     sgDate(2026, 4, 6),
			to:       sgDate(2026, 4, 6),
			wantErr:  errors.New("parse hh:mm"),
		},
		{
			name:     "end before start",
			schedule: entity.Schedule{DaysOfWeek: []int{1}, StartTime: "11:00", EndTime: "10:00"},
			from:     sgDate(2026, 4, 6),
			to:       sgDate(2026, 4, 6),
			wantErr:  ErrInvalidRequest,
		},
		{
			name:     "too short",
			schedule: entity.Schedule{DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "09:20"},
			from:     sgDate(2026, 4, 6),
			to:       sgDate(2026, 4, 6),
			wantErr:  ErrInvalidRequest,
		},
		{
			name:     "single day two slots",
			schedule: entity.Schedule{DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "10:00"},
			from:     sgDate(2026, 4, 6),
			to:       sgDate(2026, 4, 6),
			wantLen:  2,
		},
		{
			name:     "two matching days",
			schedule: entity.Schedule{DaysOfWeek: []int{1, 2}, StartTime: "09:00", EndTime: "10:00"},
			from:     sgDate(2026, 4, 6),
			to:       sgDate(2026, 4, 7),
			wantLen:  4,
		},
		{
			name:     "tail shorter than slot ignored",
			schedule: entity.Schedule{DaysOfWeek: []int{1}, StartTime: "09:10", EndTime: "10:00"},
			from:     sgDate(2026, 4, 6),
			to:       sgDate(2026, 4, 6),
			wantLen:  1,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := buildSlotsForRange("room1", tt.schedule, tt.from, tt.to)
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				if tt.wantErr == ErrInvalidRequest {
					if !errors.Is(err, ErrInvalidRequest) {
						t.Fatalf("expected ErrInvalidRequest, got %v", err)
					}
				} else if err == nil || !strings.Contains(err.Error(), "parse hh:mm") {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != tt.wantLen {
				t.Fatalf("expected %d slots, got %d", tt.wantLen, len(got))
			}
		})
	}
}

func TestNormalizeDays(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   []int
		want    []int
		wantErr error
	}{
		{name: "empty", input: nil, wantErr: ErrInvalidRequest},
		{name: "invalid low", input: []int{0}, wantErr: ErrInvalidRequest},
		{name: "invalid high", input: []int{8}, wantErr: ErrInvalidRequest},
		{name: "dedup", input: []int{1, 1, 2}, want: []int{1, 2}},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := normalizeDays(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
			if tt.wantErr != nil {
				return
			}
			if len(got) != len(tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}

func sgDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
