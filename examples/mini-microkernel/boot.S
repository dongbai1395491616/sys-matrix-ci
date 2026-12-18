/* Minimal ARM64 freestanding entry for QEMU virt (EL1) / custom OS bootstrap */
.section .text.boot, "ax"
.global _start

_start:
    adrp x0, _stack_top
    add  x0, x0, :lo12:_stack_top
    mov  sp, x0

    adrp x1, __bss_start
    add  x1, x1, :lo12:__bss_start
    adrp x2, __bss_end
    add  x2, x2, :lo12:__bss_end
1:
    cmp  x1, x2
    b.hs 2f
    str  xzr, [x1], #8
    b    1b
2:
    bl   kmain

3:
    wfe
    b    3b
