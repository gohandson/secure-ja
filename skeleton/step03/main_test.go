package main

import (
	"testing"

	"example.com/securestring"
)

// TestEqual は securestring の New と Equal の基本動作を確認する。入力はすべてダミー。
func TestEqual(t *testing.T) {
	cases := map[string]struct {
		a    string
		b    string
		want bool
	}{
		"一致":   {a: "dummy-password-123", b: "dummy-password-123", want: true},
		"不一致":  {a: "dummy-password-123", b: "different-dummy", want: false},
		"空文字列": {a: "", b: "", want: true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			a := securestring.New(tc.a)
			b := securestring.New(tc.b)
			defer a.Wipe()
			defer b.Wipe()
			if got := a.Equal(b); got != tc.want {
				t.Errorf("Equal = %v, want %v", got, tc.want)
			}
		})
	}
}

// TestWipe は Wipe 後に保持内容が空になることを確認する。
func TestWipe(t *testing.T) {
	cases := map[string]struct {
		in string
	}{
		"ダミー文字列": {in: "dummy-password-123"},
		"空文字列":   {in: ""},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			s := securestring.New(tc.in)
			s.Wipe()
			if got := s.String(); got != "" {
				t.Errorf("Wipe 後は空文字列であるべき: got %q", got)
			}
		})
	}
}
