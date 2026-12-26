package miner

import "testing"

func TestLengthHint(t *testing.T) {
	cases := []struct {
		prompt string
		want   int
		ok     bool
	}{
		{"把四位数的比如cccc.cc生成出来", 4, true},
		{"前缀必须4位", 4, true},
		{"只要 5 个字母的前缀", 5, true},
		{"前缀必须保持3个c", 0, false},
		{"十四位以内", 14, true},
		{"二十位", 20, true},
		{"十位", 10, true},
		{"没有任何长度要求", 0, false},
		{"三位数太短，不要", 3, true},
	}
	for _, tc := range cases {
		got, ok := lengthHint(tc.prompt)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Fatalf("lengthHint(%q) = (%d,%v), want (%d,%v)", tc.prompt, got, ok, tc.want, tc.ok)
		}
	}
}
