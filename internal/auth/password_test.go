package auth

import "testing"

func TestHashPassword(t *testing.T) {
	const expected = "$argon2id$v=19$m=32,t=1,p=1$xuAtxHqplj/93N0SuqTO3g$uzUaeqRb+sHLiUjz2wyCHg"

	actual, _ := HashPassword("superSecret")
	if actual != expected {
		t.Errorf("expected %s, got %s", expected, actual)
	}

}
