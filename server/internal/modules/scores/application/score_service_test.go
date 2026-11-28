package application

import "testing"

func TestCalculateRewards(t *testing.T) {
	cases := []struct {
		name      string
		score     int
		wantXP    int
		wantCoins int
	}{
		{name: "zero score", score: 0, wantXP: 0, wantCoins: 0},
		{name: "negative score", score: -10, wantXP: 0, wantCoins: 0},
		{name: "low positive score gets minimums", score: 15, wantXP: 5, wantCoins: 1},
		{name: "mid score", score: 1000, wantXP: 100, wantCoins: 20},
		{name: "high score hits caps", score: 50000, wantXP: 500, wantCoins: 100},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			xp, coins := CalculateRewards(tc.score)
			if xp != tc.wantXP || coins != tc.wantCoins {
				t.Errorf("CalculateRewards(%d) = (%d, %d), want (%d, %d)", tc.score, xp, coins, tc.wantXP, tc.wantCoins)
			}
		})
	}
}
