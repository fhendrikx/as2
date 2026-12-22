# a test file

start:
    push %r0
    push %r1
    push %r2
    push %r3
    push $256
    push $0x100

    pop %r1
    pop %r2
    pop %r3
    pop %r3 |zf

    set &zf
    clr &zf
    set &cf
    clr &cf
    set &of
    clr &of
    set &nf
    clr &nf

    cpy %r0,%r1
    cpy %r1,%r0             # nop
    cpy $256,%r2
    cpy $0x100,%r2

    cpy (256),%r3
    cpy (0x100),%r1
    cpy (test1),%r2
    cpy (test2),%r2
    cpy (%r1),%r3
    cpy (%r1 + 256),%r3
    cpy (%r1 + 0x100),%r3

    cpy %r3,(256)
    cpy %r1,(0x100)
    cpy %r2,(test1)
    cpy %r2,(test2)
    cpy %r3,(%r1)
    cpy %r3,(%r1 + 256)
    cpy %r3,(%r1 + 0x100)

    cpy %sp,%r1
    cpy %r2,%sp
    cpy $256,%sp
    cpy $0x100,%sp

    jmp end |eq
    jmp end |ne

    jmp end |zf
    jmp end |!zf
    jmp end |cf
    jmp end |!cf
    jmp end |of
    jmp end |!of
    jmp end |neg
    jmp end |!neg

    call test

.align 0x20

    .dw test1

.align 0x10

    .dw test2

.align 8

    .dw test3

.fill 0x10 0xffff

test:
    ret

    not %r1
    not %r1,%r2
    not %r1,%r2 |cf
    not %r1,%r2 |!cf
    not %r1,%r2 |zf
    not %r1,%r2 |!zf

    neg %r1
    neg %r1,%r2
    neg %r1,%r2 |cf
    neg %r1,%r2 |!cf
    neg %r1,%r2 |zf
    neg %r1,%r2 |!zf

    inc %r1
    inc %r1,%r2
    inc %r1,%r2 |cf
    inc %r1,%r2 |!cf
    inc %r1,%r2 |zf
    inc %r1,%r2 |!zf

    dec %r1
    dec %r1,%r2
    dec %r1,%r2 |cf
    dec %r1,%r2 |!cf
    dec %r1,%r2 |zf
    dec %r1,%r2 |!zf

    shl %r1
    shl %r1,%r2
    shl %r1,%r2 |cf
    shl %r1,%r2 |!cf
    shl %r1,%r2 |zf
    shl %r1,%r2 |!zf

    sar %r1
    sar %r1,%r2
    sar %r1,%r2 |cf
    sar %r1,%r2 |!cf
    sar %r1,%r2 |zf
    sar %r1,%r2 |!zf

    shr %r1
    shr %r1,%r2
    shr %r1,%r2 |cf
    shr %r1,%r2 |!cf
    shr %r1,%r2 |zf
    shr %r1,%r2 |!zf

    add %r1,%r2
    add %r1,%r2,%r2
    add %r1,%r2,%r3
    add %r1,%r2,%r3 |zf
    add %r2,$256,%r3
    add %r2,$0x100,%r3
    add %r2,$256,%r3 |cf
    add %r2,$0x100,%r3 |cf
    add %r1,$0x100,%r3
    add %r1,$0x100,%r3 |cf
    add %r1,%r2,%r0         # only flags modified

    sub %r1,%r2
    sub %r1,%r2,%r2
    sub %r1,%r2,%r3
    sub %r1,%r2,%r3 |zf
    sub %r2,$256,%r3
    sub %r2,$0x100,%r3
    sub %r2,$256,%r3 |cf
    sub %r2,$0x100,%r3 |cf
    sub $256,%r2,%r3
    sub $0x100,%r2,%r3
    sub $256,%r2,%r3 |cf
    sub $0x100,%r2,%r3 |cf
    sub %r1,$0x100,%r3
    sub %r1,$0x100,%r3 |cf
    sub %r1,%r2,%r0         # only flags modified

    adc %r1,%r2
    adc %r1,%r2,%r2
    adc %r1,%r2,%r3
    adc %r1,%r2,%r3 |zf
    adc %r2,$256,%r3
    adc %r2,$0x100,%r3
    adc %r2,$256,%r3 |cf
    adc %r2,$0x100,%r3 |cf
    adc %r1,$0x100,%r3
    adc %r1,$0x100,%r3 |cf
    adc %r1,%r2,%r0         # only flags modified

    sbc %r1,%r2
    sbc %r1,%r2,%r2
    sbc %r1,%r2,%r3
    sbc %r1,%r2,%r3 |zf
    sbc %r2,$256,%r3
    sbc %r2,$0x100,%r3
    sbc %r2,$256,%r3 |cf
    sbc %r2,$0x100,%r3 |cf
    sbc $256,%r2,%r3
    sbc $0x100,%r2,%r3
    sbc $256,%r2,%r3 |cf
    sbc $0x100,%r2,%r3 |cf
    sbc %r1,$0x100,%r3
    sbc %r1,$0x100,%r3 |cf
    sbc %r1,%r2,%r0         # only flags modified

    and %r1,%r2
    and %r1,%r2,%r2
    and %r1,%r2,%r3
    and %r1,%r2,%r3 |zf
    and %r1,%r2,%r0         # only flags modified

    or %r1,%r2
    or %r1,%r2,%r2
    or %r1,%r2,%r3
    or %r1,%r2,%r3 |zf
    or %r1,%r2,%r0          # only flags modified

    xor %r1,%r2
    xor %r1,%r2,%r2
    xor %r1,%r2,%r3
    xor %r1,%r2,%r3 |zf
    xor %r1,%r2,%r0          # only flags modified

end:
    halt

.fill 0x10 0xffff
.fill 0x10 0xaaaa

