package main

import (
	"fmt"
)

func getError(err string, line *asmLine) error {
	return fmt.Errorf("L%05d: %s: %s", line.line, err, line.text)
}

func getEncoding(opc, flg, sr1, sr2, dst uint16) uint16 {
	// 6 bit inst | 4 bits cond | 2 bits sr1 | 2 bits sr2 | 2 bits dst
	return (opc << 10) | (flg << 6) | ((sr1 & 3) << 4) | ((sr2 & 3) << 2) | (dst & 3)
}

func getSize(line *asmLine) (uint16, error) {
	// find inst

	inst, err := parseInst(line)
	if err != nil {
		return 0, err
	}

	return inst.size, nil
}

func getBinary(line *asmLine, sym symType) (uint16, []uint16, error) {
	// find inst

	inst, err := parseInst(line)
	if err != nil {
		return 0, []uint16{0}, err
	}

	cond, err := parseCond(line)
	if err != nil {
		return 0, []uint16{0}, err
	}

	if len(inst.ops) == 0 {
		//
		// 0 operands
		//

		if inst.opc == 0 && cond != 0 {
			return 0, []uint16{0}, getError("invalid condition", line)
		}

		// nop,ret,pushf,popf,halt
		return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0)}, nil
	} else if len(inst.ops) == 1 {
		//
		// 1 operand
		//

		switch inst.ops[0] {
		case opFLG:
			// FLG
			// set,clr
			flg, err := getFLG(line.list[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid flag", line)
			}
			// we encode the flag bits in the lower 5 bits
			return inst.size, []uint16{getEncoding(inst.opc, cond, (flg&16)>>4, (flg&12)>>2, (flg & 3))}, nil

		case opREG:
			// REG
			if inst.exp == 1 {
				// push,pop
				src, err := getREG(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid source reg", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, src, 0, 0)}, nil
			} else {
				// not,neg,inc,dec,shl,sar,shr
				src, err := getREG(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid source reg", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, src, 0, src)}, nil
			}

		case opIMM:
			// IMM
			// push
			imm, err := getIMM(line.list[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid immediate", line)
			}
			return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0), imm}, nil

		case opLBL:
			// LBL
			// jmp,call
			add, err := sym.FindSymbol(line.list[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid label", line)
			}
			return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0), add}, nil

		default:
			return 0, []uint16{0}, getError("invalid operand 1", line)
		}
	} else if len(inst.ops) == 2 {
		//
		// 2 operands
		//

		switch inst.ops[0] {
		case opREG:
			switch inst.ops[1] {
			case opREG:
				// REG,REG
				if inst.exp == 2 {
					// cpy,not,neg,inc,dec,shl,sar,shr
					src, err := getREG(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid source reg", line)
					}
					dst, err := getREG(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid destination reg", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, src, 0, dst)}, nil
				} else {
					// add,sub,adc,sbc,and,or,xor
					sr1, err := getREG(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid source reg 1", line)
					}
					sr2, err := getREG(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid source reg 2", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, sr2, sr2)}, nil
				}

			case opRSP:
				// REG,RSP
				// cpy
				src, err := getREG(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid source reg", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, src, 0, 0)}, nil

			case opDIR:
				// REG,DIR
				// cpy
				src, err := getREG(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid source reg", line)
				}
				dir, err := getDIR(line.list[2], sym)
				if err != nil {
					return 0, []uint16{0}, getError("invalid direct", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, src, 0, 0), dir}, nil

			case opIND:
				// REG,IND
				// cpy
				src, err := getREG(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid source reg", line)
				}
				ind, _, err := getIND(line.list[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid indirect", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, src, 0, ind)}, nil

			default:
				return 0, []uint16{0}, getError("invalid operand 2", line)
			}

		case opRSP:
			switch inst.ops[1] {
			case opREG:
				// RSP,REG
				// cpy
				dst, err := getREG(line.list[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid destination reg", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, dst)}, nil

			default:
				return 0, []uint16{0}, getError("invalid operand 2", line)
			}

		case opIMM:
			switch inst.ops[1] {
			case opREG:
				// IMM,REG
				// cpy
				imm, err := getIMM(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid immediate", line)
				}
				dst, err := getREG(line.list[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid destination reg", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, dst), imm}, nil

			case opRSP:
				// IMM,RSP
				// cpy
				imm, err := getIMM(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid immediate", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0), imm}, nil

			default:
				return 0, []uint16{0}, getError("invalid operand 2", line)
			}

		case opDIR:
			switch inst.ops[1] {
			case opREG:
				// DIR,REG
				// cpy
				dir, err := getDIR(line.list[1], sym)
				if err != nil {
					return 0, []uint16{0}, getError("invalid direct", line)
				}
				dst, err := getREG(line.list[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid destination reg", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, dst), dir}, nil

			default:
				return 0, []uint16{0}, getError("invalid operand 2", line)
			}

		case opIND:
			switch inst.ops[1] {
			case opREG:
				// IND,REG
				// cpy
				src, _, err := getIND(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid indirect", line)
				}
				dst, err := getREG(line.list[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid destination reg", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, src, 0, dst)}, nil

			default:
				return 0, []uint16{0}, getError("invalid operand 2", line)
			}

		default:
			return 0, []uint16{0}, getError("invalid operand 1", line)
		}
	} else if len(inst.ops) == 3 {
		//
		// 3 operands
		//

		switch inst.ops[0] {
		case opREG:
			switch inst.ops[1] {
			case opREG:
				switch inst.ops[2] {
				case opREG:
					// REG,REG,REG
					// add,sub,adc,sbc,and,or,xor
					sr1, err := getREG(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid source reg 1", line)
					}
					sr2, err := getREG(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid source reg 2", line)
					}
					dst, err := getREG(line.list[3])
					if err != nil {
						return 0, []uint16{0}, getError("invalid destination reg", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, sr2, dst)}, nil

				default:
					return 0, []uint16{0}, getError("invalid operand 3", line)
				}

			case opIMM:
				switch inst.ops[2] {
				case opREG:
					// REG,IMM,REG
					// add,sub,adc,sbc,and,or,xor
					src, err := getREG(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid source reg", line)
					}
					imm, err := getIMM(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid immediate", line)
					}
					dst, err := getREG(line.list[3])
					if err != nil {
						return 0, []uint16{0}, getError("invalid destination reg", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, src, 0, dst), imm}, nil

				default:
					return 0, []uint16{0}, getError("invalid operand 3", line)
				}

			case opIND:
				switch inst.ops[2] {
				case opOFF:
					// REG,IND,OFF
					// cpy
					src, err := getREG(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid source reg", line)
					}
					ind, off, err := getIND(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid indirect", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, src, 0, ind), off}, nil

				default:
					return 0, []uint16{0}, getError("invalid operand 3", line)
				}

			default:
				return 0, []uint16{0}, getError("invalid operand 2", line)
			}

		case opIMM:
			switch inst.ops[1] {
			case opREG:
				switch inst.ops[2] {
				case opREG:
					// IMM,REG,REG
					// sub, sbc
					imm, err := getIMM(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid immediate", line)
					}
					src, err := getREG(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid source reg", line)
					}
					dst, err := getREG(line.list[3])
					if err != nil {
						return 0, []uint16{0}, getError("invalid destination reg", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, src, 0, dst), imm}, nil
				default:
					return 0, []uint16{0}, getError("invalid operand 3", line)
				}

			default:
				return 0, []uint16{0}, getError("invalid operand 2", line)
			}

		case opIND:
			switch inst.ops[1] {
			case opOFF:
				switch inst.ops[2] {
				case opREG:
					// IND,OFF,REG
					// cpy
					ind, off, err := getIND(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid indirect", line)
					}
					dst, err := getREG(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid destination reg", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, ind, 0, dst), off}, nil

				default:
					return 0, []uint16{0}, getError("invalid operand 3", line)
				}

			default:
				return 0, []uint16{0}, getError("invalid operand 2", line)
			}

		default:
			return 0, []uint16{0}, getError("invalid operand 1", line)
		}
	}

	return 0, []uint16{0}, getError("unable to encode", line)
}
