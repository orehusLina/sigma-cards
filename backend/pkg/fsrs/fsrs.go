// Package fsrs implements a lightweight DSR scheduler based on FSRS.
package fsrs

import (
	"math"
	"time"
)

// Card states
const (
	StateNew        = 0
	StateLearning   = 1
	StateReview     = 2
	StateRelearning = 3
)

// Ratings
const (
	RatingAgain = 1
	RatingHard  = 2
	RatingGood  = 3
	RatingEasy  = 4
)

const (
	factor      = 19.0 / 81.0
	rTarget     = 0.9 // desired retention
	decayFactor = -0.5
)

// Initial stability by rating (S0).
var initStability = map[int]float64{
	RatingAgain: 0.4,
	RatingHard:  1.18,
	RatingGood:  3.44,
	RatingEasy:  9.03,
}

// Stability multiplier (w) by rating for the simplified stability update.
var stabilityW = map[int]float64{
	RatingHard: 1.1,
	RatingGood: 1.0,
	RatingEasy: 1.3,
}

// CardState holds the mutable state of a card for a user.
type CardState struct {
	State      int
	Stability  float64
	Difficulty float64
	Reps       int
	Lapses     int
}

// ReviewResult is returned after computing a review.
type ReviewResult struct {
	NewState   int
	Stability  float64
	Difficulty float64
	Reps       int
	Lapses     int
	NextDue    time.Time
}

// Retrievability returns R(t, S), the probability of recall after t days.
func Retrievability(elapsedDays, stability float64) float64 {
	if stability <= 0 {
		return 0
	}
	return math.Pow(1+factor*elapsedDays/stability, decayFactor)
}

// initialDifficulty computes D0 based on first rating.
func initialDifficulty(rating int) float64 {
	d := 4.072 - 0.92*float64(rating-1)
	return clampD(d)
}

// nextDifficulty applies the difficulty update rule.
func nextDifficulty(d float64, rating int) float64 {
	delta := -0.206*float64(rating-3) - 0.1*(d-4.072)
	return clampD(d + delta)
}

func clampD(d float64) float64 {
	if d < 1 {
		return 1
	}
	if d > 10 {
		return 10
	}
	return d
}

// nextStability computes S' for a Good/Hard/Easy rating on a Review card.
func nextStability(s, d float64, r float64, rating int) float64 {
	w, ok := stabilityW[rating]
	if !ok {
		w = 1.0
	}
	// S' = S * (e^(0.9*ln(w)) * (11-D) * S^(-0.228) * (e^(0.072*(1-R)) - 1) + 1)
	part1 := math.Exp(0.9 * math.Log(w))
	part2 := (11 - d) * math.Pow(s, -0.228)
	part3 := math.Exp(0.072*(1-r)) - 1
	return s * (part1*part2*part3 + 1)
}

// nextInterval computes the interval in days at 90% retention target.
func nextInterval(stability float64) int {
	// I = floor(S/FACTOR * (R_target^(1/DECAY) - 1))
	days := math.Floor(stability / factor * (math.Pow(rTarget, 1/decayFactor) - 1))
	if days < 1 {
		days = 1
	}
	return int(days)
}

// Schedule computes the next state and due date after a review.
func Schedule(state CardState, rating int, lastReview time.Time, now time.Time) ReviewResult {
	var res ReviewResult
	res.Reps = state.Reps
	res.Lapses = state.Lapses

	switch state.State {
	case StateNew:
		// First review: assign initial stability and difficulty.
		res.Stability = initStability[rating]
		res.Difficulty = initialDifficulty(rating)

		if rating == RatingAgain {
			res.NewState = StateLearning
			res.NextDue = now.Add(1 * time.Minute)
		} else { // Hard/Good/Easy
			res.NewState = StateReview
			days := nextInterval(res.Stability)
			res.NextDue = now.AddDate(0, 0, days)
		}
		res.Reps++

	case StateLearning, StateRelearning:
		res.Difficulty = state.Difficulty
		if state.Difficulty == 0 {
			res.Difficulty = initialDifficulty(rating)
		}
		res.Stability = initStability[rating]

		if rating == RatingAgain {
			res.NewState = state.State
			res.NextDue = now.Add(1 * time.Minute)
		} else if rating == RatingGood || rating == RatingHard {
			res.NewState = StateReview
			days := nextInterval(res.Stability)
			res.NextDue = now.AddDate(0, 0, days)
		} else { // Easy
			res.NewState = StateReview
			days := nextInterval(res.Stability)
			if days < 4 {
				days = 4
			}
			res.NextDue = now.AddDate(0, 0, days)
		}
		res.Reps++

	case StateReview:
		// Compute elapsed since last review.
		elapsed := now.Sub(lastReview).Hours() / 24
		if elapsed < 0 {
			elapsed = 0
		}
		r := Retrievability(elapsed, state.Stability)

		res.Difficulty = nextDifficulty(state.Difficulty, rating)
		if rating == RatingAgain {
			// Lapse
			res.NewState = StateRelearning
			res.Stability = initStability[RatingAgain]
			res.Lapses++
			res.NextDue = now.Add(10 * time.Minute)
		} else {
			res.NewState = StateReview
			res.Stability = nextStability(state.Stability, state.Difficulty, r, rating)
			days := nextInterval(res.Stability)
			res.NextDue = now.AddDate(0, 0, days)
		}
		res.Reps++
	}

	return res
}

