// These tests exercise src/zlibs/SMTVerifier.sol through a solc-compiled
// harness and compare every result with the Go reference implementation in
// tests/smt. The Solidity library currently exposes leaf hashing and inclusion
// verification; non-inclusion is checked with the all-zero leaf and compressed
// reference proofs are expanded before being passed to the contract.
package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/clue-protocol/contract/tests/smt"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
	"github.com/stretchr/testify/require"
)

// ======================================================================
// Harness: compile and deploy tests/contracts/SMTVerifierHarness.sol
// ======================================================================

type smtHarness struct {
	contract *bind.BoundContract
	abi      abi.ABI
}

type smtLeafArg struct {
	Serial      uint32
	AccountHash [32]byte
}

// newSMTHarness compiles the Solidity wrapper with solc and deploys it to an
// in-process simulated EVM, so the test needs no RPC node or private key.
func newSMTHarness(t *testing.T) *smtHarness {
	t.Helper()

	abiJSON, bin := compileSMTHarness(t)
	parsed, err := abi.JSON(bytes.NewReader(abiJSON))
	require.NoError(t, err, "parse harness ABI")

	key, err := crypto.GenerateKey()
	require.NoError(t, err)
	deployer := crypto.PubkeyToAddress(key.PublicKey)

	balance := new(big.Int).Lsh(big.NewInt(1), 200) // plenty of gas money
	backend := simulated.NewBackend(
		types.GenesisAlloc{deployer: {Balance: balance}},
		simulated.WithBlockGasLimit(60_000_000),
	)
	t.Cleanup(func() { _ = backend.Close() })

	client := backend.Client()
	chainID, err := client.ChainID(context.Background())
	require.NoError(t, err)

	auth, err := bind.NewKeyedTransactorWithChainID(key, chainID)
	require.NoError(t, err)

	address, tx, _, err := bind.DeployContract(auth, parsed, common.FromHex(bin), client)
	require.NoError(t, err, "deploy SMTVerifierHarness")

	// The simulated backend is created with block period 0, so blocks are only
	// produced on demand.
	backend.Commit()

	receipt, err := bind.WaitMined(context.Background(), client, tx)
	require.NoError(t, err, "wait for harness deployment")
	require.Equal(t, types.ReceiptStatusSuccessful, receipt.Status, "harness deployment reverted")

	return &smtHarness{
		contract: bind.NewBoundContract(address, parsed, client, client, client),
		abi:      parsed,
	}
}

func (h *smtHarness) call(t *testing.T, method string, args ...interface{}) []interface{} {
	t.Helper()
	var out []interface{}
	err := h.contract.Call(&bind.CallOpts{Context: context.Background()}, &out, method, args...)
	require.NoError(t, err, "call %s", method)
	return out
}

func (h *smtHarness) callErr(method string, args ...interface{}) error {
	var out []interface{}
	return h.contract.Call(&bind.CallOpts{Context: context.Background()}, &out, method, args...)
}

func (h *smtHarness) treeDepth(t *testing.T) uint8 {
	t.Helper()
	out := h.call(t, "treeDepth")
	depth, ok := out[0].(uint8)
	require.True(t, ok, "treeDepth returned %T", out[0])
	return depth
}

func (h *smtHarness) leaf(t *testing.T, position uint64, accountHash smt.Hash) smt.Hash {
	t.Helper()
	return asSMTHash(t, h.call(t, "leaf", position, accountHash)[0])
}

func (h *smtHarness) leafBySerial(t *testing.T, serial uint32, accountHash smt.Hash) smt.Hash {
	t.Helper()
	leaf := smtLeafArg{serial, accountHash}
	return asSMTHash(t, h.call(t, "leafBySerial", leaf)[0])
}

func (h *smtHarness) verify(
	t *testing.T,
	root, leafHash smt.Hash,
	position uint64,
	siblings []smt.Hash,
	depth uint8,
) bool {
	t.Helper()
	out := h.call(t, "verify", root, leafHash, position, siblings, depth)
	ok, good := out[0].(bool)
	require.True(t, good, "verify returned %T", out[0])
	return ok
}

func (h *smtHarness) verifyLeaf(
	t *testing.T,
	root smt.Hash,
	serial uint32,
	accountHash smt.Hash,
	siblings []smt.Hash,
	depth uint8,
) bool {
	t.Helper()
	leaf := smtLeafArg{serial, accountHash}
	out := h.call(t, "verifyLeaf", root, leaf, siblings, depth)
	ok, good := out[0].(bool)
	require.True(t, good, "verifyLeaf returned %T", out[0])
	return ok
}

func asSMTHash(t *testing.T, v interface{}) smt.Hash {
	t.Helper()
	switch h := v.(type) {
	case [32]byte:
		return smt.Hash(h)
	case smt.Hash:
		return h
	default:
		t.Fatalf("unexpected ABI bytes32 type %T", v)
		return smt.Hash{}
	}
}

// ======================================================================
// Tests
// ======================================================================

func TestSMTVerifier(t *testing.T) {
	h := newSMTHarness(t)

	t.Run("depth", func(t *testing.T) {
		require.Equal(t, uint8(smt.Depth), h.treeDepth(t))
	})

	t.Run("leaf hashing matches reference", func(t *testing.T) {
		positions := []uint64{0, 1, 2, 3, 42, 888_888_889, ^uint64(0)}
		accounts := []smt.Hash{
			{},
			smt.Hash(crypto.Keccak256Hash([]byte("account-a"))),
			smt.Hash(crypto.Keccak256Hash([]byte("account-b"))),
			smt.Hash(crypto.Keccak256Hash([]byte("account-c"))),
		}

		for _, position := range positions {
			for _, account := range accounts {
				want := smt.LeafHash(position, account)
				require.Equal(t, want, h.leaf(t, position, account),
					"leaf(%d, %x)", position, account)
			}
		}
	})

	t.Run("serial leaf hashing matches reference", func(t *testing.T) {
		account := smt.Hash(crypto.Keccak256Hash([]byte("serial-account")))
		for _, position := range []uint64{1, 2, 42, 888_888_889} {
			serial := serialForPosition(position)
			require.Equal(t, smt.LeafHash(position, account), h.leafBySerial(t, serial, account),
				"leafBySerial(%d)", serial)
		}
	})

	t.Run("serial mapping matches SerialMapper", func(t *testing.T) {
		require.Equal(t, serialMin, serialForPosition(1))
		require.Equal(t, serialMax, serialForPosition(888_888_889))
	})

	t.Run("invalid serial fails closed", func(t *testing.T) {
		tree, accounts := buildReferenceTree(t)
		root := tree.Root()

		var position uint64
		var account smt.Hash
		for p, a := range accounts {
			position, account = p, a
			break
		}
		proof, err := tree.Prove(position)
		require.NoError(t, err)

		selector := crypto.Keccak256([]byte("SerialOutOfRange(uint32)"))[:4]
		for _, serial := range []uint32{0, serialMin - 1, serialMax + 1, ^uint32(0)} {
			require.False(t, h.verifyLeaf(t, root, serial, account, proof[:], smt.Depth),
				"verifyLeaf should reject serial %d", serial)

			err := h.callErr("leafBySerial", smtLeafArg{serial, account})
			require.Error(t, err, "leafBySerial should revert for serial %d", serial)
			data := revertData(err)
			require.NotNil(t, data, "missing revert data for serial %d", serial)
			require.GreaterOrEqual(t, len(data), 4)
			require.Equal(t, selector, data[:4], "expected SerialOutOfRange for serial %d", serial)
		}
	})

	t.Run("empty tree non-inclusion", func(t *testing.T) {
		tree := smt.New()
		root := tree.Root()
		require.Equal(t, smt.EmptyRoot(), root)

		for _, position := range []uint64{1, 2, 3, 17, 888_888_889} {
			proof, err := tree.Prove(position)
			require.NoError(t, err)

			// An empty slot is proven with the all-zero leaf hash.
			require.True(t, h.verify(t, root, smt.Hash{}, position, proof[:], smt.Depth),
				"empty slot %d", position)

			// The same path must not prove an occupied slot.
			account := smtAccount("occupied", position)
			require.False(t, h.verify(t, root, smt.LeafHash(position, account), position, proof[:], smt.Depth),
				"occupied slot %d", position)
		}
	})

	t.Run("inclusion proofs", func(t *testing.T) {
		tree, accounts := buildReferenceTree(t)
		root := tree.Root()

		for position, account := range accounts {
			proof, err := tree.Prove(position)
			require.NoError(t, err)

			leaf := smt.LeafHash(position, account)
			require.Equal(t, leaf, h.leaf(t, position, account))
			require.True(t, h.verify(t, root, leaf, position, proof[:], smt.Depth),
				"verify inclusion at %d", position)
			require.True(t, h.verifyLeaf(t, root, serialForPosition(position), account, proof[:], smt.Depth),
				"verifyLeaf inclusion at %d", position)
			require.True(t, smt.VerifyInclusion(root, position, account, proof),
				"reference inclusion at %d", position)
		}
	})

	t.Run("non-inclusion proofs", func(t *testing.T) {
		tree, accounts := buildReferenceTree(t)
		root := tree.Root()

		for _, position := range []uint64{2, 5, 9, 1_000_000, 888_888_889} {
			if _, occupied := accounts[position]; occupied {
				continue
			}
			proof, err := tree.Prove(position)
			require.NoError(t, err)

			require.True(t, h.verify(t, root, smt.Hash{}, position, proof[:], smt.Depth),
				"non-inclusion at %d", position)
			require.True(t, smt.VerifyNonInclusion(root, position, proof),
				"reference non-inclusion at %d", position)
		}
	})

	t.Run("deleted leaf becomes non-inclusion", func(t *testing.T) {
		tree := smt.New()
		position := uint64(12345)
		account := smtAccount("deleted", position)
		require.NoError(t, tree.Set(position, account))
		require.NoError(t, tree.Delete(position))

		proof, err := tree.Prove(position)
		require.NoError(t, err)

		root := tree.Root()
		require.Equal(t, smt.EmptyRoot(), root)
		require.True(t, h.verify(t, root, smt.Hash{}, position, proof[:], smt.Depth))
		require.False(t, h.verify(t, root, smt.LeafHash(position, account), position, proof[:], smt.Depth))
	})

	t.Run("bad proofs are rejected", func(t *testing.T) {
		tree, accounts := buildReferenceTree(t)
		root := tree.Root()

		var position uint64
		var account smt.Hash
		for p, a := range accounts {
			position, account = p, a
			break
		}
		proof, err := tree.Prove(position)
		require.NoError(t, err)
		leaf := smt.LeafHash(position, account)

		badRoot := root
		badRoot[0] ^= 0x01
		require.False(t, h.verify(t, badRoot, leaf, position, proof[:], smt.Depth), "wrong root")

		badLeaf := leaf
		badLeaf[0] ^= 0x01
		require.False(t, h.verify(t, root, badLeaf, position, proof[:], smt.Depth), "wrong leaf")

		require.False(t, h.verify(t, root, leaf, position+1, proof[:], smt.Depth), "wrong position")

		badProof := append([]smt.Hash(nil), proof[:]...)
		badProof[7][0] ^= 0x01
		require.False(t, h.verify(t, root, leaf, position, badProof, smt.Depth), "tampered sibling")

		require.False(t, h.verify(t, root, leaf, position, proof[:smt.Depth-1], smt.Depth), "short proof")
		longProof := append(append([]smt.Hash(nil), proof[:]...), smt.Hash{})
		require.False(t, h.verify(t, root, leaf, position, longProof, smt.Depth), "long proof")
		require.False(t, h.verify(t, root, leaf, position, proof[:], smt.Depth-1), "wrong depth")
		require.False(t, h.verify(t, root, leaf, position, proof[:], smt.Depth+1), "wrong depth")

		badAccount := account
		badAccount[0] ^= 0x01
		serial := serialForPosition(position)
		require.False(t, h.verifyLeaf(t, root, serial, badAccount, proof[:], smt.Depth), "wrong account")
		require.False(t, h.verifyLeaf(t, badRoot, serial, account, proof[:], smt.Depth), "wrong root (leaf overload)")
	})

	t.Run("position must fit the depth", func(t *testing.T) {
		tree, accounts := buildReferenceTree(t)
		root := tree.Root()

		var position uint64
		for p := range accounts {
			position = p
			break
		}
		proof, err := tree.Prove(position)
		require.NoError(t, err)
		leaf := smt.LeafHash(position, accounts[position])

		// Depth 30 address space is [0, 2^30). 2^30 is out of range.
		require.False(t, h.verify(t, root, leaf, uint64(1)<<smt.Depth, proof[:], smt.Depth))
		require.False(t, h.verify(t, root, leaf, ^uint64(0), proof[:], smt.Depth))
	})

	t.Run("depth 0 and 64 boundaries", func(t *testing.T) {
		position := uint64(0)
		account := smtAccount("depth-boundary", position)
		leaf := smt.LeafHash(position, account)

		// Depth 0: the leaf itself is the root.
		require.True(t, h.verify(t, leaf, leaf, 0, nil, 0))
		require.False(t, h.verify(t, leaf, leaf, 1, nil, 0), "position outside depth 0")

		// Depth 64: uint64 positions are fully addressable.
		siblings := make([]smt.Hash, 64)
		for i := range siblings {
			siblings[i] = smt.Hash(crypto.Keccak256Hash([]byte(fmt.Sprintf("sibling-%d", i))))
		}
		root := computeRootAtDepth(^uint64(0), leaf, siblings)
		require.True(t, h.verify(t, root, leaf, ^uint64(0), siblings, 64))
	})

	t.Run("depth above 64 reverts", func(t *testing.T) {
		err := h.callErr("verify", smt.Hash{}, smt.Hash{}, uint64(1), []smt.Hash{}, uint8(65))
		require.Error(t, err)

		selector := crypto.Keccak256([]byte("DepthTooLarge(uint8)"))[:4]
		data := revertData(err)
		if data == nil {
			require.Contains(t, err.Error(), "execution reverted")
			return
		}
		require.GreaterOrEqual(t, len(data), 4)
		require.Equal(t, selector, data[:4], "expected DepthTooLarge selector")
	})

	t.Run("compressed reference proofs expand to full proofs", func(t *testing.T) {
		tree, accounts := buildReferenceTree(t)
		root := tree.Root()

		for position, account := range accounts {
			proof, err := tree.Prove(position)
			require.NoError(t, err)

			compressed := proof.Compress()
			expanded, err := compressed.Expand()
			require.NoError(t, err)
			require.Equal(t, proof, expanded)

			require.True(t, h.verify(t, root, smt.LeafHash(position, account), position, expanded[:], smt.Depth))
		}
	})
}

// buildReferenceTree returns a deterministic tree and its position -> account
// hash map.
func buildReferenceTree(t *testing.T) (*smt.Tree, map[uint64]smt.Hash) {
	t.Helper()

	positions := []uint64{1, 3, 4, 7, 8, 15, 16, 31, 42, 1_000, 123_456, 888_888_889}
	accounts := make(map[uint64]smt.Hash, len(positions))
	tree := smt.New()

	for _, position := range positions {
		account := smtAccount("account", position)
		require.NoError(t, tree.Set(position, account))
		accounts[position] = account
	}
	return tree, accounts
}

const (
	serialMin    uint32 = 111_111_111
	serialMax    uint32 = 999_999_999
	serialOffset uint32 = 111_111_110
)

// serialForPosition mirrors SerialMapper.positionToSerial.
func serialForPosition(position uint64) uint32 {
	return uint32(position) + serialOffset
}

func smtAccount(prefix string, position uint64) smt.Hash {
	return smt.Hash(crypto.Keccak256Hash([]byte(fmt.Sprintf("%s:%d", prefix, position))))
}

func computeRootAtDepth(position uint64, leaf smt.Hash, siblings []smt.Hash) smt.Hash {
	node := leaf
	for level, sibling := range siblings {
		if (position>>uint(level))&1 == 1 {
			node = smt.NodeHash(sibling, node)
		} else {
			node = smt.NodeHash(node, sibling)
		}
	}
	return node
}

// ======================================================================
// solc discovery and compilation
// ======================================================================

func compileSMTHarness(t *testing.T) ([]byte, string) {
	t.Helper()

	root := repositoryRoot(t)
	solc := findSolc(t)

	cmd := exec.Command(
		solc,
		"--combined-json", "abi,bin",
		"--optimize",
		"--base-path", root,
		"tests/contracts/SMTVerifierHarness.sol",
	)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		var stderr string
		if exit, ok := err.(*exec.ExitError); ok {
			stderr = string(exit.Stderr)
		}
		t.Fatalf("solc failed: %v\n%s", err, stderr)
	}

	var result struct {
		Contracts map[string]struct {
			ABI json.RawMessage `json:"abi"`
			Bin string          `json:"bin"`
		} `json:"contracts"`
	}
	require.NoError(t, json.Unmarshal(out, &result), "parse solc --combined-json output")

	const key = "tests/contracts/SMTVerifierHarness.sol:SMTVerifierHarness"
	entry, ok := result.Contracts[key]
	require.True(t, ok, "harness missing from solc output (keys: %v)", keysOf(result.Contracts))
	require.NotEmpty(t, entry.Bin, "empty harness bytecode")

	return []byte(entry.ABI), entry.Bin
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	require.True(t, ok)
	return filepath.Dir(filepath.Dir(file))
}

var solcVersionRE = regexp.MustCompile(`Version:\s+(\d+)\.(\d+)\.(\d+)`)

func findSolc(t *testing.T) string {
	t.Helper()

	if path, err := exec.LookPath("solc"); err == nil && solcAtLeast(path, 0, 8, 20) {
		return path
	}

	// Hardhat downloads compilers into a cache; reuse one if present.
	platform := runtime.GOOS + "-" + runtime.GOARCH
	var cacheDirs []string
	if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
		cacheDirs = append(cacheDirs, filepath.Join(xdg, "hardhat-nodejs", "compilers-v2", platform))
	}
	if cache, err := os.UserCacheDir(); err == nil {
		cacheDirs = append(cacheDirs, filepath.Join(cache, "hardhat-nodejs", "compilers-v2", platform))
	}
	if home, err := os.UserHomeDir(); err == nil {
		cacheDirs = append(cacheDirs, filepath.Join(home, ".cache", "hardhat-nodejs", "compilers-v2", platform))
	}

	for _, dir := range cacheDirs {
		candidates, _ := filepath.Glob(filepath.Join(dir, "solc-*-v0.8.*"))
		sort.Sort(sort.Reverse(sort.StringSlice(candidates)))
		for _, candidate := range candidates {
			if solcAtLeast(candidate, 0, 8, 20) {
				return candidate
			}
		}
	}

	t.Skip("solc >= 0.8.20 not found; install solc or run `npx hardhat compile`")
	return ""
}

func solcAtLeast(path string, wantMajor, wantMinor, wantPatch int) bool {
	out, err := exec.Command(path, "--version").Output()
	if err != nil {
		return false
	}
	m := solcVersionRE.FindStringSubmatch(string(out))
	if m == nil {
		return false
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	patch, _ := strconv.Atoi(m[3])
	if major != wantMajor {
		return major > wantMajor
	}
	if minor != wantMinor {
		return minor > wantMinor
	}
	return patch >= wantPatch
}

func keysOf(m map[string]struct {
	ABI json.RawMessage `json:"abi"`
	Bin string          `json:"bin"`
}) string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return strings.Join(keys, ", ")
}
