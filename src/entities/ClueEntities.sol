// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {ClueOrganisation} from "./ClueOrganisation.sol";
import {ClueSentinel} from "./ClueSentinel.sol";
import {IClueSentinel} from "./IClueSentinel.sol";

/**
 * @title ClueEntities
 * @notice Deployable participant contract of the Clue Protocol.
 * @dev Aggregates {ClueOrganisation} (organisation records, roles, signers) and
 *      {ClueSentinel} (global registry of independent systems: Validators and
 *      Blockchain Events Managers). Provider Code custody and code status remain in
 *      {ClueCode}, which stores this contract's address.
 *
 *      NOTE: reference implementation, not audited.
 */
contract ClueEntities is ClueOrganisation, ClueSentinel {
    constructor(address admin, uint48 adminDelay)
        ClueOrganisation(admin, adminDelay)
        ClueSentinel(admin)
    {}

    // ERC-165

    function supportsInterface(bytes4 id)
        public
        view
        override(ClueOrganisation, ClueSentinel)
        returns (bool)
    {
        return id == type(IClueSentinel).interfaceId || ClueOrganisation.supportsInterface(id);
    }
}
