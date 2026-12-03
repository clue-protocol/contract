// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";

/**
 * @title IClueAnchor
 * @notice Validation-and-signing surface of the anchor contract. {ClueRegistry} trusts an
 *         address granted the constrict role for this interface id to confirm Provider Code
 *         chain records through {ClueRegistry.update} and {ClueRegistry.updateBatch}.
 * @dev The anchor contract owns validator approval and calls the registry only once a
 *      record is confirmed. This interface deliberately carries no registry storage types:
 *      it is the anchor's own API, matched by ERC-165.
 *
 *      NOTE: reference implementation, not audited.
 */
interface IClueAnchor is IERC165 {
    /// @notice Version of `code` currently awaiting validator approval; 0 when none.
    function updatingVersionOf(uint32 code) external view returns (uint32);

    /// @notice Submits one validator approval for the open update of `code`.
    /// @dev The anchor resolves the open version and update hash itself and forwards the
    ///      confirmed record to the registry when the approval threshold is reached.
    function validatorSignUpdate(uint32 code, bytes calldata signature) external;
}
