package zset

import (
	"math/rand"
	"testing"
)

func randomZSet(rng *rand.Rand) ZSet[int] {
	z := ZSet[int]{}
	for i := 0; i < rng.Intn(8); i++ {
		z.Add(rng.Intn(6), rng.Intn(7)-3)
	}
	return z
}

func TestAddDropsZeroWeights(t *testing.T) {
	z := ZSet[string]{}
	z.Add("a", 2)
	z.Add("a", -2)
	z.Add("b", 0)
	if len(z) != 0 {
		t.Fatalf("expected empty Z-set, got %v", z)
	}
}

func TestAlgebraLaws(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 2000; i++ {
		a, b, c := randomZSet(rng), randomZSet(rng), randomZSet(rng)
		if !Equal(Plus(a, b), Plus(b, a)) {
			t.Fatalf("plus not commutative: %v %v", a, b)
		}
		if !Equal(Plus(Plus(a, b), c), Plus(a, Plus(b, c))) {
			t.Fatalf("plus not associative: %v %v %v", a, b, c)
		}
		if len(Plus(a, Neg(a))) != 0 {
			t.Fatalf("a + (-a) should be empty: %v", a)
		}
		if !Equal(Minus(Plus(a, b), b), a) {
			t.Fatalf("(a + b) - b should equal a: %v %v", a, b)
		}
	}
}

func TestStringIsDeterministic(t *testing.T) {
	z := ZSet[string]{"b": -1, "a": 2}
	if got, want := z.String(), "{a:+2, b:-1}"; got != want {
		t.Fatalf("got %s want %s", got, want)
	}
}
