package main

import (
	"fmt"

	"evm-go-prototype/core"
	"evm-go-prototype/vm"
)

func main() {
	state := core.NewState()
	alice := state.GetOrCreate("alice")
	alice.Balance = 1_000_000
	contract := core.Address("counter")
	state.SetCode(contract, []byte{vm.PUSH1, 7, vm.PUSH1, 1, vm.SSTORE, vm.PUSH1, 1, vm.SLOAD, vm.RETURN})

	chain := core.NewChain(state)
	block := chain.ApplyBlock([]core.Transaction{{From: "alice", To: contract, GasLimit: 1000, GasPrice: 1, Nonce: 0}})
	fmt.Printf("block=%d hash=%s success=%v return=%v gas=%d\n", block.Height, block.Hash, block.Receipts[0].Success, block.Receipts[0].Return, block.Receipts[0].GasUsed)
}
