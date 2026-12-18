//go:build !purego

package simd

//go:noescape
func filter8(dst *byte, ds int, src *byte, ss, step, rows, warmup int)

// Filter eight columns at a time. Include all six taps in the bounds
// check, even for the final row of an unpadded slice.
func filterBlock(d []byte, ds, do int, s []byte, ss, so, w, h int, horizontal, vertical bool) bool {
	if (w != 8 && w != 16) || h < 2 || h > 16 || do < 0 || do > len(d) || so < 0 || so >= len(s) || ss < 0 || !blockFits(d[do:], ds, w, h) {
		return false
	}
	sw, sh, step, warmup := w, h, ss, 0
	if vertical {
		if ss > so/2 {
			return false
		}
		so -= 2 * ss
		sh += 5
	}
	if horizontal {
		if so < 2 {
			return false
		}
		so -= 2
		sw += 5
		step = 1
		if vertical {
			warmup = 5
		}
	}
	if !blockFits(s[so:], ss, sw, sh) {
		return false
	}
	for x := 0; x < w; x += 8 {
		filter8(&d[do+x], ds, &s[so+x], ss, step, h+warmup, warmup)
	}
	return true
}

func sixTapHorizDispatch(d []byte, ds, do int, s []byte, ss, so, w, h int) {
	if !filterBlock(d, ds, do, s, ss, so, w, h, true, false) {
		sixTapHorizGeneric(d, ds, do, s, ss, so, w, h)
	}
}

func sixTapVertDispatch(d []byte, ds, do int, s []byte, ss, so, w, h int) {
	if !filterBlock(d, ds, do, s, ss, so, w, h, false, true) {
		sixTapVertGeneric(d, ds, do, s, ss, so, w, h)
	}
}

func sixTapHVDispatch(d []byte, ds, do int, s []byte, ss, so, w, h int) {
	if !filterBlock(d, ds, do, s, ss, so, w, h, true, true) {
		sixTapHVGeneric(d, ds, do, s, ss, so, w, h)
	}
}
