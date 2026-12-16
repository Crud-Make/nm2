package main

import "testing"

func TestDaCaixaDeEntrada(t *testing.T) {
	casos := []struct {
		rotulos []string
		quer    bool
	}{
		{nil, true},
		{[]string{"INBOX", "UNREAD"}, true},
		{[]string{"INBOX", "CATEGORY_PROMOTIONS"}, false},
		{[]string{"INBOX", "CATEGORY_SOCIAL"}, false},
		{[]string{"SPAM"}, false},
		{[]string{"SENT"}, false},
	}
	for _, c := range casos {
		if got := daCaixaDeEntrada(c.rotulos); got != c.quer {
			t.Errorf("daCaixaDeEntrada(%v) = %v, quer %v", c.rotulos, got, c.quer)
		}
	}
}
