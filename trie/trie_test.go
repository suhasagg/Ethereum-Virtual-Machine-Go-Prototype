package trie

import "testing"

func TestTriePutGetAndRootChanges(t *testing.T) {
	tr := New()
	empty := tr.RootHash()
	tr.Put("alice", []byte("100"))
	v, ok := tr.Get("alice")
	if !ok || string(v) != "100" {
		t.Fatalf("expected alice=100 got %q ok=%v", string(v), ok)
	}
	if tr.RootHash() == empty {
		t.Fatalf("root hash should change after put")
	}
}

func TestTrieRootIsDeterministicRegardlessOfInsertOrder(t *testing.T) {
	a := New()
	b := New()
	a.Put("alice", []byte("1"))
	a.Put("bob", []byte("2"))
	a.Put("carol", []byte("3"))
	b.Put("carol", []byte("3"))
	b.Put("alice", []byte("1"))
	b.Put("bob", []byte("2"))
	if a.RootHash() != b.RootHash() {
		t.Fatalf("root mismatch: %s != %s", a.RootHash(), b.RootHash())
	}
}
