package figure

import "testing"

func TestNewFontIsCached(t *testing.T) {
	first, err := newFont("big")
	if err != nil {
		t.Fatal(err)
	}
	second, err := newFont("big")
	if err != nil {
		t.Fatal(err)
	}
	if len(first.letters) == 0 || len(second.letters) == 0 {
		t.Fatal("expected parsed font letters")
	}
	if &first.letters[0][0] != &second.letters[0][0] {
		t.Fatal("expected newFont to return the cached font")
	}
}

func TestNewFontMissingReturnsError(t *testing.T) {
	_, err := newFont("doesnotexist")
	if err == nil {
		t.Fatal("expected error for missing font")
	}
	if err.Error() != `font "doesnotexist" does not exist` {
		t.Fatalf("unexpected error: %v", err)
	}
}
