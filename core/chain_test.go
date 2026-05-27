package core

import (
	"evm-go-prototype/vm"
	"testing"
)

func TestTransferTransaction(t *testing.T) {
	st := NewState()
	st.GetOrCreate("alice").Balance = 100_000
	ch := NewChain(st)
	tx := Transaction{From: "alice", To: "bob", Value: 1000, GasLimit: 22000, GasPrice: 1, Nonce: 0}
	r := ch.ApplyTransaction(tx)
	if !r.Success {
		t.Fatalf("expected success: %+v", r)
	}
	bob, _ := st.Get("bob")
	if bob.Balance != 1000 {
		t.Fatalf("expected bob=1000 got %d", bob.Balance)
	}
	if st.GetOrCreate("alice").Nonce != 1 {
		t.Fatalf("nonce not incremented")
	}
}

func TestContractExecutionTransaction(t *testing.T) {
	st := NewState()
	st.GetOrCreate("alice").Balance = 100_000
	st.SetCode("counter", []byte{vm.PUSH1, 42, vm.PUSH1, 2, vm.SSTORE, vm.PUSH1, 2, vm.SLOAD, vm.RETURN})
	ch := NewChain(st)
	r := ch.ApplyTransaction(Transaction{From: "alice", To: "counter", GasLimit: 1000, GasPrice: 1, Nonce: 0})
	if !r.Success {
		t.Fatalf("expected success: %+v", r)
	}
	if st.GetStorage("counter", 2) != 42 {
		t.Fatalf("storage not updated")
	}
	if len(r.Return) != 1 || r.Return[0] != 42 {
		t.Fatalf("bad return: %+v", r.Return)
	}
}

func TestBadNonceRejected(t *testing.T) {
	st := NewState()
	st.GetOrCreate("alice").Balance = 100_000
	ch := NewChain(st)
	r := ch.ApplyTransaction(Transaction{From: "alice", To: "bob", Value: 1, GasLimit: 22000, GasPrice: 1, Nonce: 7})
	if r.Success || r.Error == "" {
		t.Fatalf("expected bad nonce failure, got %+v", r)
	}
}

func TestApplyBlockCreatesReceiptAndHash(t *testing.T) {
	st := NewState()
	st.GetOrCreate("alice").Balance = 100_000
	ch := NewChain(st)
	b := ch.ApplyBlock([]Transaction{{From: "alice", To: "bob", Value: 100, GasLimit: 22000, GasPrice: 1, Nonce: 0}})
	if b.Height != 1 || b.Hash == "" || b.StateRoot == "" {
		t.Fatalf("bad block: %+v", b)
	}
	if len(b.Receipts) != 1 || !b.Receipts[0].Success {
		t.Fatalf("bad receipts: %+v", b.Receipts)
	}
}

func TestStateRootUsesTrieAndChangesAfterTransfer(t *testing.T) {
	st := NewState()
	st.GetOrCreate("alice").Balance = 100_000
	before := st.StateRoot()
	ch := NewChain(st)
	r := ch.ApplyTransaction(Transaction{From: "alice", To: "bob", Value: 1000, GasLimit: 22000, GasPrice: 1, Nonce: 0})
	if !r.Success {
		t.Fatalf("tx failed: %+v", r)
	}
	after := st.StateRoot()
	if before == after {
		t.Fatalf("state root should change after state transition")
	}
}

func TestStorageRootChangesAfterSSTORE(t *testing.T) {
	st := NewState()
	st.GetOrCreate("alice").Balance = 100_000
	st.SetCode("counter", []byte{vm.PUSH1, 42, vm.PUSH1, 2, vm.SSTORE})
	before := st.GetOrCreate("counter").StorageRoot()
	ch := NewChain(st)
	r := ch.ApplyTransaction(Transaction{From: "alice", To: "counter", GasLimit: 1000, GasPrice: 1, Nonce: 0})
	if !r.Success {
		t.Fatalf("tx failed: %+v", r)
	}
	after := st.GetOrCreate("counter").StorageRoot()
	if before == after {
		t.Fatalf("storage root should change after SSTORE")
	}
}
