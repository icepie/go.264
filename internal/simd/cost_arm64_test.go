//go:build !purego

package simd

import "testing"

func TestNEONExactSpans(t *testing.T) {
	if !Accelerated() {
		t.Fatal("NEON dispatch disabled")
	}
	for _, w := range []int{4, 8, 16} {
		for _, h := range []int{4, 8, 16} {
			as, bs := w+3, w+7
			a, b := make([]byte, as*(h-1)+w), make([]byte, bs*(h-1)+w)
			for i := range a {
				a[i] = byte(i*73 + 11)
			}
			for i := range b {
				b[i] = byte(i*23 + 19)
			}
			if sadDispatch(a, as, b, bs, w, h) != sadGeneric(a, as, b, bs, w, h) {
				t.Fatalf("SAD %dx%d", w, h)
			}
			if w == h && w == 4 && satd4x4Dispatch(a, as, b, bs) != satd4x4Generic(a, as, b, bs) {
				t.Fatal("SATD 4x4")
			}
			if w == h && w == 8 && satd8x8Dispatch(a, as, b, bs) != satd8x8Generic(a, as, b, bs) {
				t.Fatal("SATD 8x8")
			}
		}
	}
}
