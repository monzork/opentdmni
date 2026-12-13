package event

import (
	"testing"

	"opentdmni/internal/domain/division"
	"opentdmni/internal/domain/player"
)

func TestPlacementResultsPaysOwnDivisionInMixedField(t *testing.T) {
	top := int16(2000)
	divisions := []*division.Division{
		{ID: "legacy", Category: "both", Gender: "both", MinElo: 1300, PlacementEloMultiplier: 2},
		{ID: "d1", Category: "both", Gender: "M", MinElo: 2000, PlacementEloMultiplier: 0.5},
		{ID: "d2", Category: "both", Gender: "M", MinElo: 1300, MaxElo: &top, PlacementEloMultiplier: 1},
	}
	a := &player.Player{ID: "a", Gender: "M", SinglesElo: 2353}
	b := &player.Player{ID: "b", Gender: "M", SinglesElo: 1700}
	c := &player.Player{ID: "c", Gender: "M", SinglesElo: 2442}
	d := &player.Player{ID: "d", Gender: "M", SinglesElo: 1000} // in no men's division
	match := func(stage, winner, loser string) Match {
		return Match{MatchType: "singles", Stage: stage, Status: StatusFinished, WinnerTeam: "A",
			TeamA: []*player.Player{{ID: winner}}, TeamB: []*player.Player{{ID: loser}}}
	}
	ev := &Event{
		Type: "singles", Format: "groups_elimination", SkipDivisionSplit: true,
		Participants: []*player.Player{a, b, c, d},
		Matches:      []Match{match("semifinal", "a", "c"), match("semifinal", "b", "d"), match("final", "a", "b")},
	}

	got := PlacementEloBonus(ev, divisions)

	// d keeps the event-level amount.
	for id, want := range map[string]float64{"a": 16, "b": 16, "c": 4, "d": 16} {
		if got[id] != want {
			t.Errorf("%s bonus = %v, want %v", id, got[id], want)
		}
	}
}
