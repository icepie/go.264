//go:build (!amd64 && !arm64) || purego

package simd

func sadDispatch(src []byte, srcStride int, ref []byte, refStride, w, h int) int {
	return sadGeneric(src, srcStride, ref, refStride, w, h)
}

func Accelerated() bool { return false }

func satd4x4Dispatch(src []byte, srcStride int, ref []byte, refStride int) int {
	return satd4x4Generic(src, srcStride, ref, refStride)
}

func satd8x8Dispatch(src []byte, srcStride int, ref []byte, refStride int) int {
	return satd8x8Generic(src, srcStride, ref, refStride)
}

func sixTapHorizDispatch(dst []byte, dstStride, dstOff int, src []byte, srcStride, srcOff, w, h int) {
	sixTapHorizGeneric(dst, dstStride, dstOff, src, srcStride, srcOff, w, h)
}

func sixTapVertDispatch(dst []byte, dstStride, dstOff int, src []byte, srcStride, srcOff, w, h int) {
	sixTapVertGeneric(dst, dstStride, dstOff, src, srcStride, srcOff, w, h)
}

func sixTapHVDispatch(dst []byte, dstStride, dstOff int, src []byte, srcStride, srcOff, w, h int) {
	sixTapHVGeneric(dst, dstStride, dstOff, src, srcStride, srcOff, w, h)
}

func Quant4x4(b *[16]int32, mf *[16]int32, f int32, qbits uint32) {
	quant4x4Generic(b, mf, f, qbits)
}

func copyBlockDispatch(dst []byte, dstStride, dstOff int, src []byte, srcStride, srcOff, w, h int) {
	copyBlockGeneric(dst, dstStride, dstOff, src, srcStride, srcOff, w, h)
}
