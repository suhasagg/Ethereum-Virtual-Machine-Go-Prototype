package core

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	"evm-go-prototype/trie"
)

type Address string

type Account struct {
	Address Address
	Balance uint64
	Nonce   uint64
	Code    []byte
	Storage map[uint64]uint64
}

type State struct {
	accounts map[Address]*Account
}

func NewState() *State { return &State{accounts: make(map[Address]*Account)} }

func (s *State) GetOrCreate(addr Address) *Account {
	if acc, ok := s.accounts[addr]; ok {
		return acc
	}
	acc := &Account{Address: addr, Storage: make(map[uint64]uint64)}
	s.accounts[addr] = acc
	return acc
}

func (s *State) Get(addr Address) (*Account, bool) { acc, ok := s.accounts[addr]; return acc, ok }

func (s *State) SetCode(addr Address, code []byte) {
	acc := s.GetOrCreate(addr)
	acc.Code = append([]byte(nil), code...)
}

func (s *State) Transfer(from, to Address, amount uint64) error {
	f := s.GetOrCreate(from)
	t := s.GetOrCreate(to)
	if f.Balance < amount {
		return fmt.Errorf("insufficient balance: have %d need %d", f.Balance, amount)
	}
	f.Balance -= amount
	t.Balance += amount
	return nil
}

// StateRoot builds a simplified Merkle Patricia Trie-like root over all accounts.
// Real Ethereum uses a hexary Merkle Patricia Trie plus RLP encoding. This
// prototype keeps the trie simple but still demonstrates deterministic root
// computation from account keys and encoded account values.
func (s *State) StateRoot() string {
	tr := trie.New()
	addrs := make([]string, 0, len(s.accounts))
	for addr := range s.accounts {
		addrs = append(addrs, string(addr))
	}
	sort.Strings(addrs)
	for _, addr := range addrs {
		acc := s.accounts[Address(addr)]
		tr.Put(addr, []byte(acc.EncodeForTrie()))
	}
	return tr.RootHash()
}

// Hash is kept for compatibility with earlier code. It now returns the trie root.
func (s *State) Hash() string { return s.StateRoot() }

func (a *Account) StorageRoot() string {
	tr := trie.New()
	keys := make([]int, 0, len(a.Storage))
	for k := range a.Storage {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	for _, k := range keys {
		tr.Put(fmt.Sprintf("%d", k), []byte(fmt.Sprintf("%d", a.Storage[uint64(k)])))
	}
	return tr.RootHash()
}

func (a *Account) CodeHash() string {
	sum := sha256.Sum256(a.Code)
	return hex.EncodeToString(sum[:])
}

func (a *Account) EncodeForTrie() string {
	parts := []string{
		fmt.Sprintf("balance=%d", a.Balance),
		fmt.Sprintf("nonce=%d", a.Nonce),
		"codeHash=" + a.CodeHash(),
		"storageRoot=" + a.StorageRoot(),
	}
	return strings.Join(parts, ";")
}

type Transaction struct {
	From     Address
	To       Address
	Value    uint64
	GasLimit uint64
	GasPrice uint64
	Nonce    uint64
	Data     []byte
}

func (tx Transaction) Hash() string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%d:%d:%d:%d:%x", tx.From, tx.To, tx.Value, tx.GasLimit, tx.GasPrice, tx.Nonce, tx.Data)))
	return hex.EncodeToString(sum[:])
}

type Receipt struct {
	TxHash  string
	Success bool
	GasUsed uint64
	Return  []uint64
	Error   string
	Logs    []string
}

type Block struct {
	Height       uint64
	ParentHash   string
	Transactions []Transaction
	Receipts     []Receipt
	StateRoot    string
	Hash         string
}

func (s *State) GetBalance(address string) uint64 {
	return s.GetOrCreate(Address(address)).Balance
}

func (s *State) GetStorage(contract string, key uint64) uint64 {
	return s.GetOrCreate(Address(contract)).Storage[key]
}

func (s *State) SetStorage(contract string, key uint64, value uint64) {
	s.GetOrCreate(Address(contract)).Storage[key] = value
}
