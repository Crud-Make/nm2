package conversa

import (
	"slices"
	"testing"
)

func TestLinksDe(t *testing.T) {
	got := linksDe("veja https://a.com/x?y=1, e (http://b.org/p). fim")
	if want := []string{"https://a.com/x?y=1", "http://b.org/p"}; !slices.Equal(got, want) {
		t.Fatalf("linksDe = %v, quero %v", got, want)
	}
}
