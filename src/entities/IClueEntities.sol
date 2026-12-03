// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import {IClueOrganisation} from "./IClueOrganisation.sol";
import {IClueSentinel} from "./IClueSentinel.sol";

/**
 * @title IClueEntities
 * @notice Combined interface of the deployable {ClueEntities} contract.
 * @dev ClueCode and the registry modules depend on this surface only. The
 *      interface declares no functions of its own; use the parent interface ids
 *      for ERC-165 checks.
 *
 *      NOTE: reference implementation, not audited.
 */
interface IClueEntities is IClueOrganisation, IClueSentinel {}
