package quality

import "testing"

// These cases are deterministic calibration anchors for the scoring model.
// They are not a substitute for live AI evaluation, but they guard the
// weighting/cap behavior against regressions.
func TestCalibrationCases(t *testing.T) {
	cases := []struct {
		name  string
		dims  DimensionScores
		codes []string
		min   float64
		max   float64
	}{
		{"excellent natural compound", DimensionScores{9.2, 9.0, 9.1, 9.0, 8.8, 9.0}, nil, 8.9, 9.2},
		{"ordinary keyword compound", DimensionScores{7.5, 6.8, 6.5, 6.0, 7.0, 6.5}, []string{"keyword_stuffing"}, 6.5, 7.0},
		{"obscure abbreviation", DimensionScores{8.0, 4.5, 5.5, 5.0, 8.5, 5.5}, []string{"obscure_abbreviation"}, 5.0, 7.0},
		{"deliberate misspelling", DimensionScores{7.0, 6.0, 6.5, 4.0, 7.0, 6.0}, []string{"deliberate_misspelling"}, 5.0, 7.0},
		{"brand confusion", DimensionScores{8.0, 7.0, 7.5, 7.0, 8.0, 3.0}, []string{"brand_confusion"}, 0, 5.0},
	}
	for _, tc := range cases {
		weighted := Weighted(tc.dims)
		capScore, _ := Cap(tc.codes)
		final := Final(weighted, capScore)
		if final < tc.min || final > tc.max {
			t.Fatalf("%s: final %.1f outside [%.1f, %.1f]", tc.name, final, tc.min, tc.max)
		}
	}
}

func TestRecommendationNeverInflates(t *testing.T) {
	if Recommendation(true, 8.9) != "备选" {
		t.Fatal("8.9 must not be recommended as high score")
	}
	if Recommendation(true, 9.0) != "推荐" {
		t.Fatal("9.0 should be recommendation threshold")
	}
	if Recommendation(false, 9.9) != "淘汰" {
		t.Fatal("unqualified domain must be eliminated")
	}
}
