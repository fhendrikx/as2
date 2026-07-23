package main

import (
	"errors"
	"fmt"
)

// instruction and operand structure definitions

type operType int

const (
	None operType = iota
	Reg
	Imm08
	Imm16
	Mem08
	Mem16
	Label
)

type instType struct {
	size int
	opc  int
	ops  []operType
}

// instruction definitions

var instTypeTab = map[string][]instType{
	"nop": {
		{size: 1, opc: 0x00},
	},

	"jmp": {
		{size: 2, opc: 0x20, ops: []operType{Label}},
		{size: 2, opc: 0x20, ops: []operType{Imm08}},
		{size: 3, opc: 0x30, ops: []operType{Label}},
		{size: 3, opc: 0x30, ops: []operType{Imm16}},
	},

	"jc": {
		{size: 2, opc: 0x24, ops: []operType{Label}},
		{size: 2, opc: 0x24, ops: []operType{Imm08}},
		{size: 3, opc: 0x34, ops: []operType{Label}},
		{size: 3, opc: 0x34, ops: []operType{Imm16}},
	},

	"jz": {
		{size: 2, opc: 0x28, ops: []operType{Label}},
		{size: 2, opc: 0x28, ops: []operType{Imm08}},
		{size: 3, opc: 0x38, ops: []operType{Label}},
		{size: 3, opc: 0x38, ops: []operType{Imm16}},
	},

	"add": {
		{size: 1, opc: 0x40, ops: []operType{Reg}},
	},

	"shl": {
		{size: 1, opc: 0x48, ops: []operType{Reg}},
	},
	"shr": {
		{size: 1, opc: 0x4C, ops: []operType{Reg}},
	},

	"and": {
		{size: 1, opc: 0x54, ops: []operType{Reg}},
	},
	"or": {
		{size: 1, opc: 0x58, ops: []operType{Reg}},
	},
	"xor": {
		{size: 1, opc: 0x5C, ops: []operType{Reg}},
	},

	"push": {
		{size: 1, opc: 0x70, ops: []operType{Reg}},
	},
	"pop": {
		{size: 1, opc: 0x74, ops: []operType{Reg}},
	},

	"cmp": {
		{size: 1, opc: 0x80, ops: []operType{Reg, Reg}},
		{size: 2, opc: 0x90, ops: []operType{Imm08, Reg}},
	},

	"mov": {
		{size: 1, opc: 0xA0, ops: []operType{Reg, Reg}},
		{size: 2, opc: 0xB0, ops: []operType{Imm08, Reg}},
		{size: 2, opc: 0xC0, ops: []operType{Reg, Mem08}},
		{size: 2, opc: 0xD0, ops: []operType{Mem08, Reg}},
		{size: 3, opc: 0xE0, ops: []operType{Reg, Mem16}},
		{size: 3, opc: 0xF0, ops: []operType{Mem16, Reg}},
	},
}

func isInst(str string) bool {
	_, ok := instTypeTab[str]

	return ok
}

func getInstSize(fields []string) (int, error) {
	// find inst

	inst, err := parseFields(fields)
	if err != nil {
		return 0, err
	}

	return inst.size, nil
}

func getInstEncoding(fields []string, ip int, sym symType) (int, []int, error) {
	// find inst

	inst, err := parseFields(fields)
	if err != nil {
		return 0, []int{0}, err
	}

	opc := inst.opc

	if len(inst.ops) == 0 {
		//
		// 0 operands
		//

		return inst.size, []int{opc}, nil
	} else if len(inst.ops) == 1 {
		//
		// 1 operand
		//

		switch inst.ops[0] {
		case Reg:
			reg, _ := getReg(fields[1])
			opc |= reg
			return inst.size, []int{opc}, nil
		case Imm08:
			imm, _ := getImm08(fields[1])
			return inst.size, []int{opc, imm & 0xFF}, nil
		case Imm16:
			imm, _ := getImm16(fields[1])
			return inst.size, []int{opc, (imm >> 8) & 0xFF, imm & 0xFF}, nil
		default:
			add := sym[fields[1]]

			fmt.Printf("Hello\n")

			// TODO check sym

			if abs(add-ip) < 127 {
				// relative; signed

				add -= ip
				return inst.size, []int{opc, add & 0xFF}, nil
			} else {
				// absolute

				opc |= 1
				return inst.size, []int{opc, (add >> 8) & 0xFF, add & 0xFF}, nil
			}
		}
	} else if len(inst.ops) == 2 {
		//
		// 2 operands
		//

		switch inst.ops[0] {
		case Reg:
			switch inst.ops[1] {
			case Reg:
				src, _ := getReg(fields[1])
				opc |= (src << 2)
				dst, _ := getReg(fields[2])
				opc |= dst
				return inst.size, []int{opc}, nil
			case Mem08:
				src, _ := getReg(fields[1])
				opc |= (src << 2)
				mem, _ := getImm08(fields[2])
				return inst.size, []int{opc, mem & 0xFF}, nil
			case Mem16:
				src, _ := getReg(fields[1])
				opc |= (src << 2)
				mem, _ := getImm16(fields[2])
				return inst.size, []int{opc, (mem >> 8) & 0xFF, mem & 0xFF}, nil
			default:
				return 0, []int{0}, errors.New("invalid format")
			}
		case Imm08:
			switch inst.ops[1] {
			case Reg:
				imm, _ := getImm08(fields[1])
				dst, _ := getReg(fields[2])
				opc |= dst
				return inst.size, []int{opc, imm & 0xFF}, nil
			default:
				return 0, []int{0}, errors.New("invalid format")
			}
		case Mem08:
			switch inst.ops[1] {
			case Reg:
				mem, _ := getImm08(fields[1])
				dst, _ := getReg(fields[2])
				opc |= dst
				return inst.size, []int{opc, mem & 0xFF}, nil
			default:
				return 0, []int{0}, errors.New("invalid format")
			}
		case Mem16:
			switch inst.ops[1] {
			case Reg:
				mem, _ := getImm16(fields[1])
				dst, _ := getReg(fields[2])
				opc |= dst
				return inst.size, []int{opc, (mem >> 8) & 0xFF, mem & 0xFF}, nil
			default:
				return 0, []int{0}, errors.New("invalid format")
			}
		}
	}

	return 0, []int{0}, errors.New("unable to encode instruction")
}
