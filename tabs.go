package main

// this file defines the flags, registers and instruction definitions

// flag table

var flagTab = map[string]uint16{
	"&zf": 1,
	"&cf": 2,
	"&of": 4,
	"&nf": 8,
	"&if": 16,
}

// register table

var regsTab = map[string]uint16{
	"%r0": 0,
	"%r1": 1,
	"%r2": 2,
	"%r3": 3,
}

// cond table

var condTab = map[string]uint16{
	"|eq":   8,
	"|ne":   9,
	"|ugt":  2, // unsigned
	"|ult":  10,
	"|uge":  11,
	"|ule":  3,
	"|gt":   4, // signed
	"|lt":   5,
	"|ge":   6,
	"|le":   7,
	"|zf":   8, // zero
	"|!zf":  9,
	"|cf":   10, // carry
	"|!cf":  11,
	"|of":   12, // overflow
	"|!of":  13,
	"|neg":  14, // pos/neg
	"|!neg": 15,
	"|pos":  15,
}

// instruction definitions

type operType uint16

const (
	None  operType = iota
	opFLG          // flag - &flag
	opREG          // register - %rx
	opRSP          // register SP - %sp
	opIMM          // immediate - $256, $0x100
	opDIR          // direct - (256), (0x100)
	opIND          // indirect - (%rx)
	opOFF          // offset - (%rx + 256), (%rx + 0x100)
	opCND          // condition - |cond, |!cond
	opLBL          // label
)

type instType struct {
	size uint16     // size in words
	opc  uint16     // opcode
	exp  uint16     // operands expected (in encoding)
	ops  []operType // operands
}

// instruction table (size in words)
// intended to "encode" the forms we might encounter into opcodes and operands

var instTab = map[string][]instType{
	// misc

	"nop": {
		{size: 1, opc: 0x00, exp: 0},
	},

	"jmp": {
		{size: 2, opc: 0x01, exp: 1, ops: []operType{opLBL}},
	},
	"call": {
		{size: 2, opc: 0x02, exp: 1, ops: []operType{opLBL}},
	},
	"ret": {
		{size: 1, opc: 0x03, exp: 0},
	},
	"iret": {
		{size: 1, opc: 0x04, exp: 0},
	},

	// flags

	"set": {
		{size: 1, opc: 0x08, exp: 1, ops: []operType{opFLG}},
	},
	"clr": {
		{size: 1, opc: 0x09, exp: 1, ops: []operType{opFLG}},
	},

	"pushf": {
		{size: 1, opc: 0x0A, exp: 0},
	},
	"popf": {
		{size: 1, opc: 0x0B, exp: 0},
	},
	"push": {
		{size: 1, opc: 0x0C, exp: 1, ops: []operType{opREG}},
		{size: 2, opc: 0x0E, exp: 1, ops: []operType{opIMM}},
	},
	"pop": {
		{size: 1, opc: 0x0D, exp: 1, ops: []operType{opREG}},
	},

	// copy

	"cpy": {
		{size: 1, opc: 0x10, exp: 2, ops: []operType{opREG, opREG}},
		{size: 2, opc: 0x11, exp: 2, ops: []operType{opIMM, opREG}},

		{size: 2, opc: 0x12, exp: 2, ops: []operType{opDIR, opREG}},
		{size: 2, opc: 0x13, exp: 2, ops: []operType{opREG, opDIR}},

		{size: 1, opc: 0x14, exp: 2, ops: []operType{opIND, opREG}},
		{size: 1, opc: 0x15, exp: 2, ops: []operType{opREG, opIND}},
		{size: 2, opc: 0x16, exp: 3, ops: []operType{opIND, opOFF, opREG}},
		{size: 2, opc: 0x17, exp: 3, ops: []operType{opREG, opIND, opOFF}},

		{size: 1, opc: 0x18, exp: 2, ops: []operType{opRSP, opREG}},
		{size: 1, opc: 0x19, exp: 2, ops: []operType{opREG, opRSP}},
		{size: 2, opc: 0x1A, exp: 2, ops: []operType{opIMM, opRSP}},
		// TODO FLAGS,opREG
	},

	// 1 operand ALU (encoded as 2 operands)

	"not": {
		{size: 1, opc: 0x20, exp: 2, ops: []operType{opREG}},
		{size: 1, opc: 0x20, exp: 2, ops: []operType{opREG, opREG}},
	},
	"neg": {
		{size: 1, opc: 0x21, exp: 2, ops: []operType{opREG}},
		{size: 1, opc: 0x21, exp: 2, ops: []operType{opREG, opREG}},
	},
	"inc": {
		{size: 1, opc: 0x22, exp: 2, ops: []operType{opREG}},
		{size: 1, opc: 0x22, exp: 2, ops: []operType{opREG, opREG}},
	},
	"dec": {
		{size: 1, opc: 0x23, exp: 2, ops: []operType{opREG}},
		{size: 1, opc: 0x23, exp: 2, ops: []operType{opREG, opREG}},
	},
	"shl": {
		{size: 1, opc: 0x24, exp: 2, ops: []operType{opREG}},
		{size: 1, opc: 0x24, exp: 2, ops: []operType{opREG, opREG}},
	},
	"sar": {
		{size: 1, opc: 0x25, exp: 2, ops: []operType{opREG}},
		{size: 1, opc: 0x25, exp: 2, ops: []operType{opREG, opREG}},
	},
	"shr": {
		{size: 1, opc: 0x26, exp: 2, ops: []operType{opREG}},
		{size: 1, opc: 0x26, exp: 2, ops: []operType{opREG, opREG}},
	},

	// 2 operand ALU (encoded as 3 operands)

	"add": {
		{size: 1, opc: 0x28, exp: 3, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x28, exp: 3, ops: []operType{opREG, opREG, opREG}},
		{size: 2, opc: 0x2F, exp: 3, ops: []operType{opREG, opIMM, opREG}},
	},
	"sub": {
		{size: 1, opc: 0x29, exp: 3, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x29, exp: 3, ops: []operType{opREG, opREG, opREG}},
		{size: 2, opc: 0x30, exp: 3, ops: []operType{opREG, opIMM, opREG}},
		{size: 2, opc: 0x36, exp: 3, ops: []operType{opIMM, opREG, opREG}}, // special
	},
	"adc": {
		{size: 1, opc: 0x2A, exp: 3, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x2A, exp: 3, ops: []operType{opREG, opREG, opREG}},
		{size: 2, opc: 0x31, exp: 3, ops: []operType{opREG, opIMM, opREG}},
	},
	"sbc": {
		{size: 1, opc: 0x2B, exp: 3, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x2B, exp: 3, ops: []operType{opREG, opREG, opREG}},
		{size: 2, opc: 0x32, exp: 3, ops: []operType{opREG, opIMM, opREG}},
		{size: 2, opc: 0x37, exp: 3, ops: []operType{opIMM, opREG, opREG}}, // special
	},

	"and": {
		{size: 1, opc: 0x2C, exp: 3, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x2C, exp: 3, ops: []operType{opREG, opREG, opREG}},
		{size: 2, opc: 0x33, exp: 3, ops: []operType{opREG, opIMM, opREG}},
	},
	"or": {
		{size: 1, opc: 0x2D, exp: 3, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x2D, exp: 3, ops: []operType{opREG, opREG, opREG}},
		{size: 2, opc: 0x34, exp: 3, ops: []operType{opREG, opIMM, opREG}},
	},
	"xor": {
		{size: 1, opc: 0x2E, exp: 3, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x2E, exp: 3, ops: []operType{opREG, opREG, opREG}},
		{size: 2, opc: 0x35, exp: 3, ops: []operType{opREG, opIMM, opREG}},
	},

	// special

	"halt": {
		{size: 1, opc: 0x3F, exp: 0},
	},
}
