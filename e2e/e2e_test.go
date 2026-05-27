package e2e

import (
	"testing"

	"evm-go-prototype/core"
	"evm-go-prototype/vm"
)

func TestE2EMultipleBlocksTransferAndContractState(t *testing.T) {
	st := core.NewState()
	st.GetOrCreate("alice").Balance = 1_000_000
	st.GetOrCreate("bob").Balance = 50_000
	st.SetCode("store", []byte{vm.PUSH1, 77, vm.PUSH1, 5, vm.SSTORE, vm.PUSH1, 5, vm.SLOAD, vm.RETURN})

	chain := core.NewChain(st)
	b1 := chain.ApplyBlock([]core.Transaction{{From: "alice", To: "bob", Value: 10_000, GasLimit: 22000, GasPrice: 1, Nonce: 0}})
	if len(b1.Receipts) != 1 || !b1.Receipts[0].Success {
		t.Fatalf("block 1 failed: %+v", b1.Receipts)
	}

	b2 := chain.ApplyBlock([]core.Transaction{{From: "alice", To: "store", GasLimit: 1000, GasPrice: 1, Nonce: 1}})
	if len(b2.Receipts) != 1 || !b2.Receipts[0].Success {
		t.Fatalf("block 2 failed: %+v", b2.Receipts)
	}
	if got := st.GetStorage("store", 5); got != 77 {
		t.Fatalf("expected storage 77 got %d", got)
	}
	if len(chain.Blocks) != 2 {
		t.Fatalf("expected 2 blocks got %d", len(chain.Blocks))
	}
	if chain.Blocks[1].ParentHash != chain.Blocks[0].Hash {
		t.Fatalf("parent hash mismatch")
	}
}

func TestE2EInvalidTransactionProducesFailedReceiptButBlockContinues(t *testing.T) {
	st := core.NewState()
	st.GetOrCreate("alice").Balance = 1_000_000
	chain := core.NewChain(st)
	b := chain.ApplyBlock([]core.Transaction{
		{From: "alice", To: "bob", Value: 1, GasLimit: 22000, GasPrice: 1, Nonce: 7},
		{From: "alice", To: "bob", Value: 2, GasLimit: 22000, GasPrice: 1, Nonce: 0},
	})
	if len(b.Receipts) != 2 {
		t.Fatalf("expected 2 receipts")
	}
	if b.Receipts[0].Success {
		t.Fatalf("first tx should fail")
	}
	if !b.Receipts[1].Success {
		t.Fatalf("second tx should succeed: %+v", b.Receipts[1])
	}
}

func TestE2EBlockStateRootsChangeAcrossBlocks(t *testing.T) {
	st := core.NewState()
	st.GetOrCreate("alice").Balance = 1_000_000
	st.SetCode("store", []byte{vm.PUSH1, 88, vm.PUSH1, 9, vm.SSTORE})
	chain := core.NewChain(st)

	b1 := chain.ApplyBlock([]core.Transaction{{From: "alice", To: "bob", Value: 5, GasLimit: 22000, GasPrice: 1, Nonce: 0}})
	b2 := chain.ApplyBlock([]core.Transaction{{From: "alice", To: "store", GasLimit: 1000, GasPrice: 1, Nonce: 1}})

	if b1.StateRoot == "" || b2.StateRoot == "" {
		t.Fatalf("missing state roots")
	}
	if b1.StateRoot == b2.StateRoot {
		t.Fatalf("expected different state roots across state-changing blocks")
	}
	if b2.StateRoot != st.StateRoot() {
		t.Fatalf("latest block state root should equal current state root")
	}
}
