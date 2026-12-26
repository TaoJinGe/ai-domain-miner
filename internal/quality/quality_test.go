package quality

import "testing"

func TestHardRules(t *testing.T) {
	rules := RuleSet{Suffixes: []string{".com"}, MinLength: 3, MaxLength: 10, AllowDigits: false, AllowHyphen: false}
	if got := Validate("goodname.com", rules); !got.Qualified {
		t.Fatalf("expected qualified: %+v", got)
	}
	if got := Validate("toolongname.com", rules); got.Qualified || got.Reason == "" {
		t.Fatalf("length must disqualify: %+v", got)
	}
	if got := Validate("bad1.com", rules); got.Qualified {
		t.Fatalf("digit must disqualify: %+v", got)
	}
	if got := Validate("bad-name.com", rules); got.Qualified {
		t.Fatalf("hyphen must disqualify: %+v", got)
	}
	if got := Validate("good.net", rules); got.Qualified {
		t.Fatalf("suffix must disqualify: %+v", got)
	}
}

func TestWeightedAndCaps(t *testing.T) {
	d := DimensionScores{BusinessFit: 9, UserClarity: 9, Memorability: 9, Language: 9, Brevity: 9, BrandPotential: 9}
	if got := Weighted(d); got < 8.99 || got > 9.01 {
		t.Fatalf("weighted = %v", got)
	}
	capScore, reasons := Cap([]string{"keyword_stuffing", "meaningless_suffix"})
	if capScore != 6.5 || len(reasons) != 2 {
		t.Fatalf("cap = %v reasons=%v", capScore, reasons)
	}
	if got := Final(9.5, capScore); got != 6.5 {
		t.Fatalf("final = %v", got)
	}
	if Level(9.3) != "优秀" || Level(7.2) != "普通" {
		t.Fatal("unexpected levels")
	}
}
