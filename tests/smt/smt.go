// Package smt implements the Clue account Sparse Merkle Tree.
//
// This is the reference implementation used by the Solidity test suite. It
// mirrors the Go Host and must match contracts/src/zlibs/SMTVerifier.sol byte
// for byte:
//
//   - Fixed depth: Depth levels, 2^Depth leaf slots.
//   - Hash: Keccak-256 (the Ethereum one, not NIST SHA3-256).
//   - Leaf:  keccak256(0x00 || uint64_be(position) || accountHash)
//   - Node:  keccak256(0x01 || left || right)
//   - Empty leaf = 32 zero bytes. default[i+1] = Node(default[i], default[i]).
//   - Path: least-significant bit first. At level L the bit is
//     (position >> L) & 1; 0 means the node is the left child.
//   - Level 0 = leaves, level Depth = root.
package smt

import (
	"encoding/binary"
	"errors"
	"math/bits"

	"github.com/ethereum/go-ethereum/crypto"
)

const (
	// Depth is the tree height. 2^30 = 1,073,741,824 > MaxPosition.
	Depth = 30

	MinPosition uint64 = 1
	MaxPosition uint64 = 888_888_889

	leafPrefix byte = 0x00
	nodePrefix byte = 0x01
)

var (
	ErrPositionOutOfRange = errors.New("smt: position out of range")
	ErrBitmapOutOfRange   = errors.New("smt: bitmap has bits above depth")
	ErrHashCountMismatch  = errors.New("smt: bitmap popcount != number of hashes")
)

// Hash is a 32-byte Keccak-256 digest.
type Hash [32]byte

// EmptyLeaf is the hash of an empty slot (level 0 default).
var EmptyLeaf Hash

// DefaultHashes[i] is the hash of a completely empty subtree of height i:
// DefaultHashes[0] = EmptyLeaf (all zero), DefaultHashes[i+1] =
// NodeHash(DefaultHashes[i], DefaultHashes[i]), DefaultHashes[Depth] = empty
// root. Filled once in init(); treat as read-only.
var DefaultHashes [Depth + 1]Hash

func init() {
	DefaultHashes[0] = EmptyLeaf
	for i := 0; i < Depth; i++ {
		DefaultHashes[i+1] = NodeHash(DefaultHashes[i], DefaultHashes[i])
	}
}

// DefaultHash returns the hash of a completely empty subtree of the given
// height (0 = empty leaf, Depth = empty tree). It panics if level is out of
// range.
func DefaultHash(level int) Hash { return DefaultHashes[level] }

// EmptyRoot is the root of a tree with no leaves.
func EmptyRoot() Hash { return DefaultHashes[Depth] }

func keccak(parts ...[]byte) Hash {
	return Hash(crypto.Keccak256Hash(parts...))
}

// LeafHash = keccak256(0x00 || uint64_be(position) || accountHash).
func LeafHash(position uint64, accountHash Hash) Hash {
	var pos [8]byte
	binary.BigEndian.PutUint64(pos[:], position)
	return keccak([]byte{leafPrefix}, pos[:], accountHash[:])
}

// NodeHash = keccak256(0x01 || left || right).
func NodeHash(left, right Hash) Hash {
	return keccak([]byte{nodePrefix}, left[:], right[:])
}

func checkPosition(position uint64) error {
	if position < MinPosition || position > MaxPosition {
		return ErrPositionOutOfRange
	}
	return nil
}

// ---------------------------------------------------------------------------
// Tree
// ---------------------------------------------------------------------------

type nodeKey struct {
	level uint8
	index uint64
}

// Tree is an in-memory sparse tree. Only non-default nodes are stored, so
// memory is O(leaves * Depth) in the worst case. Replace the map with a
// database for production use. Tree is not safe for concurrent use.
type Tree struct {
	nodes map[nodeKey]Hash
}

// New returns an empty tree whose root is EmptyRoot().
func New() *Tree { return &Tree{nodes: make(map[nodeKey]Hash)} }

func (t *Tree) node(level int, index uint64) Hash {
	if h, ok := t.nodes[nodeKey{uint8(level), index}]; ok {
		return h
	}
	return DefaultHashes[level]
}

func (t *Tree) store(level int, index uint64, h Hash) {
	k := nodeKey{uint8(level), index}
	if h == DefaultHashes[level] {
		delete(t.nodes, k) // presence in the map == "non-default"
		return
	}
	t.nodes[k] = h
}

func (t *Tree) update(position uint64, leaf Hash) error {
	if err := checkPosition(position); err != nil {
		return err
	}
	h, idx := leaf, position
	for level := 0; level < Depth; level++ {
		t.store(level, idx, h)
		sibling := t.node(level, idx^1)
		if idx&1 == 0 {
			h = NodeHash(h, sibling)
		} else {
			h = NodeHash(sibling, h)
		}
		idx >>= 1
	}
	t.store(Depth, 0, h)
	return nil
}

// Set inserts or overwrites the account hash at position. Cost: Depth hashes.
func (t *Tree) Set(position uint64, accountHash Hash) error {
	return t.update(position, LeafHash(position, accountHash))
}

// Delete empties the slot at position. Deleting an empty slot is a no-op.
func (t *Tree) Delete(position uint64) error {
	return t.update(position, DefaultHashes[0])
}

// Has reports whether position currently holds a leaf.
func (t *Tree) Has(position uint64) bool {
	_, ok := t.nodes[nodeKey{0, position}]
	return ok
}

// Root returns the current root.
func (t *Tree) Root() Hash { return t.node(Depth, 0) }

// ---------------------------------------------------------------------------
// Proofs
// ---------------------------------------------------------------------------

// Proof is a full proof: exactly Depth sibling hashes, index 0 = leaf level.
// The same shape proves inclusion and non-inclusion.
type Proof [Depth]Hash

// Prove returns the sibling path for position, whether or not it is occupied.
func (t *Tree) Prove(position uint64) (Proof, error) {
	var p Proof
	if err := checkPosition(position); err != nil {
		return p, err
	}
	idx := position
	for level := 0; level < Depth; level++ {
		p[level] = t.node(level, idx^1)
		idx >>= 1
	}
	return p, nil
}

// CompressedProof sends only the non-default siblings. Bit L of Bitmap is set
// when the sibling at level L is non-default; Hashes holds those siblings in
// ascending level order.
type CompressedProof struct {
	Bitmap uint32
	Hashes []Hash
}

// Compress drops every sibling equal to the default hash of its level.
func (p Proof) Compress() CompressedProof {
	var c CompressedProof
	for level := 0; level < Depth; level++ {
		if p[level] != DefaultHashes[level] {
			c.Bitmap |= 1 << uint(level)
			c.Hashes = append(c.Hashes, p[level])
		}
	}
	return c
}

// Expand rebuilds the full proof, filling gaps with default hashes.
func (c CompressedProof) Expand() (Proof, error) {
	var p Proof
	if c.Bitmap>>Depth != 0 {
		return p, ErrBitmapOutOfRange
	}
	if bits.OnesCount32(c.Bitmap) != len(c.Hashes) {
		return p, ErrHashCountMismatch
	}
	next := 0
	for level := 0; level < Depth; level++ {
		if c.Bitmap&(1<<uint(level)) != 0 {
			p[level] = c.Hashes[next]
			next++
		} else {
			p[level] = DefaultHashes[level]
		}
	}
	return p, nil
}

func computeRoot(position uint64, leaf Hash, p Proof) Hash {
	h := leaf
	for level := 0; level < Depth; level++ {
		if (position>>uint(level))&1 == 0 {
			h = NodeHash(h, p[level])
		} else {
			h = NodeHash(p[level], h)
		}
	}
	return h
}

// VerifyInclusion checks that (position, accountHash) is a leaf under root.
func VerifyInclusion(root Hash, position uint64, accountHash Hash, p Proof) bool {
	if checkPosition(position) != nil {
		return false
	}
	return computeRoot(position, LeafHash(position, accountHash), p) == root
}

// VerifyNonInclusion checks that the slot at position is empty under root.
func VerifyNonInclusion(root Hash, position uint64, p Proof) bool {
	if checkPosition(position) != nil {
		return false
	}
	return computeRoot(position, DefaultHashes[0], p) == root
}

// VerifyCompressedInclusion expands the proof, then verifies inclusion.
func VerifyCompressedInclusion(root Hash, position uint64, accountHash Hash, c CompressedProof) bool {
	p, err := c.Expand()
	if err != nil {
		return false
	}
	return VerifyInclusion(root, position, accountHash, p)
}

// VerifyCompressedNonInclusion expands the proof, then verifies emptiness.
func VerifyCompressedNonInclusion(root Hash, position uint64, c CompressedProof) bool {
	p, err := c.Expand()
	if err != nil {
		return false
	}
	return VerifyNonInclusion(root, position, p)
}
