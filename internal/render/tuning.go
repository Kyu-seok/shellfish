package render

import "github.com/Kyu-seok/shellfish/internal/tank"

// Tuning numbers for drawing live here.

// StatusRows is how many rows below the Tank the status line takes.
const StatusRows = 1

// HungerMeterCells is how many cells wide the status line's Hunger meter is.
const HungerMeterCells = 10

// GreetingRow is the row of the Tank the welcome-back greeting starts on:
// the top row of water.
const GreetingRow = tank.SurfaceRows

// TailSwing is how far the tip of the Fish's tail swings as it swishes: in
// half-rows up and down for a tail behind it, or in cells side to side for
// one that hangs below it, like tentacles.
const TailSwing = 0.9

// MouthRadius is how big the Fish's open mouth is, in cells.
const MouthRadius = 0.8

// KelpLean is how far, in columns, a kelp stalk's tip leans at the height of
// its sway, before it is held to one column either way.
const KelpLean = 1.4

// GrassBend is how far into its sway a tuft of grass must be before its
// blade leans over.
const GrassBend = 0.35

// EyeRing and CoarseEyeRing are how thick, in cells, the ring of body round
// a monochrome Fish's eye is in Fine and Coarse Detail: just over a pixel
// either way, so the eye is always a hole closed all round. Coarse pixels
// are a half-row tall, so its ring is thicker.
const (
	EyeRing       = 0.7
	CoarseEyeRing = 1.1
)

// The water's surface is ripples drifting one way over a swell drifting the
// other. Lengths are in radians a column, speeds in radians a second.
// RippleLength and RippleSpeed shape the ripples, which rise and fall by 1;
// SwellHeight, SwellLength and SwellSpeed the swell. Where the two add up
// to below WaveTrough the surface is drawn _, below WaveCrest -, and ~ above.
const (
	RippleLength = 0.45
	RippleSpeed  = 1.2
	SwellHeight  = 0.6
	SwellLength  = 0.17
	SwellSpeed   = 0.7
	WaveTrough   = -0.6
	WaveCrest    = 0.4
)

// SandGrains is how many columns of sand make up one mix of grains: of
// each SandGrains, about one is coarse, three are grit and one a pebble.
const SandGrains = 11
