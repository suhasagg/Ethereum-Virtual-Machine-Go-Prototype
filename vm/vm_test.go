package vm

import "testing"

type memState struct {
	storage  map[string]map[uint64]uint64
	balances map[string]uint64
}

func newMemState() *memState {
	return &memState{storage: map[string]map[uint64]uint64{}, balances: map[string]uint64{}}
}
func (m *memState) GetBalance(a string) uint64 { return m.balances[a] }
func (m *memState) GetStorage(c string, k uint64) uint64 {
	if m.storage[c] == nil {
		return 0
	}
	return m.storage[c][k]
}
func (m *memState) SetStorage(c string, k, v uint64) {
	if m.storage[c] == nil {
		m.storage[c] = map[uint64]uint64{}
	}
	m.storage[c][k] = v
}

func TestVMArithmeticReturn(t *testing.T) {
	st := newMemState()
	res, err := New().Execute([]byte{PUSH1, 2, PUSH1, 3, ADD, RETURN}, ExecutionContext{State: st, Contract: "c", GasLimit: 100})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Return) != 1 || res.Return[0] != 5 {
		t.Fatalf("expected 5, got %+v", res.Return)
	}
}

func TestVMStorageRoundTrip(t *testing.T) {
	st := newMemState()
	code := []byte{PUSH1, 9, PUSH1, 1, SSTORE, PUSH1, 1, SLOAD, RETURN}
	res, err := New().Execute(code, ExecutionContext{State: st, Contract: "c", GasLimit: 1000})
	if err != nil {
		t.Fatal(err)
	}
	if st.GetStorage("c", 1) != 9 {
		t.Fatalf("storage not set")
	}
	if len(res.Return) != 1 || res.Return[0] != 9 {
		t.Fatalf("expected return 9, got %+v", res.Return)
	}
}

func TestVMOutOfGas(t *testing.T) {
	_, err := New().Execute([]byte{PUSH1, 1, PUSH1, 2, ADD, RETURN}, ExecutionContext{State: newMemState(), Contract: "c", GasLimit: 2})
	if err == nil {
		t.Fatal("expected out of gas")
	}
}
