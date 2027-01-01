package proto

import "math"

type paddingBounds struct {
	min, max int
	rate     float64
}

// Old templates stay editable without rewriting stored keys. Since 1.19.36
// the only configurable bound is the upper probability, expressed as a fraction.
func sudokuPadding(t Template) (paddingBounds, error) {
	rawMin, hasMin := t["padding-min"]
	rawMax, hasMax := t["padding-max"]
	if raw, set := t["padding-rate"]; set {
		rate, ok := raw.(float64)
		if !ok {
			n, integer := toInt(raw)
			rate, ok = float64(n), integer
		}
		if hasMin || hasMax || !ok || math.IsNaN(rate) || rate < 0 || rate > 1 {
			return paddingBounds{}, fail("sudoku_padding", "padding-rate")
		}
		return paddingBounds{max: int(math.Round(rate * 100)), rate: rate}, nil
	}
	// Match v1.19.35 ResolvePadding when only one legacy bound was set.
	lo, hi := 10, 30
	if hasMin {
		n, ok := toInt(rawMin)
		if !ok || n < 0 || n > 100 {
			return paddingBounds{}, fail("sudoku_padding", "padding-min")
		}
		lo, hi = n, max(n, hi)
	}
	if hasMax {
		n, ok := toInt(rawMax)
		if !ok || n < 0 || n > 100 || (hasMin && n < lo) {
			return paddingBounds{}, fail("sudoku_padding", "padding-max")
		}
		lo, hi = min(lo, n), n
	}
	return paddingBounds{min: lo, max: hi, rate: float64(hi) / 100}, nil
}
