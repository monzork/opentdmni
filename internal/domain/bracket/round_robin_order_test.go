package bracket_test

import (
	"fmt"
	"testing"

	"opentdmni/internal/domain/bracket"
)

func TestRoundRobinOrder_FourPlayersFollowsITTFOrder(t *testing.T) {
	// Seeds are 1-based in the expectation; pairs are 0-based indexes.
	want := []string{"1-4 r1", "2-3 r1", "1-3 r2", "2-4 r2", "1-2 r3", "3-4 r3"}
	got := bracket.RoundRobinOrderForTest(4)
	if len(got) != len(want) {
		t.Fatalf("got %d pairs, want %d: %+v", len(got), len(want), got)
	}
	for i, p := range got {
		if s := fmt.Sprintf("%d-%d r%d", p.I+1, p.J+1, p.Round); s != want[i] {
			t.Errorf("pair %d = %s, want %s", i, s, want[i])
		}
	}
}

func TestRoundRobinOrder_ThreePlayersTopSeedsMeetLast(t *testing.T) {
	want := []string{"2-3 r1", "1-3 r2", "1-2 r3"}
	got := bracket.RoundRobinOrderForTest(3)
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i, p := range got {
		if s := fmt.Sprintf("%d-%d r%d", p.I+1, p.J+1, p.Round); s != want[i] {
			t.Errorf("pair %d = %s, want %s", i, s, want[i])
		}
	}
}

func TestRoundRobinOrder_EveryPairOnceAndOneMatchPerRound(t *testing.T) {
	for n := 0; n <= 9; n++ {
		pairs := bracket.RoundRobinOrderForTest(n)
		if want := n * (n - 1) / 2; len(pairs) != want {
			t.Fatalf("n=%d: got %d pairs, want %d", n, len(pairs), want)
		}
		seen := map[[2]int]bool{}
		perRound := map[int]map[int]bool{}
		lastRound := 0
		for _, p := range pairs {
			if p.I >= p.J || p.J >= n {
				t.Fatalf("n=%d: bad pair %+v", n, p)
			}
			if seen[[2]int{p.I, p.J}] {
				t.Fatalf("n=%d: duplicate pair %+v", n, p)
			}
			seen[[2]int{p.I, p.J}] = true
			if p.Round < lastRound {
				t.Fatalf("n=%d: rounds out of order at %+v", n, p)
			}
			lastRound = p.Round
			if perRound[p.Round] == nil {
				perRound[p.Round] = map[int]bool{}
			}
			if perRound[p.Round][p.I] || perRound[p.Round][p.J] {
				t.Fatalf("n=%d: player plays twice in round %d", n, p.Round)
			}
			perRound[p.Round][p.I], perRound[p.Round][p.J] = true, true
		}
		if n >= 2 {
			last := pairs[len(pairs)-1]
			found := false
			for _, p := range pairs {
				if p.Round == last.Round && p.I == 0 && p.J == 1 {
					found = true
				}
			}
			if !found {
				t.Errorf("n=%d: seeds 1 and 2 should meet in the last round", n)
			}
		}
	}
}
