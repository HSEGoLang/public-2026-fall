// func add(a, b int64) int64
TEXT ·add(SB),$0-24
    MOVQ a+0(FP), AX    // AX = a
    MOVQ b+8(FP), BX    // BX = b
    ADDQ BX, AX          // AX = AX + BX
    MOVQ AX, ret+16(FP)  // return AX
    RET
