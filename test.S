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

    inc %r1
    inc %r1,%r2
    inc %r1,%r2 |zf
    inc %r1,%r2 |!zf

    dec %r1
    dec %r1,%r2
    dec %r1,%r2 |cf
    dec %r1,%r2 |!cf
    dec %r1,%r2 |zf
    dec %r1,%r2 |!zf

    add %r1,%r2
    add %r1,%r2,%r2
    add %r1,%r2,%r3
    add %r1,%r2,%r3 |zf
    add $256,%r2,%r3
    add $0x100,%r2,%r3
    add $256,%r2,%r3 |cf
    add $0x100,%r2,%r3 |cf
    add %r1,$0x100,%r3
    add %r1,$0x100,%r3 |cf
    add %r1,%r2,%r0         # only flags modified

    sub %r1,%r2
    sub %r1,%r2,%r2
    sub %r1,%r2,%r3
    sub %r1,%r2,%r3 |zf
    sub $256,%r2,%r3
    sub $0x100,%r2,%r3
    sub $256,%r2,%r3 |cf
    sub $0x100,%r2,%r3 |cf
    sub %r1,$0x100,%r3
    sub %r1,$0x100,%r3 |cf
    sub %r1,%r2,%r0         # only flags modified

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

end:
    halt

.fill 0x10 0xffff
.fill 0x10 0xaaaa

