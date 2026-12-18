//go:build !purego

package simd

func Accelerated() bool { return true }

// Limit the assembly paths to codec block sizes. All callers limit
// dimensions to 21, so a 32-bit stride cannot overflow the span.
func blockFits(p []byte, stride, w, h int) bool {
	return uint(stride) <= 0xffffffff && (h-1)*stride+w <= len(p)
}

//go:noescape
func sadNEON(a *byte, as int, b *byte, bs, w, h int) int

//go:noescape
func satdNEON(a *byte, as int, b *byte, bs, size int) int

func sadDispatch(a []byte, as int, b []byte, bs, w, h int) int {
	if (w == 4 || w == 8 || w == 16) && (h == 4 || h == 8 || h == 16) && blockFits(a, as, w, h) && blockFits(b, bs, w, h) {
		return sadNEON(&a[0], as, &b[0], bs, w, h)
	}
	return sadGeneric(a, as, b, bs, w, h)
}

func satd4x4Dispatch(a []byte, as int, b []byte, bs int) int {
	if blockFits(a, as, 4, 4) && blockFits(b, bs, 4, 4) {
		return satdNEON(&a[0], as, &b[0], bs, 4)
	}
	return satd4x4Generic(a, as, b, bs)
}

func satd8x8Dispatch(a []byte, as int, b []byte, bs int) int {
	if blockFits(a, as, 8, 8) && blockFits(b, bs, 8, 8) {
		return satdNEON(&a[0], as, &b[0], bs, 8)
	}
	return satd8x8Generic(a, as, b, bs)
}

//go:noescape
func quantNEON(b, mf *[16]int32, f int32, shift int32)

func Quant4x4(b, mf *[16]int32, f int32, qbits uint32) {
	quantNEON(b, mf, f, -int32(min(qbits, 31)))
}

//go:noescape
func copyNEON(dst *byte, ds int, src *byte, ss, w, h int)

func copyBlockDispatch(d []byte, ds, do int, s []byte, ss, so, w, h int) {
	if (w == 4 || w == 8 || w == 16) && h >= 2 && h <= 16 && blockFits(d[do:], ds, w, h) && blockFits(s[so:], ss, w, h) {
		copyNEON(&d[do], ds, &s[so], ss, w, h)
		return
	}
	copyBlockGeneric(d, ds, do, s, ss, so, w, h)
}
