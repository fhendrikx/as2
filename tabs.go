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
	"|ugt": 2,
	"|ult": 10,
	"|uge": 11,
	"|ule": 3,
	// signed
	"|gt": 4,
	"|lt": 5,
	"|ge": 6,
	"|le": 7,
	// zero
	"|zf":  8,
	"|!zf": 9,
	// carry
	"|cf":  10,
	"|!cf": 11,
	// overflow
	"|of":  12,
	"|!of": 13,
	// pos/neg
	"|neg":  14,
	"|!neg": 15,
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
	None  operType = iota
	opREG          // register
	opRSP          // register SP
	opFLG          // flag
	opIMM          // immediate
	opDIR          // direct
	opIND          // indirect
	opCND          // condition
	opLBL          // label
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
		{size: 1, opc: 0x01, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x02, ops: []operType{opREG, opRSP}},
		{size: 1, opc: 0x03, ops: []operType{opRSP, opREG}},

		{size: 2, opc: 0x04, ops: []operType{opIMM, opREG}},
		{size: 2, opc: 0x05, ops: []operType{opIMM, opRSP}},

		{size: 2, opc: 0x06, ops: []operType{opDIR, opREG}},
		{size: 2, opc: 0x07, ops: []operType{opREG, opDIR}},

		{size: 1, opc: 0x08, ops: []operType{opIND, opREG}},
		{size: 1, opc: 0x09, ops: []operType{opREG, opIND}},
	},

	"set": {
		{size: 1, opc: 0x0A, ops: []operType{opFLG}},
	},
	"clr": {
		{size: 1, opc: 0x0B, ops: []operType{opFLG}},
	},

	"jmp": {
		{size: 2, opc: 0x0D, ops: []operType{opLBL}},
	},
	"call": {
		{size: 2, opc: 0x0E, ops: []operType{opLBL}},
	},
	"ret": {
		{size: 1, opc: 0x0F},
	},

	"push": {
		{size: 1, opc: 0x10, ops: []operType{opREG}},
		{size: 2, opc: 0x11, ops: []operType{opIMM}},
	},
	"pop": {
		{size: 1, opc: 0x12, ops: []operType{opREG}},
	},

	"inc": {
		{size: 1, opc: 0x20, ops: []operType{opREG}},
		{size: 1, opc: 0x20, ops: []operType{opREG, opREG}},
	},
	"dec": {
		{size: 1, opc: 0x21, ops: []operType{opREG}},
		{size: 1, opc: 0x21, ops: []operType{opREG, opREG}},
	},

	"add": {
		{size: 1, opc: 0x22, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x22, ops: []operType{opREG, opREG, opREG}},
		{size: 2, opc: 0x23, ops: []operType{opREG, opIMM, opREG}},
		{size: 2, opc: 0x24, ops: []operType{opIMM, opREG}},
		{size: 2, opc: 0x24, ops: []operType{opIMM, opREG, opREG}},
	},
	"sub": {
		{size: 1, opc: 0x24, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x24, ops: []operType{opREG, opREG, opREG}},
		{size: 1, opc: 0x25, ops: []operType{opREG, opIMM, opREG}},
		{size: 2, opc: 0x26, ops: []operType{opIMM, opREG}},
		{size: 2, opc: 0x26, ops: []operType{opIMM, opREG, opREG}},
	},

	"and": {
		{size: 1, opc: 0x30, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x30, ops: []operType{opREG, opREG, opREG}},
		{size: 1, opc: 0x31, ops: []operType{opREG, opIMM, opREG}},
		{size: 2, opc: 0x32, ops: []operType{opIMM, opREG}},
		{size: 2, opc: 0x32, ops: []operType{opIMM, opREG, opREG}},
	},
	"or": {
		{size: 1, opc: 0x33, ops: []operType{opREG, opREG}},
		{size: 1, opc: 0x33, ops: []operType{opREG, opREG, opREG}},
		{size: 1, opc: 0x34, ops: []operType{opREG, opIMM, opREG}},
		{size: 2, opc: 0x35, ops: []operType{opIMM, opREG}},
		{size: 2, opc: 0x35, ops: []operType{opIMM, opREG, opREG}},
	},

	"halt": {
		{size: 1, opc: 0x3F},
	},
}
