// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.20;

import {SerialMapper} from "./SerialMapper.sol";

/// @title SMTVerifier
/// @notice Verifies Clue account inclusion proofs against a Clue account
///         Sparse Merkle Tree (SMT) root.
///
/// Hashing convention — MUST match the Go Host and the TypeScript client
/// byte-for-byte (see "Shared test vectors" in the technical note §9):
///
///   leaf     = keccak256(0x00 || uint64_be(position) || accountHash)
///   internal = keccak256(0x01 || left || right)
///
/// Two entry points:
///   * verify(root, leafHash, position, siblings, depth)  — position explicit
///   * verify(root, Leaf, siblings, depth)                — position in Leaf
/// Both are equivalent; the second is a convenience wrapper.
library SMTVerifier {
    /// @dev RFC 6962-style domain separation: a leaf hash can never be
    ///      reinterpreted as an internal-node hash, or vice versa.
    uint8 internal constant LEAF_PREFIX = 0x00;
    uint8 internal constant NODE_PREFIX = 0x01;

    /// @dev Smallest depth that covers every position produced by
    ///      SerialMapper (max position 888,888,889 < 2^30).
    ///      Host, validators, and clients MUST all use this value.
    uint8 internal constant DEPTH = 30;

    /// @dev A Clue account leaf. Carries its own `serial`; the SMT position is
    ///      derived through SerialMapper.serialToPosition, so callers that
    ///      already hold a leaf record do not thread `position` separately.
    struct Leaf {
        uint32  serial;
        bytes32 accountHash;
    }

    error DepthTooLarge(uint8 depth);

    // ------------------------------------------------------------------
    // Leaf hashing
    // ------------------------------------------------------------------

    /// @notice Leaf hash for an account at `position`.
    /// @param position    SMT position (see SerialMapper.serialToPosition).
    /// @param accountHash Hash of the account record (Clue ID, destination,
    ///                    verification flags, lifecycle state, ...).
    function leaf(uint64 position, bytes32 accountHash)
        internal
        pure
        returns (bytes32)
    {
        return keccak256(abi.encodePacked(LEAF_PREFIX, position, accountHash));
    }

    /// @notice Leaf hash for a self-describing {Leaf}.
    function leaf(Leaf calldata clueLeaf) internal pure returns (bytes32) {
        return leaf(
            SerialMapper.serialToPosition(clueLeaf.serial),
            clueLeaf.accountHash
        );
    }

    // ------------------------------------------------------------------
    // Verification
    // ------------------------------------------------------------------

    /// @notice Verifies an inclusion proof for `leafHash` at `position`.
    /// @param root       Accepted SMT root (from the L2 registry).
    /// @param leafHash   Output of {leaf}.
    /// @param position   SMT position of the account (path bits).
    /// @param siblings   Sibling hashes, bottom-up. Exactly `depth` entries.
    /// @param depth      Tree depth; protocol callers pass {DEPTH}.
    /// @return true iff the recomputed root equals `root`.
    /// @dev Fails closed (returns false) on any malformed input. Only a
    ///      programming error (depth > 64) reverts.
    function verify(
        bytes32 root,
        bytes32 leafHash,
        uint64 position,
        bytes32[] calldata siblings,
        uint8 depth
    ) internal pure returns (bool) {
        if (depth > 64) revert DepthTooLarge(depth); // uint64 path space
        if (siblings.length != depth) return false;
        // Position must fit inside the tree's addressable key space.
        if (depth < 64 && position >= (uint64(1) << depth)) return false;

        bytes32 node = leafHash;
        for (uint8 i = 0; i < depth; ++i) {
            bytes32 sibling = siblings[i];
            if (((position >> i) & 1) == 1) {
                // Bit set -> current node is the right child.
                node = keccak256(abi.encodePacked(NODE_PREFIX, sibling, node));
            } else {
                node = keccak256(abi.encodePacked(NODE_PREFIX, node, sibling));
            }
        }
        return node == root;
    }

    /// @notice Overload of {verify} that takes a self-describing {Leaf}.
    /// @dev Resolves the SMT position from the leaf's serial, recomputes the
    ///      leaf hash, then delegates to the position-aware path. Because the
    ///      position lives inside the leaf preimage, the serial→position→account
    ///      binding is preserved even though the caller does not pass `position`
    ///      separately. Invalid serials fail closed.
    function verify(
        bytes32 root,
        Leaf calldata clueLeaf,
        bytes32[] calldata siblings,
        uint8 depth
    ) internal pure returns (bool) {
        if (!SerialMapper.isValidSerial(clueLeaf.serial)) return false;

        uint64 position = SerialMapper.serialToPosition(clueLeaf.serial);
        return verify(
            root,
            leaf(position, clueLeaf.accountHash),
            position,
            siblings,
            depth
        );
    }
}