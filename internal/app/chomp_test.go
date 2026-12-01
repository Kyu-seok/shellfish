package app_test

import (
	"testing"
	"time"

	"github.com/Kyu-seok/shellfish/internal/app"
)

// feedAcross drops a piece of the selected Food mid-water, across the Tank
// from the Fish, so there is room above where it eats.
func feedAcross(h *harness) {
	h.t.Helper()
	s, ok := findFish(h.rawView())
	if !ok {
		h.t.Fatalf("no Fish in the Tank:\n%s", h.screen())
	}
	col := 5
	if s.left < 40 {
		col = 74
	}
	h.click(col, 10)
}

// firstChomp advances a frame at a time, up to 5 frames, until a Chomp
// shows, and fails the test if none does.
func firstChomp(h *harness) (word string, at cell) {
	h.t.Helper()
	for range 5 {
		if words, cells := chomps(h.view()); len(words) > 0 {
			return words[0], cells[0]
		}
		h.advance(app.FrameInterval)
	}
	h.t.Fatalf("no Chomp after the Fish ate:\n%s", h.screen())
	return "", cell{}
}

func TestAChompPopsUpInPlaceOfAHeartWhenTheFishEats(t *testing.T) {
	t.Parallel()
	h := hungerAfter(t, 12*time.Hour) // Hungry, and still Hungry after a pellet
	feedAcross(h)

	_, frames := h.meal(30 * time.Second)
	for i, frame := range frames[:len(frames)-1] {
		if chompWords.MatchString(frame) {
			t.Fatalf("a Chomp showed at frame %d, before the Fish ate:\n%s", i, frame)
		}
	}
	word, first := firstChomp(h)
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
			feedAcross(h)
			h.meal(30 * time.Second)
			if word, _ := firstChomp(h); word != tc.want {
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
	s, ok := findFish(h.rawView())
	if !ok {
		t.Fatalf("no Fish in the Tank:\n%s", h.screen())
	}
	col := 5
	if s.left < 40 {
		col = 70
	}
	for i := range 3 {
		h.click(col+i, 10)
	}
	h.meal(30 * time.Second)
	firstChomp(h)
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
		word, at := firstChomp(h)
		if word != "nom nom" || at.col < 0 || at.col+len(word) > 80 {
			t.Errorf("Food eaten in column %d showed %q at column %d, want all of %q inside the Tank:\n%s",
				col, word, at.col, "nom nom", h.screen())
		}
	}
}

// tailsMatch advances a and b together for d, a frame at a time, and
// reports whether their Fish's tails were drawn alike in every frame.
func tailsMatch(t *testing.T, a, b *harness, d time.Duration) bool {
	t.Helper()
	for range int(d / app.FrameInterval) {
		a.advance(app.FrameInterval)
		b.advance(app.FrameInterval)
		sa, okA := a.find(a.rawView())
		sb, okB := b.find(b.rawView())
		if !okA || !okB {
			t.Fatalf("a Fish went missing:\n%s\n\n%s", a.screen(), b.screen())
		}
		if sa.tailLift != sb.tailLift {
			return false
		}
	}
	return true
}

// noticeTwins are twin Fish that are both given the same piece of Food. One
// is Patted as the Food lands, so it wiggles; the other only has the Hand
// moved to the same place, so the wiggle is the only thing that can make
// them differ.
func noticeTwins(t *testing.T, after time.Duration) (fed, patted *harness) {
	t.Helper()
	fed, patted = twins(t, after)
	feedAcross(fed)
	feedAcross(patted)
	s, ok := patted.find(patted.rawView())
	if !ok {
		t.Fatalf("no Fish to pat:\n%s", patted.screen())
	}
	patted.patFish()
	x0, y0, _, _ := eyeArea(patted.species.Art(), patted.body(), s.facingLeft)
	fed.hover(s.left+x0, s.top+y0)
	return fed, patted
}

// On first noticing Food, a Fish that isn't Starving wiggles with joy, just
// as a Pat makes it wiggle: its tail moves like its twin's that was Patted.
func TestTheFishWigglesWhenItNoticesFood(t *testing.T) {
	t.Parallel()
	for _, after := range []time.Duration{6 * time.Hour, 12 * time.Hour} { // Content and Hungry
		fed, patted := noticeTwins(t, after)
		if !tailsMatch(t, fed, patted, 600*time.Millisecond) {
			t.Errorf("after %v, a Fish noticing Food swished its tail unlike its Patted twin: want it to wiggle too", after)
		}
	}
}

// A Starving Fish just dashes at Food, without a wiggle: its tail moves
// unlike its twin's that was Patted.
func TestAStarvingFishDoesNotWiggleWhenItNoticesFood(t *testing.T) {
	t.Parallel()
	fed, patted := noticeTwins(t, 26*time.Hour)
	if tailsMatch(t, fed, patted, 600*time.Millisecond) {
		t.Error("a Starving Fish noticing Food swished its tail like its Patted twin: want no wiggle")
	}
}
