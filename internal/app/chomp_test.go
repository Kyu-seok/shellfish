package app_test

import (
	"testing"
	"time"

	"github.com/Kyu-seok/shellfish/internal/app"
)

// A Chomp rises ChompRise × ChompLife, about 1.4 rows, before it is gone, so
// these tests ask it to rise one row, where a meal's heart rose two.
func TestAChompPopsUpInPlaceOfAHeartWhenTheFishEats(t *testing.T) {
	t.Parallel()
	h := hungerAfter(t, 12*time.Hour) // Hungry, and still Hungry after a pellet
	h.click(h.across(), 10)           // mid-water, so there is room above

	_, frames := h.meal(30 * time.Second)
	for i, frame := range frames[:len(frames)-1] {
		if chompWords.MatchString(frame) {
			t.Fatalf("a Chomp showed at frame %d, before the Fish ate:\n%s", i, frame)
		}
	}
	word, first := h.firstChomp()
	if word != "nom nom" {
		t.Errorf("a Hungry Fish's Chomp says %q, want %q", word, "nom nom")
	}

	highest, faded := first.row, false
	for range int(3 * time.Second / app.FrameInterval) {
		if got := h.count(heart); got != 0 {
			t.Fatalf("a heart showed after the meal, want only the Chomp:\n%s", h.screen())
		}
		if words, at := chomps(h.view()); len(words) > 0 {
			highest = min(highest, at[0].row)
		}
		for _, row := range h.rawView() {
			faded = faded || faintChomp.MatchString(row)
		}
		h.advance(app.FrameInterval)
	}
	if highest >= first.row {
		t.Errorf("the Chomp started on row %d and rose no higher", first.row)
	}
	if !faded {
		t.Error("the Chomp never faded")
	}
	if words, _ := chomps(h.view()); len(words) > 0 {
		t.Errorf("the Chomp is still there 3 seconds after the meal:\n%s", h.screen())
	}
}

// The word fits the Mood the Fish was in as it ate, even when the bite
// changes its Mood.
func TestTheChompFitsTheMoodTheFishAteIn(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		after time.Duration
		food  string
		want  string
		mood  string // its Mood after the bite
	}{
		{"Content", 6 * time.Hour, "1", "nom", "Content"},
		{"Hungry", 12 * time.Hour, "1", "nom nom", "Hungry"},
		{"Starving", 26 * time.Hour, "1", "CHOMP!", "Starving"},
		{"Starving until the bite", 22 * time.Hour, "3", "CHOMP!", "Hungry"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := hungerAfter(t, tc.after)
			h.press(tc.food)
			h.click(h.across(), 10)
			h.meal(30 * time.Second)
			if word, _ := h.firstChomp(); word != tc.want {
				t.Errorf("the Chomp says %q, want %q:\n%s", word, tc.want, h.screen())
			}
			if got := h.fishMood(); got != tc.mood {
				t.Errorf("after the bite the Fish is %s, want %s", got, tc.mood)
			}
		})
	}
}

// A new Chomp takes the place of one still showing, so a handful of Food
// shows one word at a time.
func TestOnlyOneChompShowsAtATime(t *testing.T) {
	t.Parallel()
	h := hungerAfter(t, 26*time.Hour) // Starving, so it eats one piece after another
	col := h.across()
	for i := range 3 {
		h.click(col-i, 10)
	}
	h.meal(30 * time.Second)
	h.firstChomp()
	// The next piece is a cell away, so the Fish eats it while the first
	// Chomp is still showing.
	frames, ok := h.eats(time.Second)
	if !ok {
		t.Fatalf("the Fish didn't eat a second piece within a second of the first:\n%s", h.screen())
	}
	frames = append(frames, h.screen())
	for i, frame := range frames {
		if n := len(chompWords.FindAllString(frame, -1)); n > 1 {
			t.Fatalf("%d Chomps showed at frame %d after the first meal, want 1:\n%s", n, i, frame)
		}
	}
	if words, _ := chomps(h.view()); len(words) != 1 {
		t.Errorf("just after the second meal %d Chomps show, want 1:\n%s", len(words), h.screen())
	}
}

// A Fish eating by a wall shows its whole Chomp, slid away from the wall.
func TestTheChompStaysInsideTheTankByTheWalls(t *testing.T) {
	t.Parallel()
	for _, col := range []int{0, 79} {
		h := hungerAfter(t, 12*time.Hour)
		h.click(col, h.bottom())
		h.meal(40 * time.Second)
		word, at := h.firstChomp()
		if word != "nom nom" || at.col < 0 || at.col+len(word) > 80 {
			t.Errorf("Food eaten in column %d showed %q at column %d, want all of %q inside the Tank:\n%s",
				col, word, at.col, "nom nom", h.screen())
		}
	}
}

// In a Tank so shallow that the Fish eats just under the surface, its Chomp
// stays in the water, below the surface, for its whole life.
func TestTheChompStaysBelowTheSurface(t *testing.T) {
	t.Parallel()
	h := hungerAfter(t, 12*time.Hour)
	h.resize(80, app.MinTankHeight)
	// Just under the surface, right above the Fish, so it rises to eat it.
	h.click(h.eye().col, waterTop)
	if got := h.count(pellet); got != 1 {
		t.Fatalf("the Tank holds %d pellets, want 1:\n%s", got, h.screen())
	}
	h.meal(40 * time.Second)
	seen := false
	for range int(2 * time.Second / app.FrameInterval) {
		words, at := chomps(h.view())
		for i, w := range words {
			seen = true
			if at[i].row < waterTop || w != "nom nom" {
				t.Fatalf("the Chomp showed %q on row %d, want all of %q in the water, from row %d:\n%s",
					w, at[i].row, "nom nom", waterTop, h.screen())
			}
		}
		h.advance(app.FrameInterval)
	}
	if !seen {
		t.Fatalf("no Chomp after the Fish ate:\n%s", h.screen())
	}
}

// noticeTwins are twin Fish that are both given the same piece of Food. One
// is Patted as the Food lands, so it wiggles; the other's Hand only moves to
// the same place.
func noticeTwins(t *testing.T, after time.Duration) (fed, patted *harness) {
	t.Helper()
	fed, patted = twins(t, after)
	fed.click(fed.across(), 10)
	patted.click(patted.across(), 10)
	patOne(fed, patted)
	return fed, patted
}

// On first noticing Food, a Fish that isn't Starving wiggles with joy, just
// as a Pat makes it wiggle: its tail moves like its twin's that was Patted.
// Without the wiggle on noticing, the twins' tails differ: the Starving twins
// below show it.
func TestTheFishWigglesWhenItNoticesFood(t *testing.T) {
	t.Parallel()
	for _, after := range []time.Duration{6 * time.Hour, 12 * time.Hour} { // Content and Hungry
		fed, patted := noticeTwins(t, after)
		if !tailsMatch(fed, patted, 600*time.Millisecond) {
			t.Errorf("after %v, a Fish noticing Food swished its tail unlike its Patted twin: want it to wiggle too", after)
		}
	}
}

// A Starving Fish just dashes at Food, without a wiggle: its tail moves
// unlike its twin's that was Patted.
func TestAStarvingFishDoesNotWiggleWhenItNoticesFood(t *testing.T) {
	t.Parallel()
	fed, patted := noticeTwins(t, 26*time.Hour)
	if tailsMatch(fed, patted, 600*time.Millisecond) {
		t.Error("a Starving Fish noticing Food swished its tail like its Patted twin: want no wiggle")
	}
}

// Once going for Food, the Fish doesn't wiggle again as it moves on to the
// next piece: its tail moves unlike its twin's that is Patted as it does.
func TestTheFishWigglesOnlyOnFirstNoticingFood(t *testing.T) {
	t.Parallel()
	fed, patted := twins(t, 12*time.Hour)
	for _, h := range []*harness{fed, patted} {
		col := h.across()
		h.click(col, 10)
		h.click(col-3, 10)
	}
	before := readSave(t, fed.dataDir).Hunger
	for range int(30 * time.Second / app.FrameInterval) {
		fed.advance(app.FrameInterval)
		patted.advance(app.FrameInterval)
		if readSave(t, fed.dataDir).Hunger < before {
			break
		}
	}
	if got := fed.count(pellet); got != 1 {
		t.Fatalf("after the first meal the Tank holds %d pellets, want 1:\n%s", got, fed.screen())
	}
	patOne(fed, patted)
	if tailsMatch(fed, patted, 600*time.Millisecond) {
		t.Error("moving on to the next pellet, the Fish swished its tail like its Patted twin: want no new wiggle")
	}
}

// A resize while the Fish is going for Food doesn't make it notice the Food
// afresh and wiggle again.
func TestAResizeDoesNotMakeTheFishWiggleAgain(t *testing.T) {
	t.Parallel()
	fed, patted := twins(t, 12*time.Hour)
	for _, h := range []*harness{fed, patted} {
		h.click(h.across(), h.bottom())
		h.advance(time.Second) // past the wiggle on noticing it
		h.resize(80, 24)
	}
	patOne(fed, patted)
	if tailsMatch(fed, patted, 600*time.Millisecond) {
		t.Error("after a resize, the Fish going for Food swished its tail like its Patted twin: want no new wiggle")
	}
}
