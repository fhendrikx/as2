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
		case opREG:
			// push, pop, inc, dec
			sr1, err := getREG(line.list[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid register", line)
			}
			return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, 0, 0)}, nil
		case opRSP:
			// error
			return 0, []uint16{0}, getError("invalid instruction", line)
		case opFLG:
			// set, clr
			flg, err := getFLG(line.list[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid flag", line)
			}
			return inst.size, []uint16{getEncoding(inst.opc, cond, (flg&12)>>2, (flg & 3), 0)}, nil
		case opIMM:
			// push
			imm, err := getIMM(line.list[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid immediate", line)
			}
			return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0), imm}, nil
		case opDIR:
			// error
			return 0, []uint16{0}, getError("invalid instruction", line)
		case opIND:
			// error
			return 0, []uint16{0}, getError("invalid instruction", line)
		case opLBL:
			// jmp, call
			adr, err := sym.FindSymbol(line.list[1])
			if err != nil {
				return 0, []uint16{0}, getError("invalid label", line)
			}
			return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0), adr}, nil
		default:
			return 0, []uint16{0}, getError("invalid 1st operand", line)
		}
	} else if len(inst.ops) == 2 {
		//
		// 2 operands
		//

		switch inst.ops[0] {
		case opREG:
			switch inst.ops[1] {
			case opREG:
				// cpy, add, sub
				sr1, err := getREG(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				sr2, err := getREG(line.list[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, sr2, sr2)}, nil
			case opRSP:
				// cpy
				sr1, err := getREG(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, 0, 0)}, nil
			case opIMM:
				// error
				return 0, []uint16{0}, getError("invalid instruction", line)
			case opDIR:
				// cpy
				sr1, err := getREG(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				dir, err := getDIR(line.list[2], sym)
				if err != nil {
					return 0, []uint16{0}, getError("invalid direct", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, 0, 0), dir}, nil
			case opIND:
				// cpy
				sr1, err := getREG(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				dst, _, err := getIND(line.list[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid indirect", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, dst, dst)}, nil
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		case opRSP:
			switch inst.ops[1] {
			case opREG:
				// cpy
				sr2, err := getREG(line.list[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, sr2, sr2)}, nil
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		case opIMM:
			switch inst.ops[1] {
			case opREG:
				// cpy
				imm, err := getIMM(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid immediate", line)
				}
				dst, err := getREG(line.list[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, dst), imm}, nil
			case opRSP:
				// cpy
				imm, err := getIMM(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid immediate", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, 0), imm}, nil
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		case opDIR:
			switch inst.ops[1] {
			case opREG:
				// cpy
				dir, err := getDIR(line.list[1], sym)
				if err != nil {
					return 0, []uint16{0}, getError("invalid direct", line)
				}
				dst, err := getREG(line.list[2])
				if err != nil {
					return 0, []uint16{0}, getError("invalid register", line)
				}
				return inst.size, []uint16{getEncoding(inst.opc, cond, 0, 0, dst), dir}, nil
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		case opIND:
			switch inst.ops[1] {
			case opREG:
				// cpy
				sr1, _, err := getIND(line.list[1])
				if err != nil {
					return 0, []uint16{0}, getError("invalid indirect", line)
				}
				dst, err := getREG(line.list[2])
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
		case opREG:
			switch inst.ops[1] {
			case opREG:
				switch inst.ops[2] {
				case opREG:
					// add, sub
					sr1, err := getREG(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					sr2, err := getREG(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					dst, err := getREG(line.list[3])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, sr2, dst)}, nil
				default:
					return 0, []uint16{0}, getError("invalid 3rd operand", line)
				}
			case opIMM:
				switch inst.ops[2] {
				case opREG:
					// add, sub
					sr1, err := getREG(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					imm, err := getIMM(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid immediate", line)
					}
					dst, err := getREG(line.list[3])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, 0, dst), imm}, nil
				default:
					return 0, []uint16{0}, getError("invalid 3rd operand", line)
				}
			case opIND:
				switch inst.ops[2] {
				case opOFF:
					// cpy
					sr1, err := getREG(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					ind, off, err := getIND(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid indirect", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, sr1, 0, ind), off}, nil

				default:
					return 0, []uint16{0}, getError("invalid 3rd operand", line)
				}
			default:
				return 0, []uint16{0}, getError("invalid 2nd operand", line)
			}
		case opIMM:
			switch inst.ops[1] {
			case opREG:
				switch inst.ops[2] {
				case opREG:
					// add, sub
					imm, err := getIMM(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid immediate", line)
					}
					sr2, err := getREG(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					dst, err := getREG(line.list[3])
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
		case opIND:
			switch inst.ops[1] {
			case opOFF:
				switch inst.ops[2] {
				case opREG:
					// cpy
					ind, off, err := getIND(line.list[1])
					if err != nil {
						return 0, []uint16{0}, getError("invalid indirect", line)
					}
					dst, err := getREG(line.list[2])
					if err != nil {
						return 0, []uint16{0}, getError("invalid register", line)
					}
					return inst.size, []uint16{getEncoding(inst.opc, cond, ind, 0, dst), off}, nil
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
