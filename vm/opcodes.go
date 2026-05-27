package vm

const (
	STOP    byte = 0x00
	ADD     byte = 0x01
	SUB     byte = 0x03
	MUL     byte = 0x02
	DIV     byte = 0x04
	PUSH1   byte = 0x60
	SLOAD   byte = 0x54
	SSTORE  byte = 0x55
	BALANCE byte = 0x31
	RETURN  byte = 0xf3
)

var GasCost = map[byte]uint64{
	STOP: 0, ADD: 3, SUB: 3, MUL: 5, DIV: 5, PUSH1: 3,
	SLOAD: 50, SSTORE: 200, BALANCE: 20, RETURN: 0,
}
