package render

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/Kyu-seok/shellfish/internal/fish"
	"github.com/Kyu-seok/shellfish/internal/tank"
)

// on stands for every colour of a monochrome Fish.
const on = "on"

// drawFish rasterises the Fish f into g, looking as look says right now: each
// cell is split into pixels as its Detail says, and each pixel is sampled
// from the Fish's shapes (ADR 0001).
func drawFish(g grid, look Look, f tank.Fish) {
	art, mood, mono := look.Art, look.Mood, look.Monochrome
	pixelCols, pixelRows := look.Detail.pixels()
	layers := slices.Concat(art.Layers, faceLayers(art, f, mood))
	if mono {
		// A silhouette, with the eye a hole in it so it still reads as a
		// face. A ring of body round the eye closes the hole where the eye
		// is near the edge.
		e := art.Eye
		layers = slices.Concat(art.Layers, []fish.Layer{
			fish.Fill(on, fish.Circle(e.X, e.Y, e.R+details[look.Detail].eyeRing)),
			fish.Fill("", fish.Circle(e.X, e.Y, e.R)),
		})
	}
	// Layers from faceFrom on are the eye and mouth, whose colours come
	// first in a cell. A silhouette has none.
	faceFrom := len(art.Layers)
	if mono {
		faceFrom = len(layers)
	}
	swish := TailSwing * math.Sin(math.Pi*f.Tail)
	cols, rows := int(math.Ceil(art.W)), int(math.Ceil(art.H/2))
	for r := range rows {
		for c := range cols {
			px := make([]string, pixelCols*pixelRows)
			// counts is how many pixels each colour covers, and face how
			// many of them the eye or mouth covers.
			counts, face := map[string]int{}, map[string]int{}
			for j := range pixelRows {
				for i := range pixelCols {
					x := float64(c) + (float64(i)+0.5)/float64(pixelCols)
					if f.FacingLeft {
						x = art.W - x
					}
					y := (float64(r) + (float64(j)+0.5)/float64(pixelRows)) * 2
					col, isFace := sample(layers, faceFrom, x, y, swish, art)
					if mono && col != "" {
						col = on
					}
					px[j*pixelCols+i] = col
					counts[col]++
					if isFace {
						face[col]++
					}
				}
			}
			fg, bg, mask := twoColours(px, counts, face)
			if mask == 0 && bg == "" {
				continue // all clear
			}
			if mono {
				fg, bg = "", ""
			}
			g.paint(f.Col+c, f.Row+r, look.Detail.glyph(mask), fg, bg)
		}
	}
}

// faceLayers are the eye and mouth, drawn over the body, for how the Fish
// looks right now.
func faceLayers(art fish.Art, f tank.Fish, mood fish.Mood) []fish.Layer {
	e := art.Eye
	disc := fish.Circle(e.X, e.Y, e.R)
	var ls []fish.Layer
	if f.MouthOpen {
		ls = append(ls, fish.Fill(MouthColour, fish.Circle(art.MouthX, art.MouthY, MouthRadius)))
	}
	if f.Blinking {
		line := fish.Rect(math.Inf(-1), e.Y-0.2, math.Inf(1), e.Y+0.25)
		return append(ls, fish.Fill(e.Lid, disc), fish.Fill(e.Iris, fish.Both(disc, line)))
	}
	ix, iy := e.X+0.25*e.R, e.Y+0.05*e.R
	if mood == fish.Starving {
		iy += 0.25 * e.R
	}
	ls = append(ls,
		fish.Fill(e.White, disc),
		fish.Fill(e.Iris, fish.Circle(ix, iy, 0.62*e.R)),
		fish.Fill(Highlight, fish.Circle(ix-0.22*e.R, iy-0.25*e.R, 0.22*e.R)),
	)
	above := func(y float64) fish.Shape {
		return fish.Both(disc, fish.Rect(math.Inf(-1), math.Inf(-1), math.Inf(1), y))
	}
	switch mood {
	case fish.Hungry:
		ls = append(ls, fish.Fill(e.Lid, above(e.Y-0.15*e.R)))
	case fish.Starving:
		ls = append(ls,
			fish.Fill(e.Lid, above(e.Y+0.1*e.R)),
			fish.Fill(TearColour, fish.Ellipse(e.X-0.2*e.R, e.Y+e.R+0.7, 0.32, 0.55)),
		)
	}
	return ls
}

// sample is the colour at x, y ("" for clear) of the Fish drawn as art, and
// whether it is the eye's or mouth's: from one of ls from faceFrom on. Its
// tail is swung by swish at its tip: in half-rows up and down for a tail
// behind it, or in cells side to side for one that hangs below it.
func sample(ls []fish.Layer, faceFrom int, x, y, swish float64, art fish.Art) (string, bool) {
	root := art.TailRoot
	for i := len(ls) - 1; i >= 0; i-- {
		l := ls[i]
		sx, sy := x, y
		switch {
		case l.Tail && art.Hangs && y > root:
			sx = x + swish*(y-root)/(art.H-root)
		case l.Tail && !art.Hangs && x < root:
			sy = y + swish*(root-x)/root
		}
		if l.Shape(sx, sy) {
			return l.Colour, i >= faceFrom
		}
	}
	return "", false
}

// twoColours fits a cell's pixels to the two colours a cell can show: the
// two covering the most pixels, the rest taking whichever of them is nearer.
// The eye and mouth come first, by the pixels face says they cover: an eye
// is only about a cell wide, so it must win the cells it covers to show its
// Mood, and the mouth must win its cell to show it open.
// mask has a bit set for each pixel in fg. Clear pixels show the terminal's
// background, so a cell with any has no bg.
func twoColours(px []string, counts, face map[string]int) (fg, bg string, mask int) {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if face[a] != face[b] {
			return face[b] - face[a]
		}
		if counts[a] != counts[b] {
			return counts[b] - counts[a]
		}
		return strings.Compare(a, b)
	})
	fg, bg = keys[0], keys[0]
	if len(keys) > 1 {
		bg = keys[1]
	}
	if fg == "" {
		fg, bg = bg, fg
	}
	for i, col := range px {
		if col != fg && col != bg && distance(col, fg) <= distance(col, bg) {
			col = fg
		}
		if col == fg && fg != "" {
			mask |= 1 << i
		}
	}
	if fg == bg {
		bg = ""
	}
	return fg, bg, mask
}

// distance is how far apart two colours are in RGB, squared. Clear counts
// as a dark terminal.
func distance(a, b string) float64 {
	ar, ag, ab := rgb(a)
	br, bg, bb := rgb(b)
	return (ar-br)*(ar-br) + (ag-bg)*(ag-bg) + (ab-bb)*(ab-bb)
}

func rgb(hex string) (r, g, b float64) {
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 32)
	if err != nil {
		return 16, 16, 16
	}
	return float64(n >> 16 & 0xff), float64(n >> 8 & 0xff), float64(n & 0xff)
}

// sextant is the character with the pixels in mask filled. Bits run left to
// right, top to bottom: top-left 1, top-right 2, middle-left 4 and so on.
func sextant(mask int) rune {
	switch mask {
	case 0:
		return ' '
	case 63:
		return '█'
	case 21:
		return '▌'
	case 42:
		return '▐'
	}
	i := mask - 1
	if mask > 21 {
		i--
	}
	if mask > 42 {
		i--
	}
	return rune(0x1FB00 + i)
}

// FishAt reports whether the Fish in s, looking as look says, is drawn in
// the cell at col, row: whether a click there lands on it.
func FishAt(s tank.Snapshot, look Look, col, row int) bool {
	if col < 0 || col >= s.Width || row < 0 || row >= s.Height {
		return false
	}
	g := newGrid(s.Width, s.Height)
	drawFish(g, look, s.Fish)
	c := g[row][col]
	return c.c != ' ' || c.bg != ""
}
