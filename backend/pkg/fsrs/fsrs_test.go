package fsrs

import (
	"testing"
	"time"
)

func TestScheduleStateTransitions(t *testing.T) {
	now := time.Date(2026, time.May, 20, 12, 0, 0, 0, time.UTC)
	last := now.AddDate(0, 0, -3)

	tests := []struct {
		name      string
		state     CardState
		rating    int
		last      time.Time
		wantState int
	}{
		{
			name:      "new again goes to learning",
			state:     CardState{State: StateNew},
			rating:    RatingAgain,
			last:      last,
			wantState: StateLearning,
		},
		{
			name:      "new hard goes to review",
			state:     CardState{State: StateNew},
			rating:    RatingHard,
			last:      last,
			wantState: StateReview,
		},
		{
			name:      "new good goes to review",
			state:     CardState{State: StateNew},
			rating:    RatingGood,
			last:      last,
			wantState: StateReview,
		},
		{
			name:      "new easy goes to review",
			state:     CardState{State: StateNew},
			rating:    RatingEasy,
			last:      last,
			wantState: StateReview,
		},
		{
			name:      "learning again stays learning",
			state:     CardState{State: StateLearning, Difficulty: 4.0},
			rating:    RatingAgain,
			last:      last,
			wantState: StateLearning,
		},
		{
			name:      "learning hard goes to review",
			state:     CardState{State: StateLearning, Difficulty: 4.0},
			rating:    RatingHard,
			last:      last,
			wantState: StateReview,
		},
		{
			name:      "review again goes to relearning",
			state:     CardState{State: StateReview, Stability: 3.44, Difficulty: 4.0},
			rating:    RatingAgain,
			last:      last,
			wantState: StateRelearning,
		},
		{
			name:      "review good stays review",
			state:     CardState{State: StateReview, Stability: 3.44, Difficulty: 4.0},
			rating:    RatingGood,
			last:      last,
			wantState: StateReview,
		},
		{
			name:      "relearning again stays relearning",
			state:     CardState{State: StateRelearning, Difficulty: 4.0},
			rating:    RatingAgain,
			last:      last,
			wantState: StateRelearning,
		},
		{
			name:      "relearning easy goes to review",
			state:     CardState{State: StateRelearning, Difficulty: 4.0},
			rating:    RatingEasy,
			last:      last,
			wantState: StateReview,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := Schedule(tc.state, tc.rating, tc.last, now)
			if got.NewState != tc.wantState {
				t.Fatalf("state mismatch: got=%d want=%d", got.NewState, tc.wantState)
			}
			if !got.NextDue.After(now) {
				t.Fatalf("next due must be in the future: nextDue=%v now=%v", got.NextDue, now)
			}
		})
	}
}

func TestRetrievabilityInvariantAtZeroElapsed(t *testing.T) {
	r := Retrievability(0, 3.44)
	if r != 1 {
		t.Fatalf("expected R(0, S)=1, got %v", r)
	}
}

