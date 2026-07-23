# a stage1 file
start:
    jmp start
    jmp stage1
    jmp stage2
    jmp end

    jc start
    jc stage1
    jc stage2
    jc end

    jz start
    jz stage1
    jz stage2
    jz end

stage1:
    add %ax
    add %bx
    add %cx
    add %dx

    shl %ax
    shl %bx
    shl %cx
    shl %dx

    shr %ax
    shr %bx
    shr %cx
    shr %dx

    and %ax
    and %bx
    and %cx
    and %dx

    or  %ax
    or  %bx
    or  %cx
    or  %dx

    xor %ax
    xor %bx
    xor %cx
    xor %dx

    push %ax
    push %bx
    push %cx
    push %dx

    pop %ax
    pop %bx
    pop %cx
    pop %dx

stage2:
    cmp %ax,%bx
    cmp %bx,%cx
    cmp %cx,%dx

    mov %ax,%bx
    mov %bx,%cx
    mov %cx,%dx

    mov 0x00, %ax
    mov 0x80, %bx
    mov 0xf0, %cx
    mov 0xff, %dx

end:
    nop
    jmp 0xffff

