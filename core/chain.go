package core

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"evm-go-prototype/vm"
)

type Chain struct {
	State  *State
	Blocks []Block
	evm    *vm.VM
}

func NewChain(genesis *State) *Chain {
	if genesis == nil {
		genesis = NewState()
	}
	return &Chain{State: genesis, evm: vm.New()}
}

func (c *Chain) ApplyBlock(txs []Transaction) Block {
	height := uint64(len(c.Blocks) + 1)
	parent := "GENESIS"
	if len(c.Blocks) > 0 {
		parent = c.Blocks[len(c.Blocks)-1].Hash
	}
	block := Block{Height: height, ParentHash: parent, Transactions: txs}
	for _, tx := range txs {
		block.Receipts = append(block.Receipts, c.ApplyTransaction(tx))
	}
	block.StateRoot = c.State.Hash()
	block.Hash = hashBlock(block)
	c.Blocks = append(c.Blocks, block)
	return block
}

func (c *Chain) ApplyTransaction(tx Transaction) Receipt {
	receipt := Receipt{TxHash: tx.Hash()}
	sender := c.State.GetOrCreate(tx.From)
	gasFee := tx.GasLimit * tx.GasPrice
	totalCost := tx.Value + gasFee

	if sender.Nonce != tx.Nonce {
		receipt.Error = fmt.Sprintf("bad nonce: have %d want %d", tx.Nonce, sender.Nonce)
		return receipt
	}
	if sender.Balance < totalCost {
		receipt.Error = "insufficient balance for value plus gas"
		return receipt
	}

	sender.Balance -= gasFee
	sender.Nonce++
	if tx.Value > 0 {
		if err := c.State.Transfer(tx.From, tx.To, tx.Value); err != nil {
			receipt.Error = err.Error()
			return receipt
		}
	}

	to := c.State.GetOrCreate(tx.To)
	code := tx.Data
	if len(code) == 0 {
		code = to.Code
	}
	if len(code) > 0 {
		result, err := c.evm.Execute(code, vm.ExecutionContext{State: c.State, Contract: string(tx.To), Caller: string(tx.From), GasLimit: tx.GasLimit})
		receipt.GasUsed = result.GasUsed
		receipt.Return = result.Return
		receipt.Logs = result.Logs
		refund := (tx.GasLimit - min(tx.GasLimit, result.GasUsed)) * tx.GasPrice
		sender.Balance += refund
		if err != nil {
			receipt.Error = err.Error()
			return receipt
		}
	} else {
		receipt.GasUsed = 21000
		if receipt.GasUsed > tx.GasLimit {
			receipt.Error = "out of gas for transfer"
			return receipt
		}
		sender.Balance += (tx.GasLimit - receipt.GasUsed) * tx.GasPrice
	}
	receipt.Success = true
	return receipt
}

func min(a, b uint64) uint64 {
	if a < b {
		return a
	}
	return b
}

func hashBlock(b Block) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%d:%s:%s:%d", b.Height, b.ParentHash, b.StateRoot, len(b.Transactions))))
	return hex.EncodeToString(h[:])
}
