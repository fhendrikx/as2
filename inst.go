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

		return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0)}, nil
	} else if len(inst.ops) == 1 {
		//
		// 1 operand
		//

		switch inst.ops[0] {
		case REG:
			// push, pop, inc, dec
			sr1, err := getReg(line.fields[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid register", line)
			}
			return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, 0, 0)}, nil
		case RSP:
			// error
			return 0, []uint16{0}, getError("invalid instruction", line)
		case FLG:
			// set, clr
			flg, err := getFlag(line.fields[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid flag", line)
			}
			return inst.size, []uint16{getEncoding(inst.opc, cond, (flg&12)>>2, (flg & 3), 0)}, nil
		case IMM:
			// push
			imm, err := getImm(line.fields[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid immediate", line)
			}
			return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0), imm}, nil
		case DIR:
			// error
			return 0, []uint16{0}, getError("invalid instruction", line)
		case IND:
			// error
			return 0, []uint16{0}, getError("invalid instruction", line)
		case LBL:
			// jmp, call
			lbl, err := sym.Find(line.fields[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid label", line)
			}
			return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0), lbl}, nil
		default:
			return 0, []uint16{0}, getError("invalid 1st operand", line)
		}
	} else if len(inst.ops) == 2 {
		//
		// 2 operands
		//

		switch inst.ops[0] {
		case REG:
			switch inst.ops[1] {
			case REG:
				// cpy, add, sub
				sr1, err := getReg(line.fields[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				sr2, err := getReg(line.fields[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, sr2, sr2)}, nil
			case RSP:
				// cpy
				sr1, err := getReg(line.fields[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, 0, 0)}, nil
			case IMM:
				// error
				return 0, []uint16{0}, getError("invalid instruction", line)
			case DIR:
				// cpy
				sr1, err := getReg(line.fields[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				dir, err := getDir(line.fields[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid direct", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, 0, 0), dir}, nil
			case IND:
				// cpy
				sr1, err := getReg(line.fields[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				dst, err := getInd(line.fields[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid indirect", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, dst, dst)}, nil
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		case RSP:
			switch inst.ops[1] {
			case REG:
				// cpy
				sr2, err := getReg(line.fields[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, sr2, sr2)}, nil
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		case IMM:
			switch inst.ops[1] {
			case REG:
				// cpy
				imm, err := getImm(line.fields[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid immediate", line)
				}
				dst, err := getReg(line.fields[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, dst), imm}, nil
			case RSP:
				// cpy
				imm, err := getImm(line.fields[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid immediate", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0), imm}, nil
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		case DIR:
			switch inst.ops[1] {
			case REG:
				// cpy
				dir, err := getDir(line.fields[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid direct", line)
				}
				dst, err := getReg(line.fields[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, dst), dir}, nil
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		case IND:
			switch inst.ops[1] {
			case REG:
				// cpy
				sr1, err := getInd(line.fields[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid indirect", line)
				}
				dst, err := getReg(line.fields[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, 0, dst)}, nil
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		default:
			return 0, []uint16{0}, getError("invalid 1st operand", line)
		}
	} else if len(inst.ops) == 3 {
		//
		// 3 operands
		//

		switch inst.ops[0] {
		case REG:
			switch inst.ops[1] {
			case REG:
				switch inst.ops[2] {
				case REG:
					// add, sub
					sr1, err := getReg(line.fields[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					sr2, err := getReg(line.fields[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					dst, err := getReg(line.fields[3])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, sr2, dst)}, nil
				default:
					return 0, []uint16{0}, getError("invalid 3rd operand", line)
				}
			case IMM:
				switch inst.ops[2] {
				case REG:
					// add, sub
					sr1, err := getReg(line.fields[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					imm, err := getImm(line.fields[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid immediate", line)
					}
					dst, err := getReg(line.fields[3])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, 0, dst), imm}, nil
				default:
					return 0, []uint16{0}, getError("invalid 3rd operand", line)
				}
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		case IMM:
			switch inst.ops[1] {
			case REG:
				switch inst.ops[2] {
				case REG:
					// add, sub
					imm, err := getImm(line.fields[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid immediate", line)
					}
					sr2, err := getReg(line.fields[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					dst, err := getReg(line.fields[3])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, 0, sr2, dst), imm}, nil
				default:
					return 0, []uint16{0}, getError("invalid 3rd operand", line)
				}
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		default:
			return 0, []uint16{0}, getError("invalid 1st operand", line)
		}
	}

	return 0, []uint16{0}, getError("unable to encode", line)
}
