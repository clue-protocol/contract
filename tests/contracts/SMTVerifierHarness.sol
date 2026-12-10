// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.20;

import {SMTVerifier} from "../../src/zlibs/SMTVerifier.sol";

/// @dev Thin external wrapper around the internal {SMTVerifier} library so the
///      Go test suite can exercise it through eth_call.
contract SMTVerifierHarness {
    function treeDepth() external pure returns (uint8) {
        return SMTVerifier.DEPTH;
    }

    function leaf(uint64 position, bytes32 accountHash) external pure returns (bytes32) {
        return SMTVerifier.leaf(position, accountHash);
    }

    function leafBySerial(SMTVerifier.Leaf calldata clueLeaf) external pure returns (bytes32) {
        return SMTVerifier.leaf(clueLeaf);
    }

    function verify(
        bytes32 root,
        bytes32 leafHash,
        uint64 position,
        bytes32[] calldata siblings,
        uint8 levels
    ) external pure returns (bool) {
        return SMTVerifier.verify(root, leafHash, position, siblings, levels);
    }

    function verifyLeaf(
        bytes32 root,
        SMTVerifier.Leaf calldata clueLeaf,
        bytes32[] calldata siblings,
        uint8 levels
    ) external pure returns (bool) {
        return SMTVerifier.verify(root, clueLeaf, siblings, levels);
    }
}
