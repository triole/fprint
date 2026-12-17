package figure

import "testing"

func TestNewFontIsCached(t *testing.T) {
	first := newFont("big")
	second := newFont("big")
	if len(first.letters) == 0 || len(second.letters) == 0 {
		t.Fatal("expected parsed font letters")
	}
	if &first.letters[0][0] != &second.letters[0][0] {
		t.Fatal("expected newFont to return the cached font")
	}
}
