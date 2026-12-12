package event

import (
	"testing"

	eventdomain "opentdmni/internal/domain/event"
	playerDomain "opentdmni/internal/domain/player"
)

func TestBuildBoardCards_GroupMatchesQueuedInITTFRoundOrder(t *testing.T) {
	ps := []*playerDomain.Player{
		{ID: "s1", FirstName: "One", LastName: "A", SinglesElo: 1400},
		{ID: "s2", FirstName: "Two", LastName: "B", SinglesElo: 1300},
		{ID: "s3", FirstName: "Three", LastName: "C", SinglesElo: 1200},
		{ID: "s4", FirstName: "Four", LastName: "D", SinglesElo: 1100},
	}
	ev := &eventdomain.Event{
		ID:           "e1",
		Type:         "singles",
		Format:       "groups_elimination",
		SkipElo:      true,
		Status:       "in_progress",
		Participants: ps,
		Groups: []eventdomain.Group{
			{ID: "g1", Name: "Group A", Players: ps},
		},
		// s2 vs s3 already created but not started: it still gets round 1.
		Matches: []eventdomain.Match{
			{ID: "m23", Status: "scheduled", Stage: "group", TeamA: []*playerDomain.Player{ps[1]}, TeamB: []*playerDomain.Player{ps[2]}},
		},
	}

	scheduled, _, _ := BuildBoardCards(ev, nil)
	if len(scheduled) != 6 {
		t.Fatalf("expected 6 scheduled group cards, got %d: %+v", len(scheduled), scheduled)
	}
	key := func(c BoardCard) string { return groupRoundKey(c.P1Id, c.P2Id) }
	wantRound := map[string]int{
		groupRoundKey("s1", "s4"): 1, groupRoundKey("s2", "s3"): 1,
		groupRoundKey("s1", "s3"): 2, groupRoundKey("s2", "s4"): 2,
		groupRoundKey("s1", "s2"): 3, groupRoundKey("s3", "s4"): 3,
	}
	for _, c := range scheduled {
		if c.GroupRound != wantRound[key(c)] {
			t.Errorf("%s: GroupRound = %d, want %d", key(c), c.GroupRound, wantRound[key(c)])
		}
	}
	// The queue never plays a later round before an earlier one.
	for i := 1; i < len(scheduled); i++ {
		if scheduled[i].GroupRound < scheduled[i-1].GroupRound {
			t.Errorf("queue out of round order at %d: %+v", i, scheduled)
		}
	}
}

func TestEarlierGroupRound_IgnoresCardsWithoutRound(t *testing.T) {
	if earlierGroupRound(BoardCard{GroupRound: 0}, BoardCard{GroupRound: 2}) {
		t.Error("a card without a group round must not sort earlier")
	}
	if !earlierGroupRound(BoardCard{GroupRound: 1}, BoardCard{GroupRound: 2}) {
		t.Error("round 1 should come before round 2")
	}
}

func TestSortByTableNumber_AscendingWithUnassignedLast(t *testing.T) {
	n := func(v int) *int { return &v }
	cards := []BoardCard{
		{MatchID: "none1"},
		{MatchID: "t10", TableNumber: n(10)},
		{MatchID: "t2", TableNumber: n(2)},
		{MatchID: "none2"},
		{MatchID: "t1", TableNumber: n(1)},
	}
	SortByTable(cards)
	want := []string{"t1", "t2", "t10", "none1", "none2"}
	for i, c := range cards {
		if c.MatchID != want[i] {
			t.Fatalf("order = %v, want %v", cards, want)
		}
	}
}

func TestBuildBoardCards_InProgressSortedByTable(t *testing.T) {
	n := func(v int) *int { return &v }
	ps := []*playerDomain.Player{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	ev := &eventdomain.Event{
		ID: "e1", Type: "singles", Format: "round_robin", Status: "in_progress", SkipElo: true,
		Participants: ps,
		Matches: []eventdomain.Match{
			{ID: "m7", Status: "in_progress", Stage: "group", TableNumber: n(7), TeamA: ps[:1], TeamB: ps[1:2]},
			{ID: "m3", Status: "in_progress", Stage: "group", TableNumber: n(3), TeamA: ps[2:3], TeamB: ps[3:4]},
		},
	}
	_, inProgress, _ := BuildBoardCards(ev, nil)
	if len(inProgress) != 2 || inProgress[0].MatchID != "m3" || inProgress[1].MatchID != "m7" {
		t.Fatalf("in-progress not sorted by table: %+v", inProgress)
	}
}
