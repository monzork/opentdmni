package pdf_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/go-pdf/fpdf"

	"opentdmni/internal/domain/division"
	"opentdmni/internal/domain/event"
	"opentdmni/internal/domain/player"
	"opentdmni/internal/infrastructure/pdf"
)

// An unsplit event draws one open field from several Elo bands: the report
// must show one podium and one bracket, not one per band.
func TestBuildTournamentPdfContent_UnsplitEventIsOneOpenField(t *testing.T) {
	a := &player.Player{ID: "a", FirstName: "Ana", LastName: "Alta", SinglesElo: 2000}
	b := &player.Player{ID: "b", FirstName: "Beto", LastName: "Bajo", SinglesElo: 900}
	ev := &event.Event{
		Name: "41+", Type: "singles", Format: "elimination", Status: event.StatusFinished,
		SkipDivisionSplit: true,
		Participants:      []*player.Player{a, b},
		Matches: []event.Match{{Stage: "final", Status: event.StatusFinished, WinnerTeam: "A",
			TeamA: []*player.Player{a}, TeamB: []*player.Player{b}}},
	}
	ev.Metrics = &event.TournamentMetrics{DivisionMetrics: map[string]event.DivisionMetric{"default": {}, "open": {}}}
	upper := int16(1500)
	divs := []*division.Division{
		{ID: "hi", Name: "First", Category: "both", MinElo: 1501},
		{ID: "lo", Name: "Second", Category: "both", MinElo: 1, MaxElo: &upper},
	}

	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetCompression(false)
	pdf.BuildTournamentPdfContent(doc, ev, divs, func(s string) string { return s }, "en")
	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		t.Fatal(err)
	}
	out := buf.String()

	for _, band := range []string{"FIRST", "SECOND"} {
		if strings.Contains(out, band) {
			t.Errorf("report splits an unsplit event into the %s band", band)
		}
	}
	if strings.Contains(out, "Metrics by Division") {
		t.Error("report breaks an unsplit event's metrics down by division")
	}
	for _, want := range []string{"ANA ALTA", "BETO BAJO", "OPEN BRACKET"} {
		if !strings.Contains(out, want) {
			t.Errorf("report is missing %q", want)
		}
	}
}
