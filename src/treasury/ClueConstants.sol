// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

/**
 * @title ClueConstants
 * @notice Shared public constants of the Clue Protocol.
 * @dev Abstract so it is inherited, never deployed on its own. Keeping the limits here
 *      gives every inheriting contract and every off-chain client one source for the
 *      same numbers.
 *
 *      Serial allocation caps how many Clue serials a Provider Code of a given grade may
 *      allocate. Route link caps how many Static Provider Codes may be linked to a Route
 *      Provider Code of a given grade.
 *
 *      NOTE: reference implementation, not audited.
 */
abstract contract ClueConstants {
    // Serial allocation, by Provider Code grade

    /// @notice Maximum serial allocation of a Grade S Provider Code.
    uint32 public constant MAX_SERIAL_ALLOCATION_GRADE_S = 500_000_000;

    /// @notice Maximum serial allocation of a Grade A Provider Code.
    uint32 public constant MAX_SERIAL_ALLOCATION_GRADE_A = 300_000_000;

    /// @notice Maximum serial allocation of a Grade B Provider Code.
    uint32 public constant MAX_SERIAL_ALLOCATION_GRADE_B = 150_000_000;

    // Static links per Route Provider Code, by Route grade

    /// @notice Maximum Static Provider Codes a Grade S Route may link.
    uint32 public constant MAX_LINKED_STATICS_GRADE_S = 40;

    /// @notice Maximum Static Provider Codes a Grade A Route may link.
    uint32 public constant MAX_LINKED_STATICS_GRADE_A = 15;
}
