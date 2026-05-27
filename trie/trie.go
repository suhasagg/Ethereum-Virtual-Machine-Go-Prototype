package trie

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
)

type Node struct {
	Children map[byte]*Node
	Value    []byte
	HasValue bool
}

type Trie struct{ root *Node }

func New() *Trie { return &Trie{root: &Node{Children: map[byte]*Node{}}} }

func (t *Trie) Put(key string, value []byte) {
	n := t.root
	for _, nibble := range toNibbles([]byte(key)) {
		if n.Children == nil {
			n.Children = map[byte]*Node{}
		}
		if n.Children[nibble] == nil {
			n.Children[nibble] = &Node{Children: map[byte]*Node{}}
		}
		n = n.Children[nibble]
	}
	n.HasValue = true
	n.Value = append([]byte(nil), value...)
}

func (t *Trie) Get(key string) ([]byte, bool) {
	n := t.root
	for _, nibble := range toNibbles([]byte(key)) {
		if n == nil || n.Children[nibble] == nil {
			return nil, false
		}
		n = n.Children[nibble]
	}
	if !n.HasValue {
		return nil, false
	}
	return append([]byte(nil), n.Value...), true
}

func (t *Trie) RootHash() string { return hashNode(t.root) }

func hashNode(n *Node) string {
	if n == nil {
		return hashBytes([]byte("nil"))
	}
	childKeys := make([]int, 0, len(n.Children))
	for k := range n.Children {
		childKeys = append(childKeys, int(k))
	}
	sort.Ints(childKeys)
	payload := "node|"
	if n.HasValue {
		payload += "value:" + hex.EncodeToString(n.Value) + "|"
	}
	for _, k := range childKeys {
		payload += fmt.Sprintf("%x:%s|", k, hashNode(n.Children[byte(k)]))
	}
	return hashBytes([]byte(payload))
}

func hashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func toNibbles(key []byte) []byte {
	out := make([]byte, 0, len(key)*2)
	for _, b := range key {
		out = append(out, b>>4, b&0x0f)
	}
	return out
}
