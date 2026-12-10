// SPDX-License-Identifier: BSD-3-Clause
pragma solidity ^0.8.24;

import {IERC165} from "@openzeppelin/contracts/utils/introspection/IERC165.sol";
import {Ownable} from "@openzeppelin/contracts/access/Ownable.sol";
import {IClueRegistry} from "./IClueRegistry.sol";
import {IClueTreasury} from "../treasury/IClueTreasury.sol";
import {IClueOrganisation} from "../organisation/IClueOrganisation.sol";
import {IClueSigners} from "../zmodules/signers/IClueSigners.sol";

/**
 * @title ClueRegistry
 * @notice Executor-stored confirmed Provider Code update store.
 * @dev The registry keeps the current confirmed chain record per Provider Code and a
 *      bounded version history. The contract owns the anchoring evidence fields
 *      (`blockNumber`, `timeStamp`); callers only supply the root/version/continuity data.
 *
 *      Writes are temporarily owner-gated while the executor authorisation decision is open;
 *      the write surface below must move to the treasury executor check before deployment.
 *      The first version of a code is 1; every later version is previous + 1, and the
 *      previous root/version must match the stored record.
 *
 *      Confirming a Route also updates the Static codes linked to it.
 *
 *      {ClueTreasury} is the source of truth for a code's provider type and lifecycle
 *      status. `updateStatic` requires a treasury type of `Static`, `updateRoute` requires
 *      `Route`, and only `Stateless` or `Active` codes accept records. A code whose
 *      treasury status is `Archived` is terminal and receives no further records;
 *      archived linked Statics are skipped. Organisation archive status is not consulted
 *      here: the organisation contract gates its own active-only entry points.
 *
 *      NOTE: reference implementation, not audited. The executor write gate and the
 *      upload commitment binding are still open. The first confirmed record activates
 *      the code in {ClueTreasury} (`Stateless -> Active`).
 */
contract ClueRegistry is Ownable, IClueRegistry {
    /// @notice Number of versions retained per Provider Code, including the current one.
    uint32 public constant CHAIN_RECORD_WINDOW = 10;

    /// @dev Provider type: Static.
    uint8 internal constant PROVIDER_TYPE_STATIC = 0;

    /// @dev Provider type: Route.
    uint8 internal constant PROVIDER_TYPE_ROUTE = 1;

    /// @dev The ClueTreasury controlled by this registry.
    IClueTreasury private immutable _treasury;

    /// @dev Provider Code => last confirmed chain record.
    mapping(uint32 code => ChainRegistry) private _chains;

    /// @dev Provider Code => version => confirmed chain record from a past version.
    ///      Holds the history of the last {CHAIN_RECORD_WINDOW} versions including the
    ///      current one in {_chains}.
    mapping(uint32 code => mapping(uint32 version => ChainRecord)) private _pastChains;

    // Errors

    /// @dev The supplied treasury address is the zero address.
    error InvalidTreasury();

    constructor(address initialOwner, IClueTreasury treasury_) Ownable(initialOwner) {
        if (address(treasury_) == address(0)) revert InvalidTreasury();
        _treasury = treasury_;
    }

    // Treasury

    /// @inheritdoc IClueRegistry
    function treasury() external view override returns (address) {
        return address(_treasury);
    }

    // Views: current and archived chains

    /// @inheritdoc IClueRegistry
    function chainOf(uint32 code) external view override returns (ChainRegistry memory) {
        return _chains[code];
    }

    /// @inheritdoc IClueRegistry
    function chainRecord(uint32 code, uint32 version) external view override returns (ChainRecord memory) {
        return _pastChains[code][version];
    }

    // External: confirmations

    /// @inheritdoc IClueRegistry
    function updateStatic(StaticUpdate calldata update) external override onlyOwner {
        _update(_staticToChain(update), IClueTreasury.CodeType.Static);
    }

    /// @inheritdoc IClueRegistry
    function updateRoute(RouteUpdate calldata update) external override onlyOwner {
        ChainRegistry memory route = _routeToChain(update);
        _update(route, IClueTreasury.CodeType.Route);
        _updateLinkedStatics(update.providerCode, route);
    }

    // Internal: helpers

    /// @dev Converts a Static update into the stored chain record shape.
    function _staticToChain(StaticUpdate calldata update)
        private
        pure
        returns (ChainRegistry memory chain)
    {
        chain = ChainRegistry({
            providerCode: update.providerCode,
            providerName: update.providerName,
            providerType: PROVIDER_TYPE_STATIC,
            root: update.root,
            prevRoot: update.prevRoot,
            totalAccountHash: update.totalAccountHash,
            organisationSigner: update.organisationSigner,
            version: update.version,
            prevVersion: update.prevVersion,
            status: CommitStatus.Success,
            commitSequence: update.commitSequence,
            commitSequenceEnd: update.commitSequenceEnd,
            updatedSerialCount: update.updatedSerialCount,
            serialCount: update.serialCount,
            infectedBy: InfectedBy({routeCode: 0, routeVersion: 0}),
            validatorsID: new uint256[](0),
            approvalCount: 0,
            required: 0,
            blockNumber: 0,
            timeStamp: 0
        });
    }

    /// @dev Converts a Route update into the stored chain record shape.
    function _routeToChain(RouteUpdate calldata update)
        private
        pure
        returns (ChainRegistry memory chain)
    {
        chain = ChainRegistry({
            providerCode: update.providerCode,
            providerName: update.providerName,
            providerType: PROVIDER_TYPE_ROUTE,
            root: update.root,
            prevRoot: update.prevRoot,
            totalAccountHash: update.totalAccountHash,
            organisationSigner: update.organisationSigner,
            version: update.version,
            prevVersion: update.prevVersion,
            status: CommitStatus.Success,
            commitSequence: update.commitSequence,
            commitSequenceEnd: update.commitSequenceEnd,
            updatedSerialCount: update.updatedSerialCount,
            serialCount: update.serialCount,
            infectedBy: InfectedBy({routeCode: 0, routeVersion: 0}),
            validatorsID: new uint256[](0),
            approvalCount: 0,
            required: 0,
            blockNumber: 0,
            timeStamp: 0
        });
    }

    // Internal: linked statics

    /// @dev Updates the Static codes linked to a confirmed Route. Each linked static
    ///      continues its own version chain from the confirmed Route root. Links are
    ///      read from the treasury, which records them at Route registration.
    function _updateLinkedStatics(uint32 routeCode, ChainRegistry memory route) private {
        uint32[] memory statics = _treasury.routeStaticCodes(routeCode);
        for (uint256 i; i < statics.length; ++i) {
            uint32 staticCode = statics[i];
            ChainRegistry memory linked = _chains[staticCode];
            if (linked.providerCode == 0) continue;
            if (_treasury.codeStatus(staticCode) == IClueTreasury.CodeStatus.Archived) continue;

            ChainRegistry memory next = ChainRegistry({
                providerCode: staticCode,
                providerName: linked.providerName,
                providerType: PROVIDER_TYPE_STATIC,
                root: route.root,
                prevRoot: linked.root,
                totalAccountHash: route.totalAccountHash,
                organisationSigner: route.organisationSigner,
                version: linked.version + 1,
                prevVersion: linked.version,
                status: CommitStatus.Success,
                commitSequence: route.commitSequence,
                commitSequenceEnd: route.commitSequenceEnd,
                updatedSerialCount: route.updatedSerialCount,
                serialCount: route.serialCount,
                infectedBy: InfectedBy({routeCode: 0, routeVersion: 0}),
                validatorsID: new uint256[](0),
                approvalCount: 0,
                required: 0,
                blockNumber: 0,
                timeStamp: 0
            });
            _update(next, IClueTreasury.CodeType.Static);
        }
    }

    // Internal: confirmation

    /// @dev Stores the confirmed record for `code` and emits {ChainUpdated}. The treasury
    ///      is the source of truth for the code's type and status: `expectedType` must
    ///      match `treasury.codeType(code)`, and only `Stateless` or `Active` codes accept
    ///      records. The version must continue from the stored one; the oldest record is
    ///      pruned once the new version leaves the retention window.
    function _update(ChainRegistry memory chain, IClueTreasury.CodeType expectedType) private {
        uint32 code = chain.providerCode;
        if (code == 0) revert UnknownProviderCode(code);
        if (chain.status != CommitStatus.Success) revert RegistryInvalidChainRecord(code);
        if (chain.root == bytes32(0)) revert RegistryInvalidChainRecord(code);

        uint64 orgId = _treasury.codeOrg(code);
        if (orgId == 0) revert RegistryCodeNotVaulted(code);

        IClueTreasury.CodeStatus status = _treasury.codeStatus(code);
        if (status == IClueTreasury.CodeStatus.Archived) revert RegistryCodeArchived(code);
        if (
            status != IClueTreasury.CodeStatus.Stateless
                && status != IClueTreasury.CodeStatus.Active
        ) {
            revert RegistryCodeNotRegistered(code);
        }

        IClueTreasury.CodeType actualType = _treasury.codeType(code);
        if (actualType != expectedType) {
            revert RegistryCodeTypeMismatch(code, expectedType, actualType);
        }

        address orgAddress = _treasury.organisationAddress(orgId);
        if (
            IClueOrganisation(orgAddress).signerExists(chain.organisationSigner)
                != IClueSigners.SignerStatus.Active
        ) {
            revert RegistryInvalidOrganisationSigner(orgId, chain.organisationSigner);
        }

        ChainRegistry storage current = _chains[code];
        bool firstRecord = current.providerCode == 0;
        if (firstRecord) {
            if (chain.version != 1) revert InvalidChainVersion(code, 1, chain.version);
        } else {
            uint32 expected = current.version + 1;
            if (chain.version != expected) {
                revert InvalidChainVersion(code, expected, chain.version);
            }
            if (chain.prevVersion != current.version || chain.prevRoot != current.root) {
                revert RegistryInvalidChainRecord(code);
            }

            _pastChains[code][current.version] = ChainRecord({
                root: current.root,
                version: current.version,
                providerCode: current.providerCode,
                commitSequence: current.commitSequence,
                serialCount: current.serialCount,
                organisationSigner: current.organisationSigner
            });
            emit ChainRecordArchived(code, current.version, current.root);

            if (chain.version > CHAIN_RECORD_WINDOW) {
                uint32 expired = chain.version - CHAIN_RECORD_WINDOW;
                delete _pastChains[code][expired];
                emit ChainRecordPruned(code, expired);
            }
        }

        ChainRegistry memory stored = chain;
        stored.blockNumber = uint64(block.number);
        stored.timeStamp = uint64(block.timestamp);
        _chains[code] = stored;

        if (firstRecord) _treasury.activateCode(code);

        emit ChainUpdated(code, chain.version, chain.root);
    }

    // ERC-165

    /// @inheritdoc IERC165
    function supportsInterface(bytes4 id) public pure override returns (bool) {
        return id == type(IClueRegistry).interfaceId || id == type(IERC165).interfaceId;
    }
}
