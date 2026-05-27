package vm

import "fmt"

type StateDB interface {
	GetBalance(address string) uint64
	GetStorage(contract string, key uint64) uint64
	SetStorage(contract string, key uint64, value uint64)
}

type ExecutionContext struct {
	State    StateDB
	Contract string
	Caller   string
	GasLimit uint64
}

type Result struct {
	Return  []uint64
	GasUsed uint64
	Logs    []string
}

type VM struct{}

func New() *VM { return &VM{} }

func (v *VM) Execute(code []byte, ctx ExecutionContext) (Result, error) {
	pc := 0
	stack := make([]uint64, 0)
	gasUsed := uint64(0)
	charge := func(op byte) error {
		gasUsed += GasCost[op]
		if gasUsed > ctx.GasLimit {
			return fmt.Errorf("out of gas")
		}
		return nil
	}
	pop := func() (uint64, error) {
		if len(stack) == 0 {
			return 0, fmt.Errorf("stack underflow")
		}
		x := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		return x, nil
	}
	push := func(x uint64) { stack = append(stack, x) }

	for pc < len(code) {
		op := code[pc]
		pc++
		if err := charge(op); err != nil {
			return Result{GasUsed: gasUsed}, err
		}

		switch op {
		case STOP:
			return Result{GasUsed: gasUsed}, nil
		case PUSH1:
			if pc >= len(code) {
				return Result{GasUsed: gasUsed}, fmt.Errorf("PUSH1 missing operand")
			}
			push(uint64(code[pc]))
			pc++
		case ADD:
			a, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			b, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			push(a + b)
		case SUB:
			a, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			b, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			push(b - a)
		case MUL:
			a, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			b, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			push(a * b)
		case DIV:
			a, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			b, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			if a == 0 {
				push(0)
			} else {
				push(b / a)
			}
		case SSTORE:
			key, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			val, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			ctx.State.SetStorage(ctx.Contract, key, val)
		case SLOAD:
			key, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			push(ctx.State.GetStorage(ctx.Contract, key))
		case BALANCE:
			id, err := pop()
			if err != nil {
				return Result{GasUsed: gasUsed}, err
			}
			push(ctx.State.GetBalance(fmt.Sprintf("0x%02x", id)))
		case RETURN:
			out := append([]uint64(nil), stack...)
			return Result{Return: out, GasUsed: gasUsed}, nil
		default:
			return Result{GasUsed: gasUsed}, fmt.Errorf("invalid opcode 0x%x", op)
		}
	}
	return Result{GasUsed: gasUsed}, nil
}
