package main

// this file defines the flags, registers and instruction definitions

// flag table

var flagTab = map[string]uint16{
	"&zf": 1,
	"&cf": 2,
	"&of": 4,
	"&nf": 8,
}

// cond table

var condTab = map[string]uint16{
	"|eq": 8,
	"|ne": 9,
	// unsigned
	"|a":  2,
	"|b":  10,
	"|ae": 11,
	"|be": 3,
	// signed
	"|gt": 4,
	"|lt": 5,
	"|ge": 6,
	"|le": 7,
	// zero
	"|zf": 8,
	"|nz": 9,
	// carry
	"|cf": 10,
	"|nc": 11,
	// overflow
	"|of": 12,
	"|no": 13,
	// pos/neg
	"|neg": 14,
	"|pos": 15,
}

// register table

var regsTab = map[string]uint16{
	"%r0": 0,
	"%r1": 1,
	"%r2": 2,
	"%r3": 3,
}

// instruction definitions

type operType uint16

const (
	None operType = iota
	REG           // register
	RSP           // register SP
	FLG           // flag
	IMM           // immediate
	DIR           // direct
	IND           // indirect
	CND           // condition
	LBL           // label
)

type instType struct {
	size uint16     // size in words
	opc  uint16     // opcode
	ops  []operType // operands
}

// instruction table (all sizes in words)

var instTab = map[string][]instType{
	"nop": {
		{size: 1, opc: 0x00},
	},

	"cpy": {
		{size: 1, opc: 0x01, ops: []operType{REG, REG}},
		{size: 1, opc: 0x02, ops: []operType{REG, RSP}},
		{size: 1, opc: 0x03, ops: []operType{RSP, REG}},

		{size: 2, opc: 0x04, ops: []operType{IMM, REG}},
		{size: 2, opc: 0x05, ops: []operType{IMM, RSP}},

		{size: 2, opc: 0x06, ops: []operType{DIR, REG}},
		{size: 2, opc: 0x07, ops: []operType{REG, DIR}},

		{size: 1, opc: 0x08, ops: []operType{IND, REG}},
		{size: 1, opc: 0x09, ops: []operType{REG, IND}},
	},

	"set": {
		{size: 1, opc: 0x0A, ops: []operType{FLG}},
	},
	"clr": {
		{size: 1, opc: 0x0B, ops: []operType{FLG}},
	},

	"jmp": {
		{size: 2, opc: 0x0D, ops: []operType{LBL}},
	},
	"call": {
		{size: 2, opc: 0x0E, ops: []operType{LBL}},
	},
	"ret": {
		{size: 1, opc: 0x0F},
	},

	"push": {
		{size: 1, opc: 0x10, ops: []operType{REG}},
		{size: 2, opc: 0x11, ops: []operType{IMM}},
	},
	"pop": {
		{size: 1, opc: 0x12, ops: []operType{REG}},
	},

	"inc": {
		{size: 1, opc: 0x20, ops: []operType{REG}},
		{size: 1, opc: 0x20, ops: []operType{REG, REG}},
	},
	"dec": {
		{size: 1, opc: 0x21, ops: []operType{REG}},
		{size: 1, opc: 0x21, ops: []operType{REG, REG}},
	},

	"add": {
		{size: 1, opc: 0x22, ops: []operType{REG, REG}},
		{size: 1, opc: 0x22, ops: []operType{REG, REG, REG}},
		{size: 2, opc: 0x23, ops: []operType{REG, IMM, REG}},
		{size: 2, opc: 0x24, ops: []operType{IMM, REG}},
		{size: 2, opc: 0x24, ops: []operType{IMM, REG, REG}},
	},
	"sub": {
		{size: 1, opc: 0x24, ops: []operType{REG, REG}},
		{size: 1, opc: 0x24, ops: []operType{REG, REG, REG}},
		{size: 1, opc: 0x25, ops: []operType{REG, IMM, REG}},
		{size: 2, opc: 0x26, ops: []operType{IMM, REG}},
		{size: 2, opc: 0x26, ops: []operType{IMM, REG, REG}},
	},

	"and": {
		{size: 1, opc: 0x30, ops: []operType{REG, REG}},
		{size: 1, opc: 0x30, ops: []operType{REG, REG, REG}},
		{size: 1, opc: 0x31, ops: []operType{REG, IMM, REG}},
		{size: 2, opc: 0x32, ops: []operType{IMM, REG}},
		{size: 2, opc: 0x32, ops: []operType{IMM, REG, REG}},
	},
	"or": {
		{size: 1, opc: 0x33, ops: []operType{REG, REG}},
		{size: 1, opc: 0x33, ops: []operType{REG, REG, REG}},
		{size: 1, opc: 0x34, ops: []operType{REG, IMM, REG}},
		{size: 2, opc: 0x35, ops: []operType{IMM, REG}},
		{size: 2, opc: 0x35, ops: []operType{IMM, REG, REG}},
	},

	"halt": {
		{size: 1, opc: 0x3F},
	},
}
