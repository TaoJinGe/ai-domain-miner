package domain

import "testing"

func testConstraints() Constraints {
	return Constraints{Suffixes: []string{".com"}, MinPrefixLen: 2, MaxPrefixLen: 10}
}

func TestNormalize(t *testing.T) {
	got, err := Normalize(" Example.COM ", testConstraints())
	if err != nil {
		t.Fatal(err)
	}
	if got.Full != "example.com" || got.Prefix != "example" || got.LabelLen != 7 || got.LetterLen != 7 {
		t.Fatalf("unexpected normalized value: %+v", got)
	}
}

func TestNormalizeRejectsRules(t *testing.T) {
	cases := []string{"a.com", "example.net", "verylongdomain.com", "bad_domain.com", "-bad.com"}
	for _, raw := range cases {
		if _, err := Normalize(raw, testConstraints()); err == nil {
			t.Errorf("expected %q to be rejected", raw)
		}
	}
}

func TestNormalizeDigitsAndHyphens(t *testing.T) {
	c := testConstraints()
	if _, err := Normalize("fin2ance.com", c); err == nil {
		t.Fatal("digits should be rejected")
	}
	c.AllowDigits = true
	if got, err := Normalize("fin2ance.com", c); err != nil || got.Full != "fin2ance.com" {
		t.Fatalf("digits should be allowed: %v %+v", err, got)
	}
	if _, err := Normalize("fin-tech.com", c); err == nil {
		t.Fatal("hyphen should be rejected")
	}
	c.AllowHyphens = true
	if got, err := Normalize("fin-tech.com", c); err != nil || got.Prefix != "fin-tech" {
		t.Fatalf("hyphen should be allowed: %v %+v", err, got)
	}
}

func TestNormalizeIDN(t *testing.T) {
	c := testConstraints()
	c.MaxPrefixLen = 30
	got, err := Normalize("例子.com", c)
	if err != nil {
		t.Fatal(err)
	}
	if got.Prefix != "xn--fsqu00a" {
		t.Fatalf("unexpected punycode: %+v", got)
	}
}

func TestCleanAndExtract(t *testing.T) {
	if got := Clean("https://Example.com/path?q=1"); got != "example.com" {
		t.Fatalf("clean got %q", got)
	}
	items := Extract("候选：alpha.com，beta.io; alpha.com")
	if len(items) != 2 || items[0] != "alpha.com" || items[1] != "beta.io" {
		t.Fatalf("unexpected extract: %#v", items)
	}
}
