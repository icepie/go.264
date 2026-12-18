//go:build !purego

#include "textflag.h"

// step is 1 for horizontal taps and the source stride for vertical.
// For diagonal interpolation keep five unrounded horizontal rows in
// V20..V24. Only the newest row needs to be filtered on each iteration.
TEXT ·filter8(SB), NOSPLIT, $0-56
	MOVD dst+0(FP), R0
	MOVD ds+8(FP), R1
	MOVD src+16(FP), R2
	MOVD ss+24(FP), R3
	MOVD step+32(FP), R4
	MOVD rows+40(FP), R5
	MOVD warmup+48(FP), R6
	MOVD R6, R7
	WORD $0x4f0084b1 // MOVI V17.8H, #5
	WORD $0x4f008692 // MOVI V18.8H, #20
row:
	FMOVD (R2), F0
	ADD R4, R2, R8
	FMOVD (R8), F1
	ADD R4, R8
	FMOVD (R8), F2
	ADD R4, R8
	FMOVD (R8), F3
	ADD R4, R8
	FMOVD (R8), F4
	ADD R4, R8
	FMOVD (R8), F5
	ADD R3, R2
	WORD $0x2e250006 // UADDL V6.8H, V0.8B, V5.8B
	WORD $0x2e240027 // UADDL V7.8H, V1.8B, V4.8B
	WORD $0x2e230050 // UADDL V16.8H, V2.8B, V3.8B
	WORD $0x6e7194e6 // MLS V6.8H, V7.8H, V17.8H
	WORD $0x4e729606 // MLA V6.8H, V16.8H, V18.8H
	CBNZ R7, diagonal
	WORD $0x2f0b8cc6 // SQRSHRUN V6.8B, V6.8H, #5
	FMOVD F6, (R0)
	ADD R1, R0
	B next
diagonal:
	CBZ R6, combine
	SUB $1, R6
	B slide
combine:
	// Horizontal results lie in [-2550,10710]. Pair sums fit int16,
	// but vertical products need signed 32-bit accumulation.
	VADD V24.H8, V21.H8, V7.H8
	VADD V23.H8, V22.H8, V16.H8
	WORD $0x0e660299 // SADDL V25.4S, V20.4H, V6.4H
	WORD $0x4e66029a // SADDL2 V26.4S, V20.8H, V6.8H
	WORD $0x0e71a0f9 // SMLSL V25.4S, V7.4H, V17.4H
	WORD $0x4e71a0fa // SMLSL2 V26.4S, V7.8H, V17.8H
	WORD $0x0e728219 // SMLAL V25.4S, V16.4H, V18.4H
	WORD $0x4e72821a // SMLAL2 V26.4S, V16.8H, V18.8H
	WORD $0x0f168f3b // RSHRN V27.4H, V25.4S, #10
	WORD $0x4f168f5b // RSHRN2 V27.8H, V26.4S, #10
	WORD $0x2e212b7b // SQXTUN V27.8B, V27.8H
	FMOVD F27, (R0)
	ADD R1, R0
slide:
	VMOV V21.B16, V20.B16
	VMOV V22.B16, V21.B16
	VMOV V23.B16, V22.B16
	VMOV V24.B16, V23.B16
	VMOV V6.B16, V24.B16
next:
	SUBS $1, R5
	BNE row
	RET
