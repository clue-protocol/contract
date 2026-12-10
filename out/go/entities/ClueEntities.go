// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package entities

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// IClueOrganisationOrganisation is an auto generated low-level Go binding around an user-defined struct.
type IClueOrganisationOrganisation struct {
	Id               uint64
	Name             string
	Status           uint8
	Website          string
	EmailHash        [32]byte
	VerificationFlag uint32
}

// IClueSentinelSentinel is an auto generated low-level Go binding around an user-defined struct.
type IClueSentinelSentinel struct {
	Id          *big.Int
	Name        string
	Description string
	Account     common.Address
	Signer      [32]byte
	EmailHash   [32]byte
	Kind        uint8
}

// IClueSentinelSentinelLinkRequest is an auto generated low-level Go binding around an user-defined struct.
type IClueSentinelSentinelLinkRequest struct {
	Code       uint32
	OrgId      *big.Int
	SentinelId *big.Int
	Kind       uint8
	Requester  common.Address
	Message    string
}

// ClueEntitiesMetaData contains all meta data concerning the ClueEntities contract.
var ClueEntitiesMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"adminDelay\",\"type\":\"uint48\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"name\":\"AccessControlEnforcedDefaultAdminDelay\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AccessControlEnforcedDefaultAdminRules\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"defaultAdmin\",\"type\":\"address\"}],\"name\":\"AccessControlInvalidDefaultAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"CallerNotSentinel\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CannotRemoveLastOrgAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"CodeSentinelAlreadyAdded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"CodeSentinelNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidLinkMessage\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"InvalidOrganisation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"InvalidOrganisationStatus\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelAuthorizer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelDescription\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"}],\"name\":\"InvalidSentinelKind\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelName\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelSigner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSigner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"InvalidSignerKey\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"adminRole\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"MissingOrgRole\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOrgAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotSentinelAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotSentinelAuthorizer\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"OrganisationNotActive\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"OrganisationNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"RoleAlreadyLocked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"RoleLocked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"RoleNotLocked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SentinelAccountMustBeCaller\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"SentinelAccountNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"SentinelAccountTaken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"requestedKind\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"sentinelKind\",\"type\":\"uint8\"}],\"name\":\"SentinelKindMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelLinkAlreadyRequested\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelLinkRequestNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"SentinelNameTaken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelNotActive\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"SentinelSignerTaken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"name\":\"SentinelStillLinked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"name\":\"SentinelStillRequested\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"SignerAlreadyAdded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"SignerNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"UnauthorizedOrgRole\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CodeSentinelLinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CodeSentinelUnlinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"DefaultAdminDelayChangeCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"effectSchedule\",\"type\":\"uint48\"}],\"name\":\"DefaultAdminDelayChangeScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"DefaultAdminTransferCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"acceptSchedule\",\"type\":\"uint48\"}],\"name\":\"DefaultAdminTransferScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"adminRole\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleAdminSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleLocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleUnlocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"OrganisationCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationStatusSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"flag\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationVerificationFlagSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousAccount\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAccount\",\"type\":\"address\"}],\"name\":\"SentinelAccountTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"SentinelActiveSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousAuthorizer\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAuthorizer\",\"type\":\"address\"}],\"name\":\"SentinelAuthorizerSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"SentinelLinkRequestAccepted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelLinkRequestDeleted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"requester\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"name\":\"SentinelLinkRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"SentinelRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelResolved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"previousSigner\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"newSigner\",\"type\":\"bytes32\"}],\"name\":\"SentinelSignerSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"SentinelUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"SignerAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"SignerBreached\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"acceptSentinelLink\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint8\",\"name\":\"kindMask\",\"type\":\"uint8\"}],\"name\":\"activeLinkedSentinelsOf\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"result\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"addSigner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"archiveOrganisation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"authorizer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"beginDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cancelDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"}],\"name\":\"changeDefaultAdminDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"clearCodeSentinelLinks\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"createOrganisation\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdminDelay\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdminDelayIncreaseWait\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"deleteSentinelLinkRequest\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasOrgRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"isCodeSentinel\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"isSentinelActive\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"isSentinelLinked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"linkedCodesOf\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"linkedSentinelsOf\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"listSentinels\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"lockOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"markSignerBreached\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"myLinkedCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"mySentinelLinkRequests\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"requester\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"internalType\":\"structIClueSentinel.SentinelLinkRequest[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"offset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"mySentinelLinkRequests\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"requester\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"internalType\":\"structIClueSentinel.SentinelLinkRequest[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"organisationOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"id\",\"type\":\"uint64\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"verificationFlag\",\"type\":\"uint32\"}],\"internalType\":\"structIClueOrganisation.Organisation\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingDefaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingDefaultAdminDelay\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"},{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"registerSentinel\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"sentinel\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"name\":\"requestSentinelLink\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"resolveSentinel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollbackDefaultAdminDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"sentinelIdByAccount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"sentinelIdByName\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"sentinelIdBySigner\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"sentinelKindOnCode\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"sentinelLinkCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sentinel\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"offset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"sentinelLinkRequestsOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"requester\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"internalType\":\"structIClueSentinel.SentinelLinkRequest[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sentinel\",\"type\":\"address\"}],\"name\":\"sentinelLinkRequestsOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"requester\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"internalType\":\"structIClueSentinel.SentinelLinkRequest[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"sentinelOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"}],\"internalType\":\"structIClueSentinel.Sentinel\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"adminRole\",\"type\":\"bytes32\"}],\"name\":\"setOrgRoleAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"setOrganisationStatus\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"flag\",\"type\":\"uint32\"}],\"name\":\"setOrganisationVerificationFlag\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"setSentinelActive\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"setSentinelSigner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"signerExists\",\"outputs\":[{\"internalType\":\"enumIClueSigners.SignerStatus\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"signersOf\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"id\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalOrganisation\",\"outputs\":[{\"internalType\":\"uint248\",\"name\":\"\",\"type\":\"uint248\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSentinel\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newAuthorizer\",\"type\":\"address\"}],\"name\":\"transferAuthorizer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"newAccount\",\"type\":\"address\"}],\"name\":\"transferSentinelAccount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"unlinkSentinel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"unlockOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"}],\"name\":\"updateOrganisation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"}],\"name\":\"updateSentinel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x6080346200010357601f6200571c38819003918201601f19168301916001600160401b0383118484101762000108578084926040948552833981010312620001035780516001600160a01b038082169290919083820362000103576020015165ffffffffffff8116810362000103578315620000ea57600180546001600160d01b031660d09290921b6001600160d01b031916919091179055600254918216620000d8576001600160a01b03199182168317600255620000bf906200011e565b50600a541617600a5560405161556c9081620001b08239f35b604051631fe1e13d60e11b8152600490fd5b604051636116401160e11b815260006004820152602490fd5b600080fd5b634e487b7160e01b600052604160045260246000fd5b6001600160a01b031660008181527fad3228b676f7d3cd4284a5443f17f1962b36e491b30a40b2405849e597ba5fb5602052604081205490919060ff16620001ab57818052816020526040822081835260205260408220600160ff1982541617905533917f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d8180a4600190565b509056fe608080604052600436101561001357600080fd5b60003560e01c90816301ffc9a714613b1a57508063022d63fb14613afc57806305c4a7cd14613ad057806305cb548814613aa357806307a476f41461359b5780630aa6220b146135075780630ef21589146134db5780630fae75481461345a57806311d66e53146131e05780631266fbae146131a657806317d9f9da14612f1757806319eb78c214612ddc578063248a9ca314612dad57806328c291ad146127bc5780632f2ff15d1461277757806332e7ecde1461263d57806336568abe14612551578063385f8581146123fb5780633b026931146123dc5780634212ed5514612318578063484759281461229557806352cd1846146121bf5780635a70b23e146120175780635b37f2e714611fed57806361a0511414611fb357806361ae4aac14611e7b578063634e93da14611da2578063649a5ec714611c255780636665622014611b695780636d6646f014611b10578063737315b414611aae57806376738910146115bc57806378c7c8b41461148d5780637ad4de25146113f05780637cc60f06146113d45780638406e8d21461133657806384ef8ffc146112c1578063852e86ab146112ea5780638da5cb5b146112c15780638f2863e61461124957806391d14854146111fc57806391d2232c14611047578063a134af6d14610f25578063a1eda53c14610ec2578063a217fddf14610ea6578063a4dec55c14610e21578063aedeb0a314610dfd578063ba39702814610dba578063be7f364414610d88578063c36eac1814610d3a578063c447085714610cfc578063c73c971b146108da578063cb64a0a914610805578063cc300af5146107d9578063cc8463c8146107ae578063cefc1429146106db578063cf6eefb7146106a0578063d09edf3114610677578063d547741f1461061e578063d602b9fd146105bb578063d94249e8146104ff578063d946aeaa146104d1578063e0b79e09146103a9578063e70b901014610378578063ead8e8511461035a578063f05bf3911461032e5763f72951691461030057600080fd5b34610329576000366003190112610329576006546040516001600160f81b039091168152602090f35b600080fd5b346103295760003660031901126103295761035661034a6144d0565b60405191829182613db5565b0390f35b34610329576000366003190112610329576020601154604051908152f35b3461032957602036600319011261032957600435600052600d602052602060ff604060002054166040519015158152f35b34610329576040366003190112610329576004356103c5613c01565b33600052600f60205281604060002054036104b15781600052600c602052604060002091825415610499576001600160a01b039182169283156104875783600052600f60205260406000205461046e57600301918254169182600052600f6020526000604081205583600052816040600020558360018060a01b03198254161790557fb7d944f9db3b6dcfc6376671bc08a595fe11e3b0878030a000be08df103a280f600080a4005b60405163df1a0ee960e01b815260048101859052602490fd5b6040516329b3e46760e21b8152600490fd5b60249060405190631df1207360e31b82526004820152fd5b60405163ba2635f960e01b8152806104cd3385600484016140f0565b0390fd5b34610329576040366003190112610329576103566104f36024356004356144a3565b60405191829182613c5f565b346103295761050d36613df7565b6105168261461d565b61052033836148f4565b61052982614952565b801561059c576105398183614f23565b61057d57816000526003602052610554816040600020614f8d565b33917f770f4046d493d83145f902e1d3a3b07839b9d102b0f63a294f3c264be338002f600080a4005b604051634b45c3ad60e01b815260048101929092526024820152604490fd5b604051633d478f0f60e01b815260048101929092526024820152604490fd5b34610329576000366003190112610329576105d4614650565b65ffffffffffff6105e3614484565b90508160d01b60015416600155166105f757005b7f8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109600080a1005b346103295760403660031901126103295760043561063a613c01565b8115610665578161066392600052600060205261065e600160406000200154614696565b6150fb565b005b604051631fe1e13d60e11b8152600490fd5b3461032957600036600319011261032957600a546040516001600160a01b039091168152602090f35b3461032957600036600319011261032957604065ffffffffffff6106c2614484565b83516001600160a01b0390921682529091166020820152f35b34610329576000366003190112610329576106f4614484565b506001600160a01b0390811633036107965765ffffffffffff610715614484565b9091168015801561078c575b6107745750600280546001600160a01b0319808216909255610744908416615429565b506002549083821661066557610761938316911617600255615332565b50600180546001600160d01b0319169055005b602490604051906319ca5ebb60e01b82526004820152fd5b5042811015610721565b604051636116401160e11b8152336004820152602490fd5b346103295760003660031901126103295760206107c961444b565b65ffffffffffff60405191168152f35b346103295760203660031901126103295760043560005260166020526020604060002054604051908152f35b346103295760403660031901126103295761081e613d3c565b60243563ffffffff82166000526017602052604060002081600052602052604060002054811515806108c3575b81151591826108af575b501590816108a6575b5080610891575b6108725761066391614cf7565b60405163ba2635f960e01b81529081906104cd903390600484016140f0565b50600a546001600160a01b0316331415610865565b9050158361085e565b6108bc9192503390614fc6565b9084610855565b5033600052600f602052816040600020541461084b565b346103295760a0366003190112610329576024356001600160401b0381116103295761090a903690600401613d0f565b6044356001600160401b03811161032957610929903690600401613d0f565b9033600052600f60205260043560406000205403610cde57600435600052600c602052604060002091825415610cc55760643515610cb3576101008111610ca15761097484866147fa565b61097f368587613f20565b6020815191012080600052600e6020526040600020548015159081610c94575b50610c715760643560005260106020526040600020548015159081610c64575b50610c4a576109d060018501614109565b60208151910120600052600e6020526000604081205560005260043560406000205560048301546000526010602052600060408120556064356000526004356040600020556001600160401b038411610bbc57610a3d84610a346001860154613f87565b60018601613fd8565b600084601f8111600114610bdd5780610a5e92600091610bd2575b5061401f565b60018401555b60028301916001600160401b038211610bbc57610a8b82610a858554613f87565b85613fd8565b600090601f8311600114610b2e57827fbc162e15874d4df940fabd50543239a1cc64b8de273ad729ed48965ff0365fba9593610b1e9593610ad593600092610b23575b505061401f565b90555b60643560048201556084356005820155600360018060a01b0391015416936040519182916064358352608435602084015260606040840152600435956060840191613f57565b0390a3005b013590508980610ace565b601f198316918460005260206000209260005b818110610ba457509260019285927fbc162e15874d4df940fabd50543239a1cc64b8de273ad729ed48965ff0365fba9896610b1e989610610b8a575b505050811b019055610ad8565b0135600019600384901b60f8161c19169055888080610b7d565b91936020600181928787013581550195019201610b41565b634e487b7160e01b600052604160045260246000fd5b905087013588610a58565b506001840160005260206000209060005b601f1987168110610c32575085601f19811610610c18575b5050600184811b016001840155610a64565b860135600019600387901b60f8161c191690558580610c06565b9091602060018192858b013581550193019101610bee565b604051637469d4d360e01b81526064356004820152602490fd5b90506004351415876109bf565b60405163670492cb60e01b815260206004820152806104cd60248201888a613f57565b905060043514158761099f565b60405163b3556f7760e01b8152600490fd5b604051634b9fc77760e11b8152600490fd5b6024604051631df1207360e31b81526004356004820152fd5b60405163ba2635f960e01b8152806104cd33600480359084016140f0565b346103295760403660031901126103295760043560243580151581036103295733600052600f60205281604060002054036104b157610663916143bd565b3461032957602036600319011261032957610d53613d3c565b33600052600f6020526040600020548015610d715761066391614a95565b604051621a36dd60e91b8152336004820152602490fd5b34610329576040366003190112610329576020610daf610da6613d3c565b60243590614df0565b60ff60405191168152f35b346103295760403660031901126103295763ffffffff610dd8613d3c565b1660005260136020526020610df3602435604060002061531d565b6040519015158152f35b34610329576020366003190112610329576103566104f3610e1c613beb565b61433d565b3461032957600036600319011261032957604051601180548083526000918252602080840193927f31ecc21a745e3968a04e9570e4425bc18fa8019c68028196b546d1669c200c6892915b828210610e8f5761035685610e8381890382613e7e565b60405191829182613d79565b835486529485019460019384019390910190610e6c565b3461032957600036600319011261032957602060405160008152f35b34610329576000366003190112610329576002548060d01c9081151580610f1b575b15610f115760a01c65ffffffffffff165b6040805165ffffffffffff928316815292909116602083015290f35b5050600080610ef5565b5042821015610ee4565b346103295760208060031936011261032957600435610f438161461d565b806000526007825260406000207f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc90816000528352604060002033600052835260ff6040600020541615611023575060005260038152604060002060405190818382549182815201908192600052846000209060005b8682821061100f578686610fcf82880383613e7e565b604051928392818401908285525180915260408401929160005b828110610ff857505050500390f35b835185528695509381019392810192600101610fe9565b835485529093019260019283019201610fb9565b6064925060405191636a2ec10960e01b835260048301526024820152336044820152fd5b346103295761105536613d4f565b9161105f8161461d565b806000526020600781526040600020836000528152604060002090600182015491600019928381146111de57806111d9575060005b84600052600783526040600020816000528352604060002033600052835260ff60406000205416156111b957506001600160a01b0386166000818152828452604090205490969060ff166110e457005b851561112b575b507f5ec7f1c04aca4288b6c9dc916fa87ed1f6a2ac2e31bcdd0ba0eca7486abda4349250856000528152604060002060ff198154169055604051338152a4005b84600052600983526001604060002054111561119b575083600052600982526040600020928354908101908111611185577f5ec7f1c04aca4288b6c9dc916fa87ed1f6a2ac2e31bcdd0ba0eca7486abda4349355866110eb565b634e487b7160e01b600052601160045260246000fd5b604051635c8bb54760e11b81529081906104cd9087600484016140f0565b60405163387751e760e11b81529081906104cd9033908860048501614089565b611094565b6044858760405191630b251bfb60e01b835260048301526024820152fd5b3461032957604036600319011261032957611215613c01565b600435600052600060205260406000209060018060a01b0316600052602052602060ff604060002054166040519015158152f35b34610329576020806003193601126103295763ffffffff611268613d3c565b1660005260136020526040600020906040519081602084549182815201936000526020600020916000905b8282106112aa5761035685610e8381890382613e7e565b835486529485019460019384019390910190611293565b34610329576000366003190112610329576002546040516001600160a01b039091168152602090f35b34610329576112f836613d4f565b91600052600760205260406000209060005260205260406000209060018060a01b0316600052602052602060ff604060002054166040519015158152f35b346103295761134436613df7565b61134d8261461d565b61135733836148f4565b816000526007602052604060002081600052602052604060002060018101906000198254036113b6579060026000920190815490555533917fdb34eae716ee0fb72cbe7812fd3cf5f76fa03cd998d58ac3237c1e483171ae5b600080a4005b604484846040519163b0fadbf560e01b835260048301526024820152fd5b34610329576000366003190112610329576103566104f36142b2565b34610329576113fe36613df7565b6114078261461d565b61141133836148f4565b61141b8183614f23565b1561146e578160005260046020526040600020816000526020526040600020600160ff1982541617905533917f4e8cd433497908dcc5739a29549740ad020f448f4eed1f2fe0c283af8b8f1a78600080a4005b6040516350485dcb60e11b815260048101929092526024820152604490fd5b346103295760208060031936011261032957600435600060a06040516114b281613e48565b82815260608582015282604082015260608082015282608082015201526114d88161461d565b600052600881526040600020604051906114f182613e48565b60056001600160401b03938483541684526115aa61151160018501614109565b82860190815260ff60028601541690604087019161152e81613e0d565b825261158861153f60038801614109565b916060890192835260048801549760808a0198895263ffffffff9788910154169560a08a019687526040519a8b9a828c525116908a01525160c060408a015260e0890190613c3a565b915161159381613e0d565b606088015251868203601f19016080880152613c3a565b925160a0850152511660c08301520390f35b34610329576080366003190112610329576004356001600160401b038111610329576115ec903690600401613d0f565b6024356001600160401b0381116103295761160b903690600401613d0f565b60649291923515611a9c576005546001600160401b03811015611a845761163190613f78565b928360055560065460018060f81b03600181831601169060ff60f81b16176006556040519161165f83613e48565b6001600160401b0385168352611676368588613f20565b956020840196875260016040850152611690368385613f20565b60608501526044356080850152600060a08501528560005260086020526040600020966001600160401b038551166001600160401b0319895416178855518051906001600160401b038211610bbc576116f9826116f060018c0154613f87565b60018c01613fd8565b602090601f8311600114611a125761171b929160009183611a0757505061401f565b60018801555b61173b604085015161173281613e0d565b60028901614239565b6060840151938451976001600160401b038911610bbc5788889661177160209b6117686003860154613f87565b60038601613fd8565b8a90601f83116001146119615760a0600561192a956117c8867fcf73e74b7288bab90267665c283b18d770839e36e9fabd825520c31b86bf16cc9c9a976119379c9a9763ffffffff9760009261195657505061401f565b60038201555b60808501516004820155019201511663ffffffff198254161790558660005260038a526118016064356040600020614f8d565b8660005260078a526040600020600080528a526040600020336000528a52604060002060ff19906001828254161790558760005260078b5260406000207f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc90816000528c526040600020336000528c5260406000206001838254161790558860005260078c526040600020917fe96936c5a4ccb559e93af90724d9deaac580b12f4b2c2a3e3f7e64e7abf7393092836000528d526040600020336000528d5260016040600020918254161790558860005260078c526040600020906000528b52600060016040822001558760005260078b526040600020906000528a52600060016040822001558660005260098a52600160406000205560405197608089526080890191613f57565b9186830389880152613f57565b92604435604082015260643560608201528033940390a3604051908152f35b015190503880610ace565b90600384016000528b6000209160005b601f19851681106119ed5750600561192a956001866119379b999663ffffffff9660a0967fcf73e74b7288bab90267665c283b18d770839e36e9fabd825520c31b86bf16cc9f9d9a601f198116106119d4575b505050811b0160038201556117ce565b015160001960f88460031b161c191690553880806119c4565b8183015184558c9a50600190930192918d01918d01611971565b015190508a80610ace565b919060018a016000526020600020906000935b601f1984168510611a69576001945083601f19811610611a50575b505050811b016001880155611721565b015160001960f88460031b161c19169055898080611a40565b81810151835560209485019460019093019290910190611a25565b602490604051906310c96e2960e01b82526004820152fd5b604051632057875960e21b8152600490fd5b34610329576020366003190112610329576020611ac9613d3c565b33600052600f82526040600020548015159182611aed575b50506040519015158152f35b611b09925063ffffffff1660005260138352604060002061531d565b8280611ae1565b34610329576020366003190112610329576004356001600160401b03811161032957611b43611b4a913690600401613d0f565b3691613f20565b60208151910120600052600e6020526020604060002054604051908152f35b3461032957611b7736613df7565b611b808261461d565b611b8a33836148f4565b8015611c0657816000526007602052604060002081600052602052604060002060018101805460001992838214611be957600201555533917f32022fa3904ee6d4641532bbf3e041ffe32346f5c071417eaf04ae2c18bcfe24600080a4005b604486866040519162f0830560e31b835260048301526024820152fd5b604051630b251bfb60e01b815260048101929092526024820152604490fd5b346103295760203660031901126103295765ffffffffffff6004358181169182820361032957611c53614650565b611c5c426152eb565b9281611c6661444b565b1680821115611d6e575092611cae917ff1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b9462069780808210600014611d6757505b1690614f73565b906002548060d01c80611d0a575b5050600280546001600160a01b031660a083901b65ffffffffffff60a01b161760d084901b6001600160d01b0319161790556040805165ffffffffffff9283168152919092166020820152a1005b421115611d3c57600180546001600160d01b031660309290921b6001600160d01b0319169190911790555b8380611cbc565b507f2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5600080a1611d35565b9050611ca7565b03908111611185577ff1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b92611cae9190614f73565b3461032957602036600319011261032957611dbb613beb565b611dc3614650565b7f3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed66020611e00611df2426152eb565b611dfa61444b565b90614f73565b611e08614484565b600180546001600160d01b0319166001600160a01b0390971696871760a085901b65ffffffffffff60a01b1617905565ffffffffffff91508116611e51575b60405191168152a2005b7f8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109600080a1611e47565b34610329576020806003193601126103295760043590600060c0604051611ea181613e2d565b828152606084820152606060408201528260608201528260808201528260a0820152015281600052600c815260406000209160405190611ee082613e2d565b83548252611ef060018501614109565b90838301918252611f0360028601614109565b946040840195865260018060a01b03928360038301541693606086019485526004830154916080870192835260ff600660058601549560a08a019687520154169460c08801958652875115610499575060ff95969798611f81611f94926040519b8c9b818d5251908c01525160e060408c01526101008b0190613c3a565b9051898203601f190160608b0152613c3a565b95511660808701525160a08601525160c0850152511660e08301520390f35b34610329576020366003190112610329576001600160a01b03611fd4613beb565b16600052600f6020526020604060002054604051908152f35b3461032957602061200661200036613df7565b906141f5565b6040519061201381613e0d565b8152f35b346103295760208060031936011261032957600a546001600160a01b039160043591831633036121a75781600052600c815260406000209283541561218e5782600052601682526040600020548061217057508260005260198252604060002054806121525750836004916120916001600c969701614109565b848151910120600052600e845260006040812055600382015416600052600f835260006040812055015460005260108152600060408120556120d283615139565b5082600052600d8152604060002060ff198154169055601681526000604081205552600060066040822082815561210b600182016141ac565b612117600282016141ac565b82600382015582600482015582600582015501557f61a21a69c9662202eb61fc9bba382c5e1b729708db5a92283f16849327c8d6f2600080a2005b8360449160405191630362c08760e01b835260048301526024820152fd5b836044916040519163142bd12360e31b835260048301526024820152fd5b604051631df1207360e31b815260048101849052602490fd5b604051635b1d948360e11b8152336004820152602490fd5b34610329576121cd36613df7565b33600052600f60205281604060002054036104b15781600052600c602052604060002080541561218e578115610cb35781600052601060205260406000205483811515918261228a575b5050612271577f4ce80eaa3f4ae232897ebe24a75796bd31816faf211b88f290ee37f3233d981d916004604092019080825492836000526010602052600085812055816000528685600020555582519182526020820152a2005b604051637469d4d360e01b815260048101839052602490fd5b141590508385612217565b34610329576040366003190112610329576004356024359063ffffffff8216809203610329576122c48161461d565b6122cc614650565b80600052600860205260056040600020018263ffffffff198254161790556040519182527ff01c788a310d04c6e2454cc1004082cda75fe6fb8cecf3fbc35a9a5d6714d0ca60203393a3005b346103295760603660031901126103295760443560243560043561233b8161461d565b61234533826148f4565b81156123bf5780600052600760205260406000208260005260205260016040600020016000198154146123a1578390557f43742a101bac9bccb292ef33a868fd0e7744471bd7bc8a5729c40ebfd66810ff6020604051338152a4005b5060449160405191630b251bfb60e01b835260048301526024820152fd5b60449160405191630b251bfb60e01b835260048301526024820152fd5b346103295760203660031901126103295761035661034a600435614e59565b3461032957604036600319011261032957612414613d3c565b60243560ff9160ff82168083036103295761242e836147df565b15612539575063ffffffff8116600052602092601360205260406000209360405180958691602082549182815201916000526020600020936000905b82821061251f5750505061248092500385613e7e565b61248a84516140be565b9060009060005b86518110156124dc57806124a7600192896140aa565b5183886124b4838a614df0565b16166124c2575b5001612491565b6124d56124ce86613f78565b95876140aa565b52886124bb565b50506124e7816140be565b9160005b82811061250057604051806103568682613d79565b8061250d600192846140aa565b5161251882876140aa565b52016124eb565b855484526001958601958a9550938101939091019061246a565b6024906040519063f3cdd0c360e01b82526004820152fd5b346103295760403660031901126103295760043561256d613c01565b811580612626575b6125a5575b336001600160a01b0382160361259357610663916150fb565b60405163334bd91960e11b8152600490fd5b6125ad614484565b906001600160a01b031615801590612616575b8015612604575b6125e357506001805465ffffffffffff60a01b1916905561257a565b6040516319ca5ebb60e01b815265ffffffffffff9091166004820152602490fd5b504265ffffffffffff821610156125c7565b5065ffffffffffff8116156125c0565b506002546001600160a01b03828116911614612575565b346103295760208060031936011261032957612657613d3c565b600a549091906001600160a01b031633036121a75763ffffffff8216908160005260138152604060002090604051808383829554938481520190600052836000209260005b85828210612761575050506126b392500383613e7e565b60005b82518110156126dc57806126d66126cf600193866140aa565b5187614cf7565b016126b6565b848285600052601581526040600020906040518092839183825491828152019160005283600020936000905b8282106127475750505061271e92500382613e7e565b60005b8151811015610663578061274161273a600193856140aa565b5185614a95565b01612721565b855484526001958601958795509381019390910190612708565b855484526001958601958895509301920161269c565b3461032957604036600319011261032957600435612793613c01565b811561066557816106639260005260006020526127b7600160406000200154614696565b6153b0565b346103295760a0366003190112610329576127d5613d3c565b6044356001600160a01b038116908190036103295760ff6064351660643503610329576084356001600160401b03811161032957612817903690600401613d0f565b9061282433602435614fc6565b15612d8f57604051631e31f22d60e21b81526024356004820152600081602481305afa8015612d8357600090612ca3575b60409150016001815161286781613e0d565b61287081613e0d565b03612c70575063ffffffff841615612c5e5761288d6064356147df565b15612c41576101008211612c2f5782156104875782600052600f602052604060002054928315612c17575082600052600d60205260ff6040600020541615612bfe5782600052600c60205260066040600020015460ff6064351660ff82606435161603612bd7575063ffffffff8416600052601360205261291283604060002061531d565b612bbb5782600052601a602052604060002063ffffffff8516600052602052604060002054612b9f57826000526019602052604060002060405161295581613e48565b63ffffffff861681526020810190602435825260408101908682526060810160ff6064351681526080820133815261298e368989613f20565b9360a084019485528654600160401b811015610bbc578060016129b49201895588614057565b969096612b895763ffffffff612a0095511663ffffffff1988541617875551600187015551600286015560ff6003860192511660ff1983541617825560018060a01b03905116906149a5565b518051906001600160401b038211610bbc57612a2c82612a236004860154613f87565b60048601613fd8565b602090601f8311600114612af257612a7883612ae296947fd76d71581efeddc77a1fccf7bcbcfaf9b6f8df4cda98bb916a6c67fed40af764989694600494600092612ae757505061401f565b9101555b5485600052601a602052604060002063ffffffff88166000526020526040600020556015602052612ab18560406000206150cb565b5060405191829160ff6064351683523360208401526060604084015263ffffffff6024359816956060840191613f57565b0390a4005b015190508c80610ace565b906004840160005260206000209160005b601f1985168110612b715750837fd76d71581efeddc77a1fccf7bcbcfaf9b6f8df4cda98bb916a6c67fed40af764979593600493600193612ae29997601f19811610612b58575b505050811b01910155612a7c565b015160001960f88460031b161c191690558b8080612b4a565b91926020600181928685015181550194019201612b03565b634e487b7160e01b600052600060045260246000fd5b604051632e2a94f360e21b8152806104cd858760048401614032565b604051630ed3358760e11b8152806104cd858760048401614032565b604051633194a35d60e21b815260ff60643581166004830152919091166024820152604490fd5b604051631a85295d60e21b815260048101849052602490fd5b6024906040519063fac650c760e01b82526004820152fd5b6040516323fec20760e21b8152600490fd5b60405163f3cdd0c360e01b815260643560ff166004820152602490fd5b6040516379390be560e01b8152600490fd5b60449051612c7d81613e0d565b604051630cb72fc560e01b8152602435600482015290612c9c81613e0d565b6024820152fd5b503d806000833e612cb48183613e7e565b810190602081830312610329578051906001600160401b03821161032957019060c0828203126103295760405191612ceb83613e48565b80516001600160401b038116810361032957835260208101516001600160401b0381116103295782612d1e918301614cb5565b60208401526040810151600381101561032957604084015260608101516001600160401b0381116103295760a092612d57918301614cb5565b60608401526080810151608084015201519063ffffffff821682036103295760409160a0820152612855565b6040513d6000823e3d90fd5b60405163a0d4b64f60e01b8152806104cd33602435600484016140f0565b346103295760203660031901126103295760043560005260006020526020600160406000200154604051908152f35b3461032957612dea36613d4f565b91612df481614952565b80600052602060078152604060002083600052815260406000209360018501546000198114612ef95780612ef4575060005b83600052600783526040600020816000528352604060002033600052835260ff6040600020541615612ed457506001600160a01b031660008181529482526040909420805460ff811615612e7657005b60ff191660011790558215612eb1575b7f85380349b6a7787969a141ed1c18a0e7ab27da2a0ba531f10c41f02b8823ab0990604051338152a4005b816000526009815260406000209081546001810180911161118557909155612e86565b60405163387751e760e11b81529081906104cd9033908760048501614089565b612e26565b6044848660405191630b251bfb60e01b835260048301526024820152fd5b346103295760208060031936011261032957612f31613d3c565b33600052600f8252604060002054908115610d715781600052600d835260ff604060002054161561318d5781600052601a835260406000209063ffffffff8116918260005284526040600020548015613171578360005260198552604060002090600019810190811161118557612fa791614057565b5093600360018601549501549160ff83169285600052600c83528360ff600660406000200154809316160361314c5750612fe18582614a95565b84600052600c82526040600020908154156131335785600052600d835260ff604060002054161561311a5784600052601383526130228660406000206150cb565b156130fb575083600052601782526040600020856000528252856040600020558360005260188252604060002085600052825260406000208360ff1982541617905560168252604060002080549060018201809211611185578794879487947f483b1091fbd61c23ee153d36a5906dd9ff9dca23e9c492dd9e2d52881b63d6aa946040945586600052601482526130bc86856000206150cb565b506003015483519283526001600160a01b031690820152a47fce42d01b4b62e071f1b7278005978c13690345628d81b3a800596f18bee3ec71600080a4005b604051630ed3358760e11b81529081906104cd90889060048401614032565b604051631a85295d60e21b815260048101879052602490fd5b604051631df1207360e31b815260048101879052602490fd5b604051633194a35d60e21b815260ff8581166004830152919091166024820152604490fd5b604051633a7c9a7360e01b8152806104cd868560048401614032565b604051631a85295d60e21b815260048101839052602490fd5b3461032957604036600319011261032957600435602435600381101561032957816131d36106639361461d565b6131db614650565b61472f565b34610329576080366003190112610329576001600160401b0360043560243582811161032957613214903690600401613d0f565b90926044358181116103295761322e903690600401613d0f565b906064359561323c8661461d565b61324633876148f4565b61324f86614952565b85600052602093600885526040600020600191828201818911610bbc576132808961327a8354613f87565b83613fd8565b600089601f81116001146133f557806132a0926000916133ea575061401f565b90555b60038201908611610bbc5789926132c4876132be8454613f87565b84613fd8565b600090601f8811600114613354575092600461332e938896936133178861333b9b7f41eefeabe099264a9d78666f8bf3c6571e39f069716273a0a18a9b78bd2cf8a89e9d9b99600091613349575061401f565b90555b015560405196606088526060880191613f57565b9285840390860152613f57565b9360408201528033940390a3005b905089013538610a58565b90601f1988169083600052896000209160005b8181106133d25750937f41eefeabe099264a9d78666f8bf3c6571e39f069716273a0a18a9b78bd2cf8a89b9a98969360049361332e97938c61333b9d9b98106133b8575b505088811b01905561331a565b89013560001960038c901b60f8161c191690558f806133ab565b8983013584558e975092840192918b01918b01613367565b90508701358e610a58565b50601f198a1690826000528a8a6000209260005b8c898383106134435750505010613429575b50508389811b0190556132a3565b86013560001960038c901b60f8161c191690558b8061341b565b858c0135875590950194938401938e935001613409565b3461032957602036600319011261032957613473613beb565b600a54906001600160a01b0380831691338390036121a757169182156134c9576001600160a01b0319168217600a557f2a993d4e871d073b9f4666033ce39824e9c27550b82c6bcc87f9d0d5e44ed5d6600080a3005b604051636c5e4ba760e01b8152600490fd5b346103295760203660031901126103295760043560005260106020526020604060002054604051908152f35b3461032957600036600319011261032957613520614650565b6002548060d01c8061353e575b600280546001600160a01b03169055005b42111561357057600180546001600160d01b031660309290921b6001600160d01b0319169190911790555b808061352d565b507f2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5600080a1613569565b346103295760c0366003190112610329576004356001600160401b038111610329576135cb903690600401613d0f565b6024356001600160401b038111610329576135ea903690600401613d0f565b60449291923560ff811681036103295760a435946001600160a01b038616860361032957336001600160a01b03871603613a91576001600160a01b0386161561048757613636826147df565b15613a765760643515610cb3576101008311610ca15761365684826147fa565b613661368583613f20565b602081519101209586600052600e602052604060002054613a50576001600160a01b0381166000908152600f6020526040902054613a2e576064356000526010602052604060002054610c4a576136e86136bc600b54613f78565b9687600b55604051956136ce87613e2d565b8887526136dc368987613f20565b60208801523691613f20565b604085015260018060a01b0381166060850152606435608085015260843560a085015260ff831660c085015285600052600c6020526040600020968451885560208501518051906001600160401b038211610bbc576137578261374e60018d0154613f87565b60018d01613fd8565b602090601f83116001146139bc576137799291600091836139b157505061401f565b60018901555b6040850151948551986001600160401b038a11610bbc578989976137b560209c6137ac6002860154613f87565b60028601613fd8565b8b90601f831160011461390f5760c060067ffa9ea57a362168c75ca48d908207ef3878d9c79a2951bb9b3a48946888d5b5219a9895613808866138d99a9760ff9d9a978e9760009261195657505061401f565b60028201555b6003810160018060a01b0360608701511660018060a01b03198254161790556080850151600482015560a085015160058201550192015116908719918282541617905588600052600d8c526001604060002091825416179055600052600e8a528660406000205560018060a01b038116600052600f8a528660406000205560643560005260108a52866040600020556138a687615065565b506040519485941684526064358a85015260843560408501526080606085015260018060a01b0316966080840191613f57565b0390a3807fee005de85eb30512cdcf0830ff06248c436dcfe8c089aef5323850ed862535ab8360405160018152a2604051908152f35b90600284016000528c6000209160005b601f1985168110613997575060067ffa9ea57a362168c75ca48d908207ef3878d9c79a2951bb9b3a48946888d5b5219a989560018660ff9c99968d9660c0966138d99d9a601f1981161061397e575b505050811b01600282015561380e565b015160001960f88460031b161c1916905538808061396e565b8183015184558d9b50600190930192918e01918e0161391f565b015190508b80610ace565b919060018b016000526020600020906000935b601f1984168510613a13576001945083601f198116106139fa575b505050811b01600189015561377f565b015160001960f88460031b161c191690558a80806139ea565b818101518355602094850194600190930192909101906139cf565b60405163df1a0ee960e01b81526001600160a01b039091166004820152602490fd5b50836104cd60405192839263670492cb60e01b8452602060048501526024840191613f57565b60405163f3cdd0c360e01b815260ff83166004820152602490fd5b60405163082031ab60e31b8152600490fd5b3461032957602036600319011261032957610663600435613ac38161461d565b613acb614650565b6146bc565b34610329576060366003190112610329576103566104f3613aef613beb565b6044359060243590613eb6565b34610329576000366003190112610329576020604051620697808152f35b34610329576020366003190112610329576004359063ffffffff60e01b821680920361032957602091630d4d665760e21b8114908115613b5c575b5015158152f35b630d63993960e11b811491508115613bda575b8115613bc9575b8115613b84575b5083613b55565b6318a4c3c360e11b811491508115613b9e575b5083613b7d565b637965db0b60e01b811491508115613bb8575b5083613b97565b6301ffc9a760e01b14905083613bb1565b634352f83560e01b81149150613b76565b635995ca4760e01b81149150613b6f565b600435906001600160a01b038216820361032957565b602435906001600160a01b038216820361032957565b60005b838110613c2a5750506000910152565b8181015183820152602001613c1a565b90602091613c5381518092818552858086019101613c17565b601f01601f1916010190565b6020808201908083528351809252604092604081018260408560051b8401019601946000925b858410613c96575050505050505090565b909192939495968580613cfe600193603f198682030188528b519060c09063ffffffff835116815284830151858201528883015189820152606060ff8185015116908201526080878060a01b038185015116908201528160a080940151938201520190613c3a565b990194019401929594939190613c85565b9181601f84011215610329578235916001600160401b038311610329576020838186019501011161032957565b6004359063ffffffff8216820361032957565b60609060031901126103295760043590602435906044356001600160a01b03811681036103295790565b602090602060408183019282815285518094520193019160005b828110613da1575050505090565b835185529381019392810192600101613d93565b602090602060408183019282815285518094520193019160005b828110613ddd575050505090565b835163ffffffff1685529381019392810192600101613dcf565b6040906003190112610329576004359060243590565b60031115613e1757565b634e487b7160e01b600052602160045260246000fd5b60e081019081106001600160401b03821117610bbc57604052565b60c081019081106001600160401b03821117610bbc57604052565b602081019081106001600160401b03821117610bbc57604052565b90601f801991011681019081106001600160401b03821117610bbc57604052565b6001600160401b038111610bbc5760051b60200190565b6001600160a01b03166000908152600f602052604090205491908215613eef57613eec9260005260196020526040600020614507565b90565b505050604051613efe81613e63565b6000815290565b6001600160401b038111610bbc57601f01601f191660200190565b929192613f2c82613f05565b91613f3a6040519384613e7e565b829481845281830111610329578281602093846000960137010152565b908060209392818452848401376000828201840152601f01601f1916010190565b60001981146111855760010190565b90600182811c92168015613fb7575b6020831014613fa157565b634e487b7160e01b600052602260045260246000fd5b91607f1691613f96565b818110613fcc575050565b60008155600101613fc1565b9190601f8111613fe757505050565b614013926000526020600020906020601f840160051c83019310614015575b601f0160051c0190613fc1565b565b9091508190614006565b8160011b916000199060031b1c19161790565b6020909392919363ffffffff60408201951681520152565b9190820391821161118557565b8054821015614073576000526005602060002091020190600090565b634e487b7160e01b600052603260045260246000fd5b90815260208101919091526001600160a01b03909116604082015260600190565b80518210156140735760209160051b010190565b906140c882613e9f565b6140d56040519182613e7e565b82815280926140e6601f1991613e9f565b0190602036910137565b9081526001600160a01b03909116602082015260400190565b9060405191826000825461411c81613f87565b9081845260209460019160018116908160001461418a575060011461414b575b50505061401392500383613e7e565b600090815285812095935091905b818310614172575050614013935082010138808061413c565b85548884018501529485019487945091830191614159565b9250505061401394925060ff191682840152151560051b82010138808061413c565b6141b68154613f87565b90816141c0575050565b81601f600093116001146141d2575055565b9080839182526141f1601f60208420940160051c840160018501613fc1565b5555565b6141ff8282614f23565b1561423257600052600460205260406000209060005260205260ff6040600020541660001461422d57600290565b600190565b5050600090565b9061424381613e0d565b60ff80198354169116179055565b9060405161425e81613e48565b825463ffffffff1681526001830154602082015260028301546040820152600383015460ff8116606083015260081c6001600160a01b0316608082015291829060a0906142ad90600401614109565b910152565b60003381526020600f602052604082205480156143295782526019602052604082208054916142e083613e9f565b936142ee6040519586613e7e565b83855291825260208083209085015b84841061430c57505050505090565b60058360019261431b85614251565b8152019201930192906142fd565b50506040519061433882613e63565b815290565b6001600160a01b03166000908152600f60209081526040822054801561432957825260196020526040822080549161437483613e9f565b936143826040519586613e7e565b83855291825260208083209085015b8484106143a057505050505090565b6005836001926143af85614251565b815201920193019290614391565b9081600052600c602052604060002054156144325781600052600d60205260406000209081549015158060ff831615151461442c577fee005de85eb30512cdcf0830ff06248c436dcfe8c089aef5323850ed862535ab9260209260ff83169060ff1916179055604051908152a2565b50505050565b604051631df1207360e31b815260048101839052602490fd5b6002548060d01c801515908161447a575b50156144705760a01c65ffffffffffff1690565b5060015460d01c90565b905042113861445c565b6001546001600160a01b0381169160a09190911c65ffffffffffff1690565b9033600052600f602052604060002054918215613eef57613eec9260005260196020526040600020614507565b33600052600f60205260406000205480156144ee57613eec90614e59565b506040516144fb81613e63565b60008152600036813790565b92918354808310801590614615575b614604578061452684809361404a565b83116145f3575b505061453881613e9f565b9160406145486040519485613e7e565b828452601f1961455784613e9f565b019060005b8281106145b557505050829460005b838110614579575050505050565b808301908184116111855761459961459360019385614057565b50614251565b6145a382886140aa565b526145ae81876140aa565b500161456b565b60209082516145c381613e48565b600081528260008183015260008583015260606000818401526000608084015260a083015282890101520161455c565b6145fd925061404a565b813861452d565b5050509050604051613efe81613e63565b508115614516565b80158015614645575b61462d5750565b60249060405190632f55709960e01b82526004820152fd5b506005548111614626565b336000908152600080516020615517833981519152602052604081205460ff16156146785750565b6044906040519063e2517d3f60e01b82523360048301526024820152fd5b80600052600060205260406000203360005260205260ff60406000205416156146785750565b806000526008602052600260ff8160406000200154166146db81613e0d565b1461472c578060005260086020526002604060002001600260ff1982541617905560405190600282527f6cd1821b5b2695a5ef3f89c394dc4f867f8830814ef9b0badb5eb781e60c18dd60203393a3565b50565b61473882613e0d565b81156147c0578060005260086020528160ff6002604060002001541661475d82613e0d565b61476681613e0d565b146147bc57806000526008602052614785826002604060002001614239565b6040519161479281613e0d565b82527f6cd1821b5b2695a5ef3f89c394dc4f867f8830814ef9b0badb5eb781e60c18dd60203393a3565b5050565b60449160405191632626b9e160e11b83526004830152612c9c81613e0d565b60ff16600181101590816147f1575090565b60039150111590565b6003821080156148ea575b6148875760005b82811061481857505050565b818101356001600160f81b031916606160f81b811015806148dc575b600360fc1b82101591826148cd575b601760f91b81149081156148bf575b81156148b1575b50811592836148a9575b5081156148a1575b50156148875781159081614899575b506148875760010161480c565b60405163dee7956b60e01b8152600490fd5b90503861487a565b90503861486b565b915038614863565b602d60f81b14905038614859565b605f60f81b81149150614852565b603960f81b8111159250614843565b50603d60f91b811115614834565b5060208211614805565b906000828152600760205260408120818052602052604081209160018060a01b03169182825260205260ff6040822054161561492f57505050565b6064935060405192636a2ec10960e01b8452600484015260248301526044820152fd5b61495b8161461d565b80600052600860205260ff6002604060002001541661497981613e0d565b60018103614985575050565b6044925060405191630cb72fc560e01b83526004830152612c9c81613e0d565b8054610100600160a81b03191660089290921b610100600160a81b0316919091179055565b908082146147bc576149dc8154613f87565b906001600160401b038211610bbc576149f982610a858554613f87565b600090601f8311600114614a2a57614a1b929160009183614a1f57505061401f565b9055565b015490503880610ace565b815260208082208483528183209291601f1985169083905b828210614a7c575050908460019594939210614a63575b505050811b019055565b015460001960f88460031b161c19169055388080614a59565b8495819295850154815560018091019601940190614a42565b60008281526020601a81526040908183209363ffffffff80821695868652835283852054918215614c97575086855260198352838520916000199182820190828211614c8357845491848301928311614c6f57828103614ba3575b5050505081548015614b8f570190614b088282614057565b614b7b57614b76938893879693614b596004857f5f58ccef439eab99c8b6a28625d0becfea71ac8e06f667b5ba6ca6cac6ffd69a9b601597558a60018201558a60028201558a6003820155016141ac565b55838652601a815282862088875281528583812055528320615223565b5080a3565b634e487b7160e01b86526004869052602486fd5b634e487b7160e01b86526031600452602486fd5b614bc6614bbe83614bb4868a614057565b5054169488614057565b509187614057565b919091614c5b57808203614bf4575b505050888752601a855285872090875284528486205538808080614af0565b600481614c53948293541663ffffffff198554161784556001810154600185015560028101546002850155614c4b600385016003830160ff81541660ff1983541617825560018060a01b03905460081c16906149a5565b0191016149ca565b388080614bd5565b634e487b7160e01b8a5260048a905260248afd5b634e487b7160e01b89526011600452602489fd5b634e487b7160e01b88526011600452602488fd5b8451633a7c9a7360e01b81529081906104cd908a9060048401614032565b81601f82011215610329578051614ccb81613f05565b92614cd96040519485613e7e565b8184526020828401011161032957613eec9160208085019101613c17565b919063ffffffff831660009381855260209060138252604090614d1c85838920615223565b15614dd45750828652601782528086208487528252858181205582865260188252808620848752825280862060ff198154169055601682528086209586546000198101908111614dc0577f7608c8d2560e3c16ee716dc788d2e39b7225c0e40fc5bef4c8e66dff2b39f54b949596975585815260148352614d9f85838320615223565b50858152600c83528190206003015490516001600160a01b039091168152a3565b634e487b7160e01b82526011600452602482fd5b6104cd8592519283926368b8a40760e01b845260048401614032565b63ffffffff16906000908282526013602052614e0f816040842061531d565b15614e5357808252600d60205260ff60408320541615614e535760ff928252601860205260408220908252602052600660408083205492600c602052200154161690565b50905090565b90600091825260206014602052604083209060405180928391602082549182815201918752602087209387905b828210614ed657505050614e9c92500382613e7e565b614ea681516140be565b925b81518110156147bc578063ffffffff614ec3600193856140aa565b5116614ecf82876140aa565b5201614ea8565b855484526001958601958795509381019390910190614e86565b60115481101561407357601160005260206000200190600090565b80548210156140735760005260206000200190600090565b600052600390600360205260406000209182549260005b848110614f4b575050505050600090565b83614f568284614f0b565b905490851b1c14614f6957600101614f3a565b5050505050600190565b91909165ffffffffffff8080941691160191821161118557565b805490600160401b821015610bbc5781614faf916001614a1b94018155614f0b565b819391549060031b91821b91600019901b19161790565b9081156142325760405163852e86ab60e01b815260048101929092526000602483018190526001600160a01b039091166044830152602082606481305afa91821561505857819261501657505090565b9091506020813d602011615050575b8161503260209383613e7e565b8101031261504c5751908115158203615049575090565b80fd5b5080fd5b3d9150615025565b50604051903d90823e3d90fd5b6000818152601260205260408120546150c657601154600160401b8110156150b257908261509e614faf84600160409601601155614ef0565b905560115492815260126020522055600190565b634e487b7160e01b82526041600452602482fd5b905090565b6150d5828261531d565b61423257806150e683600193614f8d565b80549260005201602052604060002055600190565b90613eec91801580615122575b156154a157600280546001600160a01b03191690556154a1565b506002546001600160a01b03838116911614615108565b600081815260126020526040812054909190801561521e576000199080820181811161520a57601154908382019182116151f6578181036151c2575b50505060115480156151ae5781019061518d82614ef0565b909182549160031b1b19169055601155815260126020526040812055600190565b634e487b7160e01b84526031600452602484fd5b6151e06151d1614faf93614ef0565b90549060031b1c928392614ef0565b9055845260126020526040842055388080615175565b634e487b7160e01b86526011600452602486fd5b634e487b7160e01b85526011600452602485fd5b505090565b906001820190600092818452826020526040842054908115156000146152e457600019918083018181116152d057825490848201918211614c835781810361529b575b50505080548015614b8f5782019161527e8383614f0b565b909182549160031b1b191690555582526020526040812055600190565b6152bb6152ab614faf9386614f0b565b90549060031b1c92839286614f0b565b90558652846020526040862055388080615266565b634e487b7160e01b87526011600452602487fd5b5050505090565b65ffffffffffff908181116152fe571690565b604490604051906306dfcc6560e41b8252603060048301526024820152fd5b60019160005201602052604060002054151590565b6001600160a01b03166000818152600080516020615517833981519152602052604081205490919060ff166153ac57818052816020526040822081835260205260408220600160ff1982541617905533917f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d8180a4600190565b5090565b9060009180835282602052604083209160018060a01b03169182845260205260ff6040842054161560001461521e57808352826020526040832082845260205260408320600160ff198254161790557f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d339380a4600190565b6001600160a01b03166000818152600080516020615517833981519152602052604081205490919060ff16156153ac5781805281602052604082208183526020526040822060ff19815416905533917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b8180a4600190565b9060009180835282602052604083209160018060a01b03169182845260205260ff60408420541660001461521e5780835282602052604083208284526020526040832060ff1981541690557ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b339380a460019056fead3228b676f7d3cd4284a5443f17f1962b36e491b30a40b2405849e597ba5fb5a2646970667358221220c8a7813d341b81f980ead67fde7879fee7e3d6a589a7e3cbc6432f49ae36384364736f6c63430008180033",
}

// ClueEntitiesABI is the input ABI used to generate the binding from.
// Deprecated: Use ClueEntitiesMetaData.ABI instead.
var ClueEntitiesABI = ClueEntitiesMetaData.ABI

// ClueEntitiesBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ClueEntitiesMetaData.Bin instead.
var ClueEntitiesBin = ClueEntitiesMetaData.Bin

// DeployClueEntities deploys a new Ethereum contract, binding an instance of ClueEntities to it.
func DeployClueEntities(auth *bind.TransactOpts, backend bind.ContractBackend, admin common.Address, adminDelay *big.Int) (common.Address, *types.Transaction, *ClueEntities, error) {
	parsed, err := ClueEntitiesMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ClueEntitiesBin), backend, admin, adminDelay)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &ClueEntities{ClueEntitiesCaller: ClueEntitiesCaller{contract: contract}, ClueEntitiesTransactor: ClueEntitiesTransactor{contract: contract}, ClueEntitiesFilterer: ClueEntitiesFilterer{contract: contract}}, nil
}

// ClueEntities is an auto generated Go binding around an Ethereum contract.
type ClueEntities struct {
	ClueEntitiesCaller     // Read-only binding to the contract
	ClueEntitiesTransactor // Write-only binding to the contract
	ClueEntitiesFilterer   // Log filterer for contract events
}

// ClueEntitiesCaller is an auto generated read-only Go binding around an Ethereum contract.
type ClueEntitiesCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueEntitiesTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ClueEntitiesTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueEntitiesFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ClueEntitiesFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueEntitiesSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ClueEntitiesSession struct {
	Contract     *ClueEntities     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ClueEntitiesCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ClueEntitiesCallerSession struct {
	Contract *ClueEntitiesCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// ClueEntitiesTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ClueEntitiesTransactorSession struct {
	Contract     *ClueEntitiesTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// ClueEntitiesRaw is an auto generated low-level Go binding around an Ethereum contract.
type ClueEntitiesRaw struct {
	Contract *ClueEntities // Generic contract binding to access the raw methods on
}

// ClueEntitiesCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ClueEntitiesCallerRaw struct {
	Contract *ClueEntitiesCaller // Generic read-only contract binding to access the raw methods on
}

// ClueEntitiesTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ClueEntitiesTransactorRaw struct {
	Contract *ClueEntitiesTransactor // Generic write-only contract binding to access the raw methods on
}

// NewClueEntities creates a new instance of ClueEntities, bound to a specific deployed contract.
func NewClueEntities(address common.Address, backend bind.ContractBackend) (*ClueEntities, error) {
	contract, err := bindClueEntities(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ClueEntities{ClueEntitiesCaller: ClueEntitiesCaller{contract: contract}, ClueEntitiesTransactor: ClueEntitiesTransactor{contract: contract}, ClueEntitiesFilterer: ClueEntitiesFilterer{contract: contract}}, nil
}

// NewClueEntitiesCaller creates a new read-only instance of ClueEntities, bound to a specific deployed contract.
func NewClueEntitiesCaller(address common.Address, caller bind.ContractCaller) (*ClueEntitiesCaller, error) {
	contract, err := bindClueEntities(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesCaller{contract: contract}, nil
}

// NewClueEntitiesTransactor creates a new write-only instance of ClueEntities, bound to a specific deployed contract.
func NewClueEntitiesTransactor(address common.Address, transactor bind.ContractTransactor) (*ClueEntitiesTransactor, error) {
	contract, err := bindClueEntities(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesTransactor{contract: contract}, nil
}

// NewClueEntitiesFilterer creates a new log filterer instance of ClueEntities, bound to a specific deployed contract.
func NewClueEntitiesFilterer(address common.Address, filterer bind.ContractFilterer) (*ClueEntitiesFilterer, error) {
	contract, err := bindClueEntities(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesFilterer{contract: contract}, nil
}

// bindClueEntities binds a generic wrapper to an already deployed contract.
func bindClueEntities(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ClueEntitiesMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueEntities *ClueEntitiesRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueEntities.Contract.ClueEntitiesCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueEntities *ClueEntitiesRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueEntities.Contract.ClueEntitiesTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueEntities *ClueEntitiesRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueEntities.Contract.ClueEntitiesTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueEntities *ClueEntitiesCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueEntities.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueEntities *ClueEntitiesTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueEntities.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueEntities *ClueEntitiesTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueEntities.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueEntities *ClueEntitiesCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueEntities *ClueEntitiesSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _ClueEntities.Contract.DEFAULTADMINROLE(&_ClueEntities.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueEntities *ClueEntitiesCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _ClueEntities.Contract.DEFAULTADMINROLE(&_ClueEntities.CallOpts)
}

// ActiveLinkedSentinelsOf is a free data retrieval call binding the contract method 0x385f8581.
//
// Solidity: function activeLinkedSentinelsOf(uint32 code, uint8 kindMask) view returns(uint256[] result)
func (_ClueEntities *ClueEntitiesCaller) ActiveLinkedSentinelsOf(opts *bind.CallOpts, code uint32, kindMask uint8) ([]*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "activeLinkedSentinelsOf", code, kindMask)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// ActiveLinkedSentinelsOf is a free data retrieval call binding the contract method 0x385f8581.
//
// Solidity: function activeLinkedSentinelsOf(uint32 code, uint8 kindMask) view returns(uint256[] result)
func (_ClueEntities *ClueEntitiesSession) ActiveLinkedSentinelsOf(code uint32, kindMask uint8) ([]*big.Int, error) {
	return _ClueEntities.Contract.ActiveLinkedSentinelsOf(&_ClueEntities.CallOpts, code, kindMask)
}

// ActiveLinkedSentinelsOf is a free data retrieval call binding the contract method 0x385f8581.
//
// Solidity: function activeLinkedSentinelsOf(uint32 code, uint8 kindMask) view returns(uint256[] result)
func (_ClueEntities *ClueEntitiesCallerSession) ActiveLinkedSentinelsOf(code uint32, kindMask uint8) ([]*big.Int, error) {
	return _ClueEntities.Contract.ActiveLinkedSentinelsOf(&_ClueEntities.CallOpts, code, kindMask)
}

// Authorizer is a free data retrieval call binding the contract method 0xd09edf31.
//
// Solidity: function authorizer() view returns(address)
func (_ClueEntities *ClueEntitiesCaller) Authorizer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "authorizer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Authorizer is a free data retrieval call binding the contract method 0xd09edf31.
//
// Solidity: function authorizer() view returns(address)
func (_ClueEntities *ClueEntitiesSession) Authorizer() (common.Address, error) {
	return _ClueEntities.Contract.Authorizer(&_ClueEntities.CallOpts)
}

// Authorizer is a free data retrieval call binding the contract method 0xd09edf31.
//
// Solidity: function authorizer() view returns(address)
func (_ClueEntities *ClueEntitiesCallerSession) Authorizer() (common.Address, error) {
	return _ClueEntities.Contract.Authorizer(&_ClueEntities.CallOpts)
}

// DefaultAdmin is a free data retrieval call binding the contract method 0x84ef8ffc.
//
// Solidity: function defaultAdmin() view returns(address)
func (_ClueEntities *ClueEntitiesCaller) DefaultAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "defaultAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DefaultAdmin is a free data retrieval call binding the contract method 0x84ef8ffc.
//
// Solidity: function defaultAdmin() view returns(address)
func (_ClueEntities *ClueEntitiesSession) DefaultAdmin() (common.Address, error) {
	return _ClueEntities.Contract.DefaultAdmin(&_ClueEntities.CallOpts)
}

// DefaultAdmin is a free data retrieval call binding the contract method 0x84ef8ffc.
//
// Solidity: function defaultAdmin() view returns(address)
func (_ClueEntities *ClueEntitiesCallerSession) DefaultAdmin() (common.Address, error) {
	return _ClueEntities.Contract.DefaultAdmin(&_ClueEntities.CallOpts)
}

// DefaultAdminDelay is a free data retrieval call binding the contract method 0xcc8463c8.
//
// Solidity: function defaultAdminDelay() view returns(uint48)
func (_ClueEntities *ClueEntitiesCaller) DefaultAdminDelay(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "defaultAdminDelay")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultAdminDelay is a free data retrieval call binding the contract method 0xcc8463c8.
//
// Solidity: function defaultAdminDelay() view returns(uint48)
func (_ClueEntities *ClueEntitiesSession) DefaultAdminDelay() (*big.Int, error) {
	return _ClueEntities.Contract.DefaultAdminDelay(&_ClueEntities.CallOpts)
}

// DefaultAdminDelay is a free data retrieval call binding the contract method 0xcc8463c8.
//
// Solidity: function defaultAdminDelay() view returns(uint48)
func (_ClueEntities *ClueEntitiesCallerSession) DefaultAdminDelay() (*big.Int, error) {
	return _ClueEntities.Contract.DefaultAdminDelay(&_ClueEntities.CallOpts)
}

// DefaultAdminDelayIncreaseWait is a free data retrieval call binding the contract method 0x022d63fb.
//
// Solidity: function defaultAdminDelayIncreaseWait() view returns(uint48)
func (_ClueEntities *ClueEntitiesCaller) DefaultAdminDelayIncreaseWait(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "defaultAdminDelayIncreaseWait")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultAdminDelayIncreaseWait is a free data retrieval call binding the contract method 0x022d63fb.
//
// Solidity: function defaultAdminDelayIncreaseWait() view returns(uint48)
func (_ClueEntities *ClueEntitiesSession) DefaultAdminDelayIncreaseWait() (*big.Int, error) {
	return _ClueEntities.Contract.DefaultAdminDelayIncreaseWait(&_ClueEntities.CallOpts)
}

// DefaultAdminDelayIncreaseWait is a free data retrieval call binding the contract method 0x022d63fb.
//
// Solidity: function defaultAdminDelayIncreaseWait() view returns(uint48)
func (_ClueEntities *ClueEntitiesCallerSession) DefaultAdminDelayIncreaseWait() (*big.Int, error) {
	return _ClueEntities.Contract.DefaultAdminDelayIncreaseWait(&_ClueEntities.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueEntities *ClueEntitiesCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueEntities *ClueEntitiesSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _ClueEntities.Contract.GetRoleAdmin(&_ClueEntities.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueEntities *ClueEntitiesCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _ClueEntities.Contract.GetRoleAdmin(&_ClueEntities.CallOpts, role)
}

// HasOrgRole is a free data retrieval call binding the contract method 0x852e86ab.
//
// Solidity: function hasOrgRole(uint256 orgId, bytes32 role, address account) view returns(bool)
func (_ClueEntities *ClueEntitiesCaller) HasOrgRole(opts *bind.CallOpts, orgId *big.Int, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "hasOrgRole", orgId, role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasOrgRole is a free data retrieval call binding the contract method 0x852e86ab.
//
// Solidity: function hasOrgRole(uint256 orgId, bytes32 role, address account) view returns(bool)
func (_ClueEntities *ClueEntitiesSession) HasOrgRole(orgId *big.Int, role [32]byte, account common.Address) (bool, error) {
	return _ClueEntities.Contract.HasOrgRole(&_ClueEntities.CallOpts, orgId, role, account)
}

// HasOrgRole is a free data retrieval call binding the contract method 0x852e86ab.
//
// Solidity: function hasOrgRole(uint256 orgId, bytes32 role, address account) view returns(bool)
func (_ClueEntities *ClueEntitiesCallerSession) HasOrgRole(orgId *big.Int, role [32]byte, account common.Address) (bool, error) {
	return _ClueEntities.Contract.HasOrgRole(&_ClueEntities.CallOpts, orgId, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueEntities *ClueEntitiesCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueEntities *ClueEntitiesSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _ClueEntities.Contract.HasRole(&_ClueEntities.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueEntities *ClueEntitiesCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _ClueEntities.Contract.HasRole(&_ClueEntities.CallOpts, role, account)
}

// IsCodeSentinel is a free data retrieval call binding the contract method 0xba397028.
//
// Solidity: function isCodeSentinel(uint32 code, uint256 sentinelId) view returns(bool)
func (_ClueEntities *ClueEntitiesCaller) IsCodeSentinel(opts *bind.CallOpts, code uint32, sentinelId *big.Int) (bool, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "isCodeSentinel", code, sentinelId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsCodeSentinel is a free data retrieval call binding the contract method 0xba397028.
//
// Solidity: function isCodeSentinel(uint32 code, uint256 sentinelId) view returns(bool)
func (_ClueEntities *ClueEntitiesSession) IsCodeSentinel(code uint32, sentinelId *big.Int) (bool, error) {
	return _ClueEntities.Contract.IsCodeSentinel(&_ClueEntities.CallOpts, code, sentinelId)
}

// IsCodeSentinel is a free data retrieval call binding the contract method 0xba397028.
//
// Solidity: function isCodeSentinel(uint32 code, uint256 sentinelId) view returns(bool)
func (_ClueEntities *ClueEntitiesCallerSession) IsCodeSentinel(code uint32, sentinelId *big.Int) (bool, error) {
	return _ClueEntities.Contract.IsCodeSentinel(&_ClueEntities.CallOpts, code, sentinelId)
}

// IsSentinelActive is a free data retrieval call binding the contract method 0xe70b9010.
//
// Solidity: function isSentinelActive(uint256 sentinelId) view returns(bool)
func (_ClueEntities *ClueEntitiesCaller) IsSentinelActive(opts *bind.CallOpts, sentinelId *big.Int) (bool, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "isSentinelActive", sentinelId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsSentinelActive is a free data retrieval call binding the contract method 0xe70b9010.
//
// Solidity: function isSentinelActive(uint256 sentinelId) view returns(bool)
func (_ClueEntities *ClueEntitiesSession) IsSentinelActive(sentinelId *big.Int) (bool, error) {
	return _ClueEntities.Contract.IsSentinelActive(&_ClueEntities.CallOpts, sentinelId)
}

// IsSentinelActive is a free data retrieval call binding the contract method 0xe70b9010.
//
// Solidity: function isSentinelActive(uint256 sentinelId) view returns(bool)
func (_ClueEntities *ClueEntitiesCallerSession) IsSentinelActive(sentinelId *big.Int) (bool, error) {
	return _ClueEntities.Contract.IsSentinelActive(&_ClueEntities.CallOpts, sentinelId)
}

// IsSentinelLinked is a free data retrieval call binding the contract method 0x737315b4.
//
// Solidity: function isSentinelLinked(uint32 code) view returns(bool)
func (_ClueEntities *ClueEntitiesCaller) IsSentinelLinked(opts *bind.CallOpts, code uint32) (bool, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "isSentinelLinked", code)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsSentinelLinked is a free data retrieval call binding the contract method 0x737315b4.
//
// Solidity: function isSentinelLinked(uint32 code) view returns(bool)
func (_ClueEntities *ClueEntitiesSession) IsSentinelLinked(code uint32) (bool, error) {
	return _ClueEntities.Contract.IsSentinelLinked(&_ClueEntities.CallOpts, code)
}

// IsSentinelLinked is a free data retrieval call binding the contract method 0x737315b4.
//
// Solidity: function isSentinelLinked(uint32 code) view returns(bool)
func (_ClueEntities *ClueEntitiesCallerSession) IsSentinelLinked(code uint32) (bool, error) {
	return _ClueEntities.Contract.IsSentinelLinked(&_ClueEntities.CallOpts, code)
}

// LinkedCodesOf is a free data retrieval call binding the contract method 0x3b026931.
//
// Solidity: function linkedCodesOf(uint256 sentinelId) view returns(uint32[] codes)
func (_ClueEntities *ClueEntitiesCaller) LinkedCodesOf(opts *bind.CallOpts, sentinelId *big.Int) ([]uint32, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "linkedCodesOf", sentinelId)

	if err != nil {
		return *new([]uint32), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)

	return out0, err

}

// LinkedCodesOf is a free data retrieval call binding the contract method 0x3b026931.
//
// Solidity: function linkedCodesOf(uint256 sentinelId) view returns(uint32[] codes)
func (_ClueEntities *ClueEntitiesSession) LinkedCodesOf(sentinelId *big.Int) ([]uint32, error) {
	return _ClueEntities.Contract.LinkedCodesOf(&_ClueEntities.CallOpts, sentinelId)
}

// LinkedCodesOf is a free data retrieval call binding the contract method 0x3b026931.
//
// Solidity: function linkedCodesOf(uint256 sentinelId) view returns(uint32[] codes)
func (_ClueEntities *ClueEntitiesCallerSession) LinkedCodesOf(sentinelId *big.Int) ([]uint32, error) {
	return _ClueEntities.Contract.LinkedCodesOf(&_ClueEntities.CallOpts, sentinelId)
}

// LinkedSentinelsOf is a free data retrieval call binding the contract method 0x8f2863e6.
//
// Solidity: function linkedSentinelsOf(uint32 code) view returns(uint256[])
func (_ClueEntities *ClueEntitiesCaller) LinkedSentinelsOf(opts *bind.CallOpts, code uint32) ([]*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "linkedSentinelsOf", code)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// LinkedSentinelsOf is a free data retrieval call binding the contract method 0x8f2863e6.
//
// Solidity: function linkedSentinelsOf(uint32 code) view returns(uint256[])
func (_ClueEntities *ClueEntitiesSession) LinkedSentinelsOf(code uint32) ([]*big.Int, error) {
	return _ClueEntities.Contract.LinkedSentinelsOf(&_ClueEntities.CallOpts, code)
}

// LinkedSentinelsOf is a free data retrieval call binding the contract method 0x8f2863e6.
//
// Solidity: function linkedSentinelsOf(uint32 code) view returns(uint256[])
func (_ClueEntities *ClueEntitiesCallerSession) LinkedSentinelsOf(code uint32) ([]*big.Int, error) {
	return _ClueEntities.Contract.LinkedSentinelsOf(&_ClueEntities.CallOpts, code)
}

// ListSentinels is a free data retrieval call binding the contract method 0xa4dec55c.
//
// Solidity: function listSentinels() view returns(uint256[])
func (_ClueEntities *ClueEntitiesCaller) ListSentinels(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "listSentinels")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// ListSentinels is a free data retrieval call binding the contract method 0xa4dec55c.
//
// Solidity: function listSentinels() view returns(uint256[])
func (_ClueEntities *ClueEntitiesSession) ListSentinels() ([]*big.Int, error) {
	return _ClueEntities.Contract.ListSentinels(&_ClueEntities.CallOpts)
}

// ListSentinels is a free data retrieval call binding the contract method 0xa4dec55c.
//
// Solidity: function listSentinels() view returns(uint256[])
func (_ClueEntities *ClueEntitiesCallerSession) ListSentinels() ([]*big.Int, error) {
	return _ClueEntities.Contract.ListSentinels(&_ClueEntities.CallOpts)
}

// MyLinkedCodes is a free data retrieval call binding the contract method 0xf05bf391.
//
// Solidity: function myLinkedCodes() view returns(uint32[])
func (_ClueEntities *ClueEntitiesCaller) MyLinkedCodes(opts *bind.CallOpts) ([]uint32, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "myLinkedCodes")

	if err != nil {
		return *new([]uint32), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)

	return out0, err

}

// MyLinkedCodes is a free data retrieval call binding the contract method 0xf05bf391.
//
// Solidity: function myLinkedCodes() view returns(uint32[])
func (_ClueEntities *ClueEntitiesSession) MyLinkedCodes() ([]uint32, error) {
	return _ClueEntities.Contract.MyLinkedCodes(&_ClueEntities.CallOpts)
}

// MyLinkedCodes is a free data retrieval call binding the contract method 0xf05bf391.
//
// Solidity: function myLinkedCodes() view returns(uint32[])
func (_ClueEntities *ClueEntitiesCallerSession) MyLinkedCodes() ([]uint32, error) {
	return _ClueEntities.Contract.MyLinkedCodes(&_ClueEntities.CallOpts)
}

// MySentinelLinkRequests is a free data retrieval call binding the contract method 0x7cc60f06.
//
// Solidity: function mySentinelLinkRequests() view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesCaller) MySentinelLinkRequests(opts *bind.CallOpts) ([]IClueSentinelSentinelLinkRequest, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "mySentinelLinkRequests")

	if err != nil {
		return *new([]IClueSentinelSentinelLinkRequest), err
	}

	out0 := *abi.ConvertType(out[0], new([]IClueSentinelSentinelLinkRequest)).(*[]IClueSentinelSentinelLinkRequest)

	return out0, err

}

// MySentinelLinkRequests is a free data retrieval call binding the contract method 0x7cc60f06.
//
// Solidity: function mySentinelLinkRequests() view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesSession) MySentinelLinkRequests() ([]IClueSentinelSentinelLinkRequest, error) {
	return _ClueEntities.Contract.MySentinelLinkRequests(&_ClueEntities.CallOpts)
}

// MySentinelLinkRequests is a free data retrieval call binding the contract method 0x7cc60f06.
//
// Solidity: function mySentinelLinkRequests() view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesCallerSession) MySentinelLinkRequests() ([]IClueSentinelSentinelLinkRequest, error) {
	return _ClueEntities.Contract.MySentinelLinkRequests(&_ClueEntities.CallOpts)
}

// MySentinelLinkRequests0 is a free data retrieval call binding the contract method 0xd946aeaa.
//
// Solidity: function mySentinelLinkRequests(uint256 offset, uint256 limit) view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesCaller) MySentinelLinkRequests0(opts *bind.CallOpts, offset *big.Int, limit *big.Int) ([]IClueSentinelSentinelLinkRequest, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "mySentinelLinkRequests0", offset, limit)

	if err != nil {
		return *new([]IClueSentinelSentinelLinkRequest), err
	}

	out0 := *abi.ConvertType(out[0], new([]IClueSentinelSentinelLinkRequest)).(*[]IClueSentinelSentinelLinkRequest)

	return out0, err

}

// MySentinelLinkRequests0 is a free data retrieval call binding the contract method 0xd946aeaa.
//
// Solidity: function mySentinelLinkRequests(uint256 offset, uint256 limit) view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesSession) MySentinelLinkRequests0(offset *big.Int, limit *big.Int) ([]IClueSentinelSentinelLinkRequest, error) {
	return _ClueEntities.Contract.MySentinelLinkRequests0(&_ClueEntities.CallOpts, offset, limit)
}

// MySentinelLinkRequests0 is a free data retrieval call binding the contract method 0xd946aeaa.
//
// Solidity: function mySentinelLinkRequests(uint256 offset, uint256 limit) view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesCallerSession) MySentinelLinkRequests0(offset *big.Int, limit *big.Int) ([]IClueSentinelSentinelLinkRequest, error) {
	return _ClueEntities.Contract.MySentinelLinkRequests0(&_ClueEntities.CallOpts, offset, limit)
}

// OrganisationOf is a free data retrieval call binding the contract method 0x78c7c8b4.
//
// Solidity: function organisationOf(uint256 orgId) view returns((uint64,string,uint8,string,bytes32,uint32))
func (_ClueEntities *ClueEntitiesCaller) OrganisationOf(opts *bind.CallOpts, orgId *big.Int) (IClueOrganisationOrganisation, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "organisationOf", orgId)

	if err != nil {
		return *new(IClueOrganisationOrganisation), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueOrganisationOrganisation)).(*IClueOrganisationOrganisation)

	return out0, err

}

// OrganisationOf is a free data retrieval call binding the contract method 0x78c7c8b4.
//
// Solidity: function organisationOf(uint256 orgId) view returns((uint64,string,uint8,string,bytes32,uint32))
func (_ClueEntities *ClueEntitiesSession) OrganisationOf(orgId *big.Int) (IClueOrganisationOrganisation, error) {
	return _ClueEntities.Contract.OrganisationOf(&_ClueEntities.CallOpts, orgId)
}

// OrganisationOf is a free data retrieval call binding the contract method 0x78c7c8b4.
//
// Solidity: function organisationOf(uint256 orgId) view returns((uint64,string,uint8,string,bytes32,uint32))
func (_ClueEntities *ClueEntitiesCallerSession) OrganisationOf(orgId *big.Int) (IClueOrganisationOrganisation, error) {
	return _ClueEntities.Contract.OrganisationOf(&_ClueEntities.CallOpts, orgId)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClueEntities *ClueEntitiesCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClueEntities *ClueEntitiesSession) Owner() (common.Address, error) {
	return _ClueEntities.Contract.Owner(&_ClueEntities.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClueEntities *ClueEntitiesCallerSession) Owner() (common.Address, error) {
	return _ClueEntities.Contract.Owner(&_ClueEntities.CallOpts)
}

// PendingDefaultAdmin is a free data retrieval call binding the contract method 0xcf6eefb7.
//
// Solidity: function pendingDefaultAdmin() view returns(address newAdmin, uint48 schedule)
func (_ClueEntities *ClueEntitiesCaller) PendingDefaultAdmin(opts *bind.CallOpts) (struct {
	NewAdmin common.Address
	Schedule *big.Int
}, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "pendingDefaultAdmin")

	outstruct := new(struct {
		NewAdmin common.Address
		Schedule *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.NewAdmin = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Schedule = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// PendingDefaultAdmin is a free data retrieval call binding the contract method 0xcf6eefb7.
//
// Solidity: function pendingDefaultAdmin() view returns(address newAdmin, uint48 schedule)
func (_ClueEntities *ClueEntitiesSession) PendingDefaultAdmin() (struct {
	NewAdmin common.Address
	Schedule *big.Int
}, error) {
	return _ClueEntities.Contract.PendingDefaultAdmin(&_ClueEntities.CallOpts)
}

// PendingDefaultAdmin is a free data retrieval call binding the contract method 0xcf6eefb7.
//
// Solidity: function pendingDefaultAdmin() view returns(address newAdmin, uint48 schedule)
func (_ClueEntities *ClueEntitiesCallerSession) PendingDefaultAdmin() (struct {
	NewAdmin common.Address
	Schedule *big.Int
}, error) {
	return _ClueEntities.Contract.PendingDefaultAdmin(&_ClueEntities.CallOpts)
}

// PendingDefaultAdminDelay is a free data retrieval call binding the contract method 0xa1eda53c.
//
// Solidity: function pendingDefaultAdminDelay() view returns(uint48 newDelay, uint48 schedule)
func (_ClueEntities *ClueEntitiesCaller) PendingDefaultAdminDelay(opts *bind.CallOpts) (struct {
	NewDelay *big.Int
	Schedule *big.Int
}, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "pendingDefaultAdminDelay")

	outstruct := new(struct {
		NewDelay *big.Int
		Schedule *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.NewDelay = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Schedule = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// PendingDefaultAdminDelay is a free data retrieval call binding the contract method 0xa1eda53c.
//
// Solidity: function pendingDefaultAdminDelay() view returns(uint48 newDelay, uint48 schedule)
func (_ClueEntities *ClueEntitiesSession) PendingDefaultAdminDelay() (struct {
	NewDelay *big.Int
	Schedule *big.Int
}, error) {
	return _ClueEntities.Contract.PendingDefaultAdminDelay(&_ClueEntities.CallOpts)
}

// PendingDefaultAdminDelay is a free data retrieval call binding the contract method 0xa1eda53c.
//
// Solidity: function pendingDefaultAdminDelay() view returns(uint48 newDelay, uint48 schedule)
func (_ClueEntities *ClueEntitiesCallerSession) PendingDefaultAdminDelay() (struct {
	NewDelay *big.Int
	Schedule *big.Int
}, error) {
	return _ClueEntities.Contract.PendingDefaultAdminDelay(&_ClueEntities.CallOpts)
}

// SentinelIdByAccount is a free data retrieval call binding the contract method 0x61a05114.
//
// Solidity: function sentinelIdByAccount(address account) view returns(uint256)
func (_ClueEntities *ClueEntitiesCaller) SentinelIdByAccount(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "sentinelIdByAccount", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SentinelIdByAccount is a free data retrieval call binding the contract method 0x61a05114.
//
// Solidity: function sentinelIdByAccount(address account) view returns(uint256)
func (_ClueEntities *ClueEntitiesSession) SentinelIdByAccount(account common.Address) (*big.Int, error) {
	return _ClueEntities.Contract.SentinelIdByAccount(&_ClueEntities.CallOpts, account)
}

// SentinelIdByAccount is a free data retrieval call binding the contract method 0x61a05114.
//
// Solidity: function sentinelIdByAccount(address account) view returns(uint256)
func (_ClueEntities *ClueEntitiesCallerSession) SentinelIdByAccount(account common.Address) (*big.Int, error) {
	return _ClueEntities.Contract.SentinelIdByAccount(&_ClueEntities.CallOpts, account)
}

// SentinelIdByName is a free data retrieval call binding the contract method 0x6d6646f0.
//
// Solidity: function sentinelIdByName(string name) view returns(uint256)
func (_ClueEntities *ClueEntitiesCaller) SentinelIdByName(opts *bind.CallOpts, name string) (*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "sentinelIdByName", name)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SentinelIdByName is a free data retrieval call binding the contract method 0x6d6646f0.
//
// Solidity: function sentinelIdByName(string name) view returns(uint256)
func (_ClueEntities *ClueEntitiesSession) SentinelIdByName(name string) (*big.Int, error) {
	return _ClueEntities.Contract.SentinelIdByName(&_ClueEntities.CallOpts, name)
}

// SentinelIdByName is a free data retrieval call binding the contract method 0x6d6646f0.
//
// Solidity: function sentinelIdByName(string name) view returns(uint256)
func (_ClueEntities *ClueEntitiesCallerSession) SentinelIdByName(name string) (*big.Int, error) {
	return _ClueEntities.Contract.SentinelIdByName(&_ClueEntities.CallOpts, name)
}

// SentinelIdBySigner is a free data retrieval call binding the contract method 0x0ef21589.
//
// Solidity: function sentinelIdBySigner(bytes32 signer) view returns(uint256)
func (_ClueEntities *ClueEntitiesCaller) SentinelIdBySigner(opts *bind.CallOpts, signer [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "sentinelIdBySigner", signer)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SentinelIdBySigner is a free data retrieval call binding the contract method 0x0ef21589.
//
// Solidity: function sentinelIdBySigner(bytes32 signer) view returns(uint256)
func (_ClueEntities *ClueEntitiesSession) SentinelIdBySigner(signer [32]byte) (*big.Int, error) {
	return _ClueEntities.Contract.SentinelIdBySigner(&_ClueEntities.CallOpts, signer)
}

// SentinelIdBySigner is a free data retrieval call binding the contract method 0x0ef21589.
//
// Solidity: function sentinelIdBySigner(bytes32 signer) view returns(uint256)
func (_ClueEntities *ClueEntitiesCallerSession) SentinelIdBySigner(signer [32]byte) (*big.Int, error) {
	return _ClueEntities.Contract.SentinelIdBySigner(&_ClueEntities.CallOpts, signer)
}

// SentinelKindOnCode is a free data retrieval call binding the contract method 0xbe7f3644.
//
// Solidity: function sentinelKindOnCode(uint32 code, uint256 sentinelId) view returns(uint8)
func (_ClueEntities *ClueEntitiesCaller) SentinelKindOnCode(opts *bind.CallOpts, code uint32, sentinelId *big.Int) (uint8, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "sentinelKindOnCode", code, sentinelId)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// SentinelKindOnCode is a free data retrieval call binding the contract method 0xbe7f3644.
//
// Solidity: function sentinelKindOnCode(uint32 code, uint256 sentinelId) view returns(uint8)
func (_ClueEntities *ClueEntitiesSession) SentinelKindOnCode(code uint32, sentinelId *big.Int) (uint8, error) {
	return _ClueEntities.Contract.SentinelKindOnCode(&_ClueEntities.CallOpts, code, sentinelId)
}

// SentinelKindOnCode is a free data retrieval call binding the contract method 0xbe7f3644.
//
// Solidity: function sentinelKindOnCode(uint32 code, uint256 sentinelId) view returns(uint8)
func (_ClueEntities *ClueEntitiesCallerSession) SentinelKindOnCode(code uint32, sentinelId *big.Int) (uint8, error) {
	return _ClueEntities.Contract.SentinelKindOnCode(&_ClueEntities.CallOpts, code, sentinelId)
}

// SentinelLinkCount is a free data retrieval call binding the contract method 0xcc300af5.
//
// Solidity: function sentinelLinkCount(uint256 sentinelId) view returns(uint256)
func (_ClueEntities *ClueEntitiesCaller) SentinelLinkCount(opts *bind.CallOpts, sentinelId *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "sentinelLinkCount", sentinelId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SentinelLinkCount is a free data retrieval call binding the contract method 0xcc300af5.
//
// Solidity: function sentinelLinkCount(uint256 sentinelId) view returns(uint256)
func (_ClueEntities *ClueEntitiesSession) SentinelLinkCount(sentinelId *big.Int) (*big.Int, error) {
	return _ClueEntities.Contract.SentinelLinkCount(&_ClueEntities.CallOpts, sentinelId)
}

// SentinelLinkCount is a free data retrieval call binding the contract method 0xcc300af5.
//
// Solidity: function sentinelLinkCount(uint256 sentinelId) view returns(uint256)
func (_ClueEntities *ClueEntitiesCallerSession) SentinelLinkCount(sentinelId *big.Int) (*big.Int, error) {
	return _ClueEntities.Contract.SentinelLinkCount(&_ClueEntities.CallOpts, sentinelId)
}

// SentinelLinkRequestsOf is a free data retrieval call binding the contract method 0x05c4a7cd.
//
// Solidity: function sentinelLinkRequestsOf(address sentinel, uint256 offset, uint256 limit) view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesCaller) SentinelLinkRequestsOf(opts *bind.CallOpts, sentinel common.Address, offset *big.Int, limit *big.Int) ([]IClueSentinelSentinelLinkRequest, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "sentinelLinkRequestsOf", sentinel, offset, limit)

	if err != nil {
		return *new([]IClueSentinelSentinelLinkRequest), err
	}

	out0 := *abi.ConvertType(out[0], new([]IClueSentinelSentinelLinkRequest)).(*[]IClueSentinelSentinelLinkRequest)

	return out0, err

}

// SentinelLinkRequestsOf is a free data retrieval call binding the contract method 0x05c4a7cd.
//
// Solidity: function sentinelLinkRequestsOf(address sentinel, uint256 offset, uint256 limit) view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesSession) SentinelLinkRequestsOf(sentinel common.Address, offset *big.Int, limit *big.Int) ([]IClueSentinelSentinelLinkRequest, error) {
	return _ClueEntities.Contract.SentinelLinkRequestsOf(&_ClueEntities.CallOpts, sentinel, offset, limit)
}

// SentinelLinkRequestsOf is a free data retrieval call binding the contract method 0x05c4a7cd.
//
// Solidity: function sentinelLinkRequestsOf(address sentinel, uint256 offset, uint256 limit) view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesCallerSession) SentinelLinkRequestsOf(sentinel common.Address, offset *big.Int, limit *big.Int) ([]IClueSentinelSentinelLinkRequest, error) {
	return _ClueEntities.Contract.SentinelLinkRequestsOf(&_ClueEntities.CallOpts, sentinel, offset, limit)
}

// SentinelLinkRequestsOf0 is a free data retrieval call binding the contract method 0xaedeb0a3.
//
// Solidity: function sentinelLinkRequestsOf(address sentinel) view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesCaller) SentinelLinkRequestsOf0(opts *bind.CallOpts, sentinel common.Address) ([]IClueSentinelSentinelLinkRequest, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "sentinelLinkRequestsOf0", sentinel)

	if err != nil {
		return *new([]IClueSentinelSentinelLinkRequest), err
	}

	out0 := *abi.ConvertType(out[0], new([]IClueSentinelSentinelLinkRequest)).(*[]IClueSentinelSentinelLinkRequest)

	return out0, err

}

// SentinelLinkRequestsOf0 is a free data retrieval call binding the contract method 0xaedeb0a3.
//
// Solidity: function sentinelLinkRequestsOf(address sentinel) view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesSession) SentinelLinkRequestsOf0(sentinel common.Address) ([]IClueSentinelSentinelLinkRequest, error) {
	return _ClueEntities.Contract.SentinelLinkRequestsOf0(&_ClueEntities.CallOpts, sentinel)
}

// SentinelLinkRequestsOf0 is a free data retrieval call binding the contract method 0xaedeb0a3.
//
// Solidity: function sentinelLinkRequestsOf(address sentinel) view returns((uint32,uint256,uint256,uint8,address,string)[])
func (_ClueEntities *ClueEntitiesCallerSession) SentinelLinkRequestsOf0(sentinel common.Address) ([]IClueSentinelSentinelLinkRequest, error) {
	return _ClueEntities.Contract.SentinelLinkRequestsOf0(&_ClueEntities.CallOpts, sentinel)
}

// SentinelOf is a free data retrieval call binding the contract method 0x61ae4aac.
//
// Solidity: function sentinelOf(uint256 sentinelId) view returns((uint256,string,string,address,bytes32,bytes32,uint8))
func (_ClueEntities *ClueEntitiesCaller) SentinelOf(opts *bind.CallOpts, sentinelId *big.Int) (IClueSentinelSentinel, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "sentinelOf", sentinelId)

	if err != nil {
		return *new(IClueSentinelSentinel), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueSentinelSentinel)).(*IClueSentinelSentinel)

	return out0, err

}

// SentinelOf is a free data retrieval call binding the contract method 0x61ae4aac.
//
// Solidity: function sentinelOf(uint256 sentinelId) view returns((uint256,string,string,address,bytes32,bytes32,uint8))
func (_ClueEntities *ClueEntitiesSession) SentinelOf(sentinelId *big.Int) (IClueSentinelSentinel, error) {
	return _ClueEntities.Contract.SentinelOf(&_ClueEntities.CallOpts, sentinelId)
}

// SentinelOf is a free data retrieval call binding the contract method 0x61ae4aac.
//
// Solidity: function sentinelOf(uint256 sentinelId) view returns((uint256,string,string,address,bytes32,bytes32,uint8))
func (_ClueEntities *ClueEntitiesCallerSession) SentinelOf(sentinelId *big.Int) (IClueSentinelSentinel, error) {
	return _ClueEntities.Contract.SentinelOf(&_ClueEntities.CallOpts, sentinelId)
}

// SignerExists is a free data retrieval call binding the contract method 0x5b37f2e7.
//
// Solidity: function signerExists(uint256 orgId, bytes32 signer) view returns(uint8)
func (_ClueEntities *ClueEntitiesCaller) SignerExists(opts *bind.CallOpts, orgId *big.Int, signer [32]byte) (uint8, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "signerExists", orgId, signer)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// SignerExists is a free data retrieval call binding the contract method 0x5b37f2e7.
//
// Solidity: function signerExists(uint256 orgId, bytes32 signer) view returns(uint8)
func (_ClueEntities *ClueEntitiesSession) SignerExists(orgId *big.Int, signer [32]byte) (uint8, error) {
	return _ClueEntities.Contract.SignerExists(&_ClueEntities.CallOpts, orgId, signer)
}

// SignerExists is a free data retrieval call binding the contract method 0x5b37f2e7.
//
// Solidity: function signerExists(uint256 orgId, bytes32 signer) view returns(uint8)
func (_ClueEntities *ClueEntitiesCallerSession) SignerExists(orgId *big.Int, signer [32]byte) (uint8, error) {
	return _ClueEntities.Contract.SignerExists(&_ClueEntities.CallOpts, orgId, signer)
}

// SignersOf is a free data retrieval call binding the contract method 0xa134af6d.
//
// Solidity: function signersOf(uint256 orgId) view returns(bytes32[])
func (_ClueEntities *ClueEntitiesCaller) SignersOf(opts *bind.CallOpts, orgId *big.Int) ([][32]byte, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "signersOf", orgId)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// SignersOf is a free data retrieval call binding the contract method 0xa134af6d.
//
// Solidity: function signersOf(uint256 orgId) view returns(bytes32[])
func (_ClueEntities *ClueEntitiesSession) SignersOf(orgId *big.Int) ([][32]byte, error) {
	return _ClueEntities.Contract.SignersOf(&_ClueEntities.CallOpts, orgId)
}

// SignersOf is a free data retrieval call binding the contract method 0xa134af6d.
//
// Solidity: function signersOf(uint256 orgId) view returns(bytes32[])
func (_ClueEntities *ClueEntitiesCallerSession) SignersOf(orgId *big.Int) ([][32]byte, error) {
	return _ClueEntities.Contract.SignersOf(&_ClueEntities.CallOpts, orgId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueEntities *ClueEntitiesCaller) SupportsInterface(opts *bind.CallOpts, id [4]byte) (bool, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "supportsInterface", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueEntities *ClueEntitiesSession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueEntities.Contract.SupportsInterface(&_ClueEntities.CallOpts, id)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueEntities *ClueEntitiesCallerSession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueEntities.Contract.SupportsInterface(&_ClueEntities.CallOpts, id)
}

// TotalOrganisation is a free data retrieval call binding the contract method 0xf7295169.
//
// Solidity: function totalOrganisation() view returns(uint248)
func (_ClueEntities *ClueEntitiesCaller) TotalOrganisation(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "totalOrganisation")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalOrganisation is a free data retrieval call binding the contract method 0xf7295169.
//
// Solidity: function totalOrganisation() view returns(uint248)
func (_ClueEntities *ClueEntitiesSession) TotalOrganisation() (*big.Int, error) {
	return _ClueEntities.Contract.TotalOrganisation(&_ClueEntities.CallOpts)
}

// TotalOrganisation is a free data retrieval call binding the contract method 0xf7295169.
//
// Solidity: function totalOrganisation() view returns(uint248)
func (_ClueEntities *ClueEntitiesCallerSession) TotalOrganisation() (*big.Int, error) {
	return _ClueEntities.Contract.TotalOrganisation(&_ClueEntities.CallOpts)
}

// TotalSentinel is a free data retrieval call binding the contract method 0xead8e851.
//
// Solidity: function totalSentinel() view returns(uint256)
func (_ClueEntities *ClueEntitiesCaller) TotalSentinel(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "totalSentinel")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSentinel is a free data retrieval call binding the contract method 0xead8e851.
//
// Solidity: function totalSentinel() view returns(uint256)
func (_ClueEntities *ClueEntitiesSession) TotalSentinel() (*big.Int, error) {
	return _ClueEntities.Contract.TotalSentinel(&_ClueEntities.CallOpts)
}

// TotalSentinel is a free data retrieval call binding the contract method 0xead8e851.
//
// Solidity: function totalSentinel() view returns(uint256)
func (_ClueEntities *ClueEntitiesCallerSession) TotalSentinel() (*big.Int, error) {
	return _ClueEntities.Contract.TotalSentinel(&_ClueEntities.CallOpts)
}

// AcceptDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xcefc1429.
//
// Solidity: function acceptDefaultAdminTransfer() returns()
func (_ClueEntities *ClueEntitiesTransactor) AcceptDefaultAdminTransfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "acceptDefaultAdminTransfer")
}

// AcceptDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xcefc1429.
//
// Solidity: function acceptDefaultAdminTransfer() returns()
func (_ClueEntities *ClueEntitiesSession) AcceptDefaultAdminTransfer() (*types.Transaction, error) {
	return _ClueEntities.Contract.AcceptDefaultAdminTransfer(&_ClueEntities.TransactOpts)
}

// AcceptDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xcefc1429.
//
// Solidity: function acceptDefaultAdminTransfer() returns()
func (_ClueEntities *ClueEntitiesTransactorSession) AcceptDefaultAdminTransfer() (*types.Transaction, error) {
	return _ClueEntities.Contract.AcceptDefaultAdminTransfer(&_ClueEntities.TransactOpts)
}

// AcceptSentinelLink is a paid mutator transaction binding the contract method 0x17d9f9da.
//
// Solidity: function acceptSentinelLink(uint32 code) returns()
func (_ClueEntities *ClueEntitiesTransactor) AcceptSentinelLink(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "acceptSentinelLink", code)
}

// AcceptSentinelLink is a paid mutator transaction binding the contract method 0x17d9f9da.
//
// Solidity: function acceptSentinelLink(uint32 code) returns()
func (_ClueEntities *ClueEntitiesSession) AcceptSentinelLink(code uint32) (*types.Transaction, error) {
	return _ClueEntities.Contract.AcceptSentinelLink(&_ClueEntities.TransactOpts, code)
}

// AcceptSentinelLink is a paid mutator transaction binding the contract method 0x17d9f9da.
//
// Solidity: function acceptSentinelLink(uint32 code) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) AcceptSentinelLink(code uint32) (*types.Transaction, error) {
	return _ClueEntities.Contract.AcceptSentinelLink(&_ClueEntities.TransactOpts, code)
}

// AddSigner is a paid mutator transaction binding the contract method 0xd94249e8.
//
// Solidity: function addSigner(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesTransactor) AddSigner(opts *bind.TransactOpts, orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "addSigner", orgId, signer)
}

// AddSigner is a paid mutator transaction binding the contract method 0xd94249e8.
//
// Solidity: function addSigner(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesSession) AddSigner(orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.AddSigner(&_ClueEntities.TransactOpts, orgId, signer)
}

// AddSigner is a paid mutator transaction binding the contract method 0xd94249e8.
//
// Solidity: function addSigner(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) AddSigner(orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.AddSigner(&_ClueEntities.TransactOpts, orgId, signer)
}

// ArchiveOrganisation is a paid mutator transaction binding the contract method 0x05cb5488.
//
// Solidity: function archiveOrganisation(uint256 orgId) returns()
func (_ClueEntities *ClueEntitiesTransactor) ArchiveOrganisation(opts *bind.TransactOpts, orgId *big.Int) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "archiveOrganisation", orgId)
}

// ArchiveOrganisation is a paid mutator transaction binding the contract method 0x05cb5488.
//
// Solidity: function archiveOrganisation(uint256 orgId) returns()
func (_ClueEntities *ClueEntitiesSession) ArchiveOrganisation(orgId *big.Int) (*types.Transaction, error) {
	return _ClueEntities.Contract.ArchiveOrganisation(&_ClueEntities.TransactOpts, orgId)
}

// ArchiveOrganisation is a paid mutator transaction binding the contract method 0x05cb5488.
//
// Solidity: function archiveOrganisation(uint256 orgId) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) ArchiveOrganisation(orgId *big.Int) (*types.Transaction, error) {
	return _ClueEntities.Contract.ArchiveOrganisation(&_ClueEntities.TransactOpts, orgId)
}

// BeginDefaultAdminTransfer is a paid mutator transaction binding the contract method 0x634e93da.
//
// Solidity: function beginDefaultAdminTransfer(address newAdmin) returns()
func (_ClueEntities *ClueEntitiesTransactor) BeginDefaultAdminTransfer(opts *bind.TransactOpts, newAdmin common.Address) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "beginDefaultAdminTransfer", newAdmin)
}

// BeginDefaultAdminTransfer is a paid mutator transaction binding the contract method 0x634e93da.
//
// Solidity: function beginDefaultAdminTransfer(address newAdmin) returns()
func (_ClueEntities *ClueEntitiesSession) BeginDefaultAdminTransfer(newAdmin common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.BeginDefaultAdminTransfer(&_ClueEntities.TransactOpts, newAdmin)
}

// BeginDefaultAdminTransfer is a paid mutator transaction binding the contract method 0x634e93da.
//
// Solidity: function beginDefaultAdminTransfer(address newAdmin) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) BeginDefaultAdminTransfer(newAdmin common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.BeginDefaultAdminTransfer(&_ClueEntities.TransactOpts, newAdmin)
}

// CancelDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xd602b9fd.
//
// Solidity: function cancelDefaultAdminTransfer() returns()
func (_ClueEntities *ClueEntitiesTransactor) CancelDefaultAdminTransfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "cancelDefaultAdminTransfer")
}

// CancelDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xd602b9fd.
//
// Solidity: function cancelDefaultAdminTransfer() returns()
func (_ClueEntities *ClueEntitiesSession) CancelDefaultAdminTransfer() (*types.Transaction, error) {
	return _ClueEntities.Contract.CancelDefaultAdminTransfer(&_ClueEntities.TransactOpts)
}

// CancelDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xd602b9fd.
//
// Solidity: function cancelDefaultAdminTransfer() returns()
func (_ClueEntities *ClueEntitiesTransactorSession) CancelDefaultAdminTransfer() (*types.Transaction, error) {
	return _ClueEntities.Contract.CancelDefaultAdminTransfer(&_ClueEntities.TransactOpts)
}

// ChangeDefaultAdminDelay is a paid mutator transaction binding the contract method 0x649a5ec7.
//
// Solidity: function changeDefaultAdminDelay(uint48 newDelay) returns()
func (_ClueEntities *ClueEntitiesTransactor) ChangeDefaultAdminDelay(opts *bind.TransactOpts, newDelay *big.Int) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "changeDefaultAdminDelay", newDelay)
}

// ChangeDefaultAdminDelay is a paid mutator transaction binding the contract method 0x649a5ec7.
//
// Solidity: function changeDefaultAdminDelay(uint48 newDelay) returns()
func (_ClueEntities *ClueEntitiesSession) ChangeDefaultAdminDelay(newDelay *big.Int) (*types.Transaction, error) {
	return _ClueEntities.Contract.ChangeDefaultAdminDelay(&_ClueEntities.TransactOpts, newDelay)
}

// ChangeDefaultAdminDelay is a paid mutator transaction binding the contract method 0x649a5ec7.
//
// Solidity: function changeDefaultAdminDelay(uint48 newDelay) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) ChangeDefaultAdminDelay(newDelay *big.Int) (*types.Transaction, error) {
	return _ClueEntities.Contract.ChangeDefaultAdminDelay(&_ClueEntities.TransactOpts, newDelay)
}

// ClearCodeSentinelLinks is a paid mutator transaction binding the contract method 0x32e7ecde.
//
// Solidity: function clearCodeSentinelLinks(uint32 code) returns()
func (_ClueEntities *ClueEntitiesTransactor) ClearCodeSentinelLinks(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "clearCodeSentinelLinks", code)
}

// ClearCodeSentinelLinks is a paid mutator transaction binding the contract method 0x32e7ecde.
//
// Solidity: function clearCodeSentinelLinks(uint32 code) returns()
func (_ClueEntities *ClueEntitiesSession) ClearCodeSentinelLinks(code uint32) (*types.Transaction, error) {
	return _ClueEntities.Contract.ClearCodeSentinelLinks(&_ClueEntities.TransactOpts, code)
}

// ClearCodeSentinelLinks is a paid mutator transaction binding the contract method 0x32e7ecde.
//
// Solidity: function clearCodeSentinelLinks(uint32 code) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) ClearCodeSentinelLinks(code uint32) (*types.Transaction, error) {
	return _ClueEntities.Contract.ClearCodeSentinelLinks(&_ClueEntities.TransactOpts, code)
}

// CreateOrganisation is a paid mutator transaction binding the contract method 0x76738910.
//
// Solidity: function createOrganisation(string name, string website, bytes32 emailHash, bytes32 signer) returns(uint256 orgId)
func (_ClueEntities *ClueEntitiesTransactor) CreateOrganisation(opts *bind.TransactOpts, name string, website string, emailHash [32]byte, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "createOrganisation", name, website, emailHash, signer)
}

// CreateOrganisation is a paid mutator transaction binding the contract method 0x76738910.
//
// Solidity: function createOrganisation(string name, string website, bytes32 emailHash, bytes32 signer) returns(uint256 orgId)
func (_ClueEntities *ClueEntitiesSession) CreateOrganisation(name string, website string, emailHash [32]byte, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.CreateOrganisation(&_ClueEntities.TransactOpts, name, website, emailHash, signer)
}

// CreateOrganisation is a paid mutator transaction binding the contract method 0x76738910.
//
// Solidity: function createOrganisation(string name, string website, bytes32 emailHash, bytes32 signer) returns(uint256 orgId)
func (_ClueEntities *ClueEntitiesTransactorSession) CreateOrganisation(name string, website string, emailHash [32]byte, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.CreateOrganisation(&_ClueEntities.TransactOpts, name, website, emailHash, signer)
}

// DeleteSentinelLinkRequest is a paid mutator transaction binding the contract method 0xc36eac18.
//
// Solidity: function deleteSentinelLinkRequest(uint32 code) returns()
func (_ClueEntities *ClueEntitiesTransactor) DeleteSentinelLinkRequest(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "deleteSentinelLinkRequest", code)
}

// DeleteSentinelLinkRequest is a paid mutator transaction binding the contract method 0xc36eac18.
//
// Solidity: function deleteSentinelLinkRequest(uint32 code) returns()
func (_ClueEntities *ClueEntitiesSession) DeleteSentinelLinkRequest(code uint32) (*types.Transaction, error) {
	return _ClueEntities.Contract.DeleteSentinelLinkRequest(&_ClueEntities.TransactOpts, code)
}

// DeleteSentinelLinkRequest is a paid mutator transaction binding the contract method 0xc36eac18.
//
// Solidity: function deleteSentinelLinkRequest(uint32 code) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) DeleteSentinelLinkRequest(code uint32) (*types.Transaction, error) {
	return _ClueEntities.Contract.DeleteSentinelLinkRequest(&_ClueEntities.TransactOpts, code)
}

// GrantOrgRole is a paid mutator transaction binding the contract method 0x19eb78c2.
//
// Solidity: function grantOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesTransactor) GrantOrgRole(opts *bind.TransactOpts, orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "grantOrgRole", orgId, role, account)
}

// GrantOrgRole is a paid mutator transaction binding the contract method 0x19eb78c2.
//
// Solidity: function grantOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesSession) GrantOrgRole(orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.GrantOrgRole(&_ClueEntities.TransactOpts, orgId, role, account)
}

// GrantOrgRole is a paid mutator transaction binding the contract method 0x19eb78c2.
//
// Solidity: function grantOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) GrantOrgRole(orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.GrantOrgRole(&_ClueEntities.TransactOpts, orgId, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.GrantRole(&_ClueEntities.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.GrantRole(&_ClueEntities.TransactOpts, role, account)
}

// LockOrgRole is a paid mutator transaction binding the contract method 0x66656220.
//
// Solidity: function lockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueEntities *ClueEntitiesTransactor) LockOrgRole(opts *bind.TransactOpts, orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "lockOrgRole", orgId, role)
}

// LockOrgRole is a paid mutator transaction binding the contract method 0x66656220.
//
// Solidity: function lockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueEntities *ClueEntitiesSession) LockOrgRole(orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.LockOrgRole(&_ClueEntities.TransactOpts, orgId, role)
}

// LockOrgRole is a paid mutator transaction binding the contract method 0x66656220.
//
// Solidity: function lockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) LockOrgRole(orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.LockOrgRole(&_ClueEntities.TransactOpts, orgId, role)
}

// MarkSignerBreached is a paid mutator transaction binding the contract method 0x7ad4de25.
//
// Solidity: function markSignerBreached(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesTransactor) MarkSignerBreached(opts *bind.TransactOpts, orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "markSignerBreached", orgId, signer)
}

// MarkSignerBreached is a paid mutator transaction binding the contract method 0x7ad4de25.
//
// Solidity: function markSignerBreached(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesSession) MarkSignerBreached(orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.MarkSignerBreached(&_ClueEntities.TransactOpts, orgId, signer)
}

// MarkSignerBreached is a paid mutator transaction binding the contract method 0x7ad4de25.
//
// Solidity: function markSignerBreached(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) MarkSignerBreached(orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.MarkSignerBreached(&_ClueEntities.TransactOpts, orgId, signer)
}

// RegisterSentinel is a paid mutator transaction binding the contract method 0x07a476f4.
//
// Solidity: function registerSentinel(string name, string description, uint8 kind, bytes32 signer, bytes32 emailHash, address account) returns(uint256 sentinelId)
func (_ClueEntities *ClueEntitiesTransactor) RegisterSentinel(opts *bind.TransactOpts, name string, description string, kind uint8, signer [32]byte, emailHash [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "registerSentinel", name, description, kind, signer, emailHash, account)
}

// RegisterSentinel is a paid mutator transaction binding the contract method 0x07a476f4.
//
// Solidity: function registerSentinel(string name, string description, uint8 kind, bytes32 signer, bytes32 emailHash, address account) returns(uint256 sentinelId)
func (_ClueEntities *ClueEntitiesSession) RegisterSentinel(name string, description string, kind uint8, signer [32]byte, emailHash [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.RegisterSentinel(&_ClueEntities.TransactOpts, name, description, kind, signer, emailHash, account)
}

// RegisterSentinel is a paid mutator transaction binding the contract method 0x07a476f4.
//
// Solidity: function registerSentinel(string name, string description, uint8 kind, bytes32 signer, bytes32 emailHash, address account) returns(uint256 sentinelId)
func (_ClueEntities *ClueEntitiesTransactorSession) RegisterSentinel(name string, description string, kind uint8, signer [32]byte, emailHash [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.RegisterSentinel(&_ClueEntities.TransactOpts, name, description, kind, signer, emailHash, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.RenounceRole(&_ClueEntities.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.RenounceRole(&_ClueEntities.TransactOpts, role, account)
}

// RequestSentinelLink is a paid mutator transaction binding the contract method 0x28c291ad.
//
// Solidity: function requestSentinelLink(uint32 code, uint256 orgId, address sentinel, uint8 kind, string message) returns()
func (_ClueEntities *ClueEntitiesTransactor) RequestSentinelLink(opts *bind.TransactOpts, code uint32, orgId *big.Int, sentinel common.Address, kind uint8, message string) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "requestSentinelLink", code, orgId, sentinel, kind, message)
}

// RequestSentinelLink is a paid mutator transaction binding the contract method 0x28c291ad.
//
// Solidity: function requestSentinelLink(uint32 code, uint256 orgId, address sentinel, uint8 kind, string message) returns()
func (_ClueEntities *ClueEntitiesSession) RequestSentinelLink(code uint32, orgId *big.Int, sentinel common.Address, kind uint8, message string) (*types.Transaction, error) {
	return _ClueEntities.Contract.RequestSentinelLink(&_ClueEntities.TransactOpts, code, orgId, sentinel, kind, message)
}

// RequestSentinelLink is a paid mutator transaction binding the contract method 0x28c291ad.
//
// Solidity: function requestSentinelLink(uint32 code, uint256 orgId, address sentinel, uint8 kind, string message) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) RequestSentinelLink(code uint32, orgId *big.Int, sentinel common.Address, kind uint8, message string) (*types.Transaction, error) {
	return _ClueEntities.Contract.RequestSentinelLink(&_ClueEntities.TransactOpts, code, orgId, sentinel, kind, message)
}

// ResolveSentinel is a paid mutator transaction binding the contract method 0x5a70b23e.
//
// Solidity: function resolveSentinel(uint256 sentinelId) returns()
func (_ClueEntities *ClueEntitiesTransactor) ResolveSentinel(opts *bind.TransactOpts, sentinelId *big.Int) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "resolveSentinel", sentinelId)
}

// ResolveSentinel is a paid mutator transaction binding the contract method 0x5a70b23e.
//
// Solidity: function resolveSentinel(uint256 sentinelId) returns()
func (_ClueEntities *ClueEntitiesSession) ResolveSentinel(sentinelId *big.Int) (*types.Transaction, error) {
	return _ClueEntities.Contract.ResolveSentinel(&_ClueEntities.TransactOpts, sentinelId)
}

// ResolveSentinel is a paid mutator transaction binding the contract method 0x5a70b23e.
//
// Solidity: function resolveSentinel(uint256 sentinelId) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) ResolveSentinel(sentinelId *big.Int) (*types.Transaction, error) {
	return _ClueEntities.Contract.ResolveSentinel(&_ClueEntities.TransactOpts, sentinelId)
}

// RevokeOrgRole is a paid mutator transaction binding the contract method 0x91d2232c.
//
// Solidity: function revokeOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesTransactor) RevokeOrgRole(opts *bind.TransactOpts, orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "revokeOrgRole", orgId, role, account)
}

// RevokeOrgRole is a paid mutator transaction binding the contract method 0x91d2232c.
//
// Solidity: function revokeOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesSession) RevokeOrgRole(orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.RevokeOrgRole(&_ClueEntities.TransactOpts, orgId, role, account)
}

// RevokeOrgRole is a paid mutator transaction binding the contract method 0x91d2232c.
//
// Solidity: function revokeOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) RevokeOrgRole(orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.RevokeOrgRole(&_ClueEntities.TransactOpts, orgId, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.RevokeRole(&_ClueEntities.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.RevokeRole(&_ClueEntities.TransactOpts, role, account)
}

// RollbackDefaultAdminDelay is a paid mutator transaction binding the contract method 0x0aa6220b.
//
// Solidity: function rollbackDefaultAdminDelay() returns()
func (_ClueEntities *ClueEntitiesTransactor) RollbackDefaultAdminDelay(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "rollbackDefaultAdminDelay")
}

// RollbackDefaultAdminDelay is a paid mutator transaction binding the contract method 0x0aa6220b.
//
// Solidity: function rollbackDefaultAdminDelay() returns()
func (_ClueEntities *ClueEntitiesSession) RollbackDefaultAdminDelay() (*types.Transaction, error) {
	return _ClueEntities.Contract.RollbackDefaultAdminDelay(&_ClueEntities.TransactOpts)
}

// RollbackDefaultAdminDelay is a paid mutator transaction binding the contract method 0x0aa6220b.
//
// Solidity: function rollbackDefaultAdminDelay() returns()
func (_ClueEntities *ClueEntitiesTransactorSession) RollbackDefaultAdminDelay() (*types.Transaction, error) {
	return _ClueEntities.Contract.RollbackDefaultAdminDelay(&_ClueEntities.TransactOpts)
}

// SetOrgRoleAdmin is a paid mutator transaction binding the contract method 0x4212ed55.
//
// Solidity: function setOrgRoleAdmin(uint256 orgId, bytes32 role, bytes32 adminRole) returns()
func (_ClueEntities *ClueEntitiesTransactor) SetOrgRoleAdmin(opts *bind.TransactOpts, orgId *big.Int, role [32]byte, adminRole [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "setOrgRoleAdmin", orgId, role, adminRole)
}

// SetOrgRoleAdmin is a paid mutator transaction binding the contract method 0x4212ed55.
//
// Solidity: function setOrgRoleAdmin(uint256 orgId, bytes32 role, bytes32 adminRole) returns()
func (_ClueEntities *ClueEntitiesSession) SetOrgRoleAdmin(orgId *big.Int, role [32]byte, adminRole [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.SetOrgRoleAdmin(&_ClueEntities.TransactOpts, orgId, role, adminRole)
}

// SetOrgRoleAdmin is a paid mutator transaction binding the contract method 0x4212ed55.
//
// Solidity: function setOrgRoleAdmin(uint256 orgId, bytes32 role, bytes32 adminRole) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) SetOrgRoleAdmin(orgId *big.Int, role [32]byte, adminRole [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.SetOrgRoleAdmin(&_ClueEntities.TransactOpts, orgId, role, adminRole)
}

// SetOrganisationStatus is a paid mutator transaction binding the contract method 0x1266fbae.
//
// Solidity: function setOrganisationStatus(uint256 orgId, uint8 newStatus) returns()
func (_ClueEntities *ClueEntitiesTransactor) SetOrganisationStatus(opts *bind.TransactOpts, orgId *big.Int, newStatus uint8) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "setOrganisationStatus", orgId, newStatus)
}

// SetOrganisationStatus is a paid mutator transaction binding the contract method 0x1266fbae.
//
// Solidity: function setOrganisationStatus(uint256 orgId, uint8 newStatus) returns()
func (_ClueEntities *ClueEntitiesSession) SetOrganisationStatus(orgId *big.Int, newStatus uint8) (*types.Transaction, error) {
	return _ClueEntities.Contract.SetOrganisationStatus(&_ClueEntities.TransactOpts, orgId, newStatus)
}

// SetOrganisationStatus is a paid mutator transaction binding the contract method 0x1266fbae.
//
// Solidity: function setOrganisationStatus(uint256 orgId, uint8 newStatus) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) SetOrganisationStatus(orgId *big.Int, newStatus uint8) (*types.Transaction, error) {
	return _ClueEntities.Contract.SetOrganisationStatus(&_ClueEntities.TransactOpts, orgId, newStatus)
}

// SetOrganisationVerificationFlag is a paid mutator transaction binding the contract method 0x48475928.
//
// Solidity: function setOrganisationVerificationFlag(uint256 orgId, uint32 flag) returns()
func (_ClueEntities *ClueEntitiesTransactor) SetOrganisationVerificationFlag(opts *bind.TransactOpts, orgId *big.Int, flag uint32) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "setOrganisationVerificationFlag", orgId, flag)
}

// SetOrganisationVerificationFlag is a paid mutator transaction binding the contract method 0x48475928.
//
// Solidity: function setOrganisationVerificationFlag(uint256 orgId, uint32 flag) returns()
func (_ClueEntities *ClueEntitiesSession) SetOrganisationVerificationFlag(orgId *big.Int, flag uint32) (*types.Transaction, error) {
	return _ClueEntities.Contract.SetOrganisationVerificationFlag(&_ClueEntities.TransactOpts, orgId, flag)
}

// SetOrganisationVerificationFlag is a paid mutator transaction binding the contract method 0x48475928.
//
// Solidity: function setOrganisationVerificationFlag(uint256 orgId, uint32 flag) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) SetOrganisationVerificationFlag(orgId *big.Int, flag uint32) (*types.Transaction, error) {
	return _ClueEntities.Contract.SetOrganisationVerificationFlag(&_ClueEntities.TransactOpts, orgId, flag)
}

// SetSentinelActive is a paid mutator transaction binding the contract method 0xc4470857.
//
// Solidity: function setSentinelActive(uint256 sentinelId, bool active) returns()
func (_ClueEntities *ClueEntitiesTransactor) SetSentinelActive(opts *bind.TransactOpts, sentinelId *big.Int, active bool) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "setSentinelActive", sentinelId, active)
}

// SetSentinelActive is a paid mutator transaction binding the contract method 0xc4470857.
//
// Solidity: function setSentinelActive(uint256 sentinelId, bool active) returns()
func (_ClueEntities *ClueEntitiesSession) SetSentinelActive(sentinelId *big.Int, active bool) (*types.Transaction, error) {
	return _ClueEntities.Contract.SetSentinelActive(&_ClueEntities.TransactOpts, sentinelId, active)
}

// SetSentinelActive is a paid mutator transaction binding the contract method 0xc4470857.
//
// Solidity: function setSentinelActive(uint256 sentinelId, bool active) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) SetSentinelActive(sentinelId *big.Int, active bool) (*types.Transaction, error) {
	return _ClueEntities.Contract.SetSentinelActive(&_ClueEntities.TransactOpts, sentinelId, active)
}

// SetSentinelSigner is a paid mutator transaction binding the contract method 0x52cd1846.
//
// Solidity: function setSentinelSigner(uint256 sentinelId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesTransactor) SetSentinelSigner(opts *bind.TransactOpts, sentinelId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "setSentinelSigner", sentinelId, signer)
}

// SetSentinelSigner is a paid mutator transaction binding the contract method 0x52cd1846.
//
// Solidity: function setSentinelSigner(uint256 sentinelId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesSession) SetSentinelSigner(sentinelId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.SetSentinelSigner(&_ClueEntities.TransactOpts, sentinelId, signer)
}

// SetSentinelSigner is a paid mutator transaction binding the contract method 0x52cd1846.
//
// Solidity: function setSentinelSigner(uint256 sentinelId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) SetSentinelSigner(sentinelId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.SetSentinelSigner(&_ClueEntities.TransactOpts, sentinelId, signer)
}

// TransferAuthorizer is a paid mutator transaction binding the contract method 0x0fae7548.
//
// Solidity: function transferAuthorizer(address newAuthorizer) returns()
func (_ClueEntities *ClueEntitiesTransactor) TransferAuthorizer(opts *bind.TransactOpts, newAuthorizer common.Address) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "transferAuthorizer", newAuthorizer)
}

// TransferAuthorizer is a paid mutator transaction binding the contract method 0x0fae7548.
//
// Solidity: function transferAuthorizer(address newAuthorizer) returns()
func (_ClueEntities *ClueEntitiesSession) TransferAuthorizer(newAuthorizer common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.TransferAuthorizer(&_ClueEntities.TransactOpts, newAuthorizer)
}

// TransferAuthorizer is a paid mutator transaction binding the contract method 0x0fae7548.
//
// Solidity: function transferAuthorizer(address newAuthorizer) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) TransferAuthorizer(newAuthorizer common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.TransferAuthorizer(&_ClueEntities.TransactOpts, newAuthorizer)
}

// TransferSentinelAccount is a paid mutator transaction binding the contract method 0xe0b79e09.
//
// Solidity: function transferSentinelAccount(uint256 sentinelId, address newAccount) returns()
func (_ClueEntities *ClueEntitiesTransactor) TransferSentinelAccount(opts *bind.TransactOpts, sentinelId *big.Int, newAccount common.Address) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "transferSentinelAccount", sentinelId, newAccount)
}

// TransferSentinelAccount is a paid mutator transaction binding the contract method 0xe0b79e09.
//
// Solidity: function transferSentinelAccount(uint256 sentinelId, address newAccount) returns()
func (_ClueEntities *ClueEntitiesSession) TransferSentinelAccount(sentinelId *big.Int, newAccount common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.TransferSentinelAccount(&_ClueEntities.TransactOpts, sentinelId, newAccount)
}

// TransferSentinelAccount is a paid mutator transaction binding the contract method 0xe0b79e09.
//
// Solidity: function transferSentinelAccount(uint256 sentinelId, address newAccount) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) TransferSentinelAccount(sentinelId *big.Int, newAccount common.Address) (*types.Transaction, error) {
	return _ClueEntities.Contract.TransferSentinelAccount(&_ClueEntities.TransactOpts, sentinelId, newAccount)
}

// UnlinkSentinel is a paid mutator transaction binding the contract method 0xcb64a0a9.
//
// Solidity: function unlinkSentinel(uint32 code, uint256 sentinelId) returns()
func (_ClueEntities *ClueEntitiesTransactor) UnlinkSentinel(opts *bind.TransactOpts, code uint32, sentinelId *big.Int) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "unlinkSentinel", code, sentinelId)
}

// UnlinkSentinel is a paid mutator transaction binding the contract method 0xcb64a0a9.
//
// Solidity: function unlinkSentinel(uint32 code, uint256 sentinelId) returns()
func (_ClueEntities *ClueEntitiesSession) UnlinkSentinel(code uint32, sentinelId *big.Int) (*types.Transaction, error) {
	return _ClueEntities.Contract.UnlinkSentinel(&_ClueEntities.TransactOpts, code, sentinelId)
}

// UnlinkSentinel is a paid mutator transaction binding the contract method 0xcb64a0a9.
//
// Solidity: function unlinkSentinel(uint32 code, uint256 sentinelId) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) UnlinkSentinel(code uint32, sentinelId *big.Int) (*types.Transaction, error) {
	return _ClueEntities.Contract.UnlinkSentinel(&_ClueEntities.TransactOpts, code, sentinelId)
}

// UnlockOrgRole is a paid mutator transaction binding the contract method 0x8406e8d2.
//
// Solidity: function unlockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueEntities *ClueEntitiesTransactor) UnlockOrgRole(opts *bind.TransactOpts, orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "unlockOrgRole", orgId, role)
}

// UnlockOrgRole is a paid mutator transaction binding the contract method 0x8406e8d2.
//
// Solidity: function unlockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueEntities *ClueEntitiesSession) UnlockOrgRole(orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.UnlockOrgRole(&_ClueEntities.TransactOpts, orgId, role)
}

// UnlockOrgRole is a paid mutator transaction binding the contract method 0x8406e8d2.
//
// Solidity: function unlockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) UnlockOrgRole(orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.UnlockOrgRole(&_ClueEntities.TransactOpts, orgId, role)
}

// UpdateOrganisation is a paid mutator transaction binding the contract method 0x11d66e53.
//
// Solidity: function updateOrganisation(uint256 orgId, string name, string website, bytes32 emailHash) returns()
func (_ClueEntities *ClueEntitiesTransactor) UpdateOrganisation(opts *bind.TransactOpts, orgId *big.Int, name string, website string, emailHash [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "updateOrganisation", orgId, name, website, emailHash)
}

// UpdateOrganisation is a paid mutator transaction binding the contract method 0x11d66e53.
//
// Solidity: function updateOrganisation(uint256 orgId, string name, string website, bytes32 emailHash) returns()
func (_ClueEntities *ClueEntitiesSession) UpdateOrganisation(orgId *big.Int, name string, website string, emailHash [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.UpdateOrganisation(&_ClueEntities.TransactOpts, orgId, name, website, emailHash)
}

// UpdateOrganisation is a paid mutator transaction binding the contract method 0x11d66e53.
//
// Solidity: function updateOrganisation(uint256 orgId, string name, string website, bytes32 emailHash) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) UpdateOrganisation(orgId *big.Int, name string, website string, emailHash [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.UpdateOrganisation(&_ClueEntities.TransactOpts, orgId, name, website, emailHash)
}

// UpdateSentinel is a paid mutator transaction binding the contract method 0xc73c971b.
//
// Solidity: function updateSentinel(uint256 sentinelId, string name, string description, bytes32 signer, bytes32 emailHash) returns()
func (_ClueEntities *ClueEntitiesTransactor) UpdateSentinel(opts *bind.TransactOpts, sentinelId *big.Int, name string, description string, signer [32]byte, emailHash [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "updateSentinel", sentinelId, name, description, signer, emailHash)
}

// UpdateSentinel is a paid mutator transaction binding the contract method 0xc73c971b.
//
// Solidity: function updateSentinel(uint256 sentinelId, string name, string description, bytes32 signer, bytes32 emailHash) returns()
func (_ClueEntities *ClueEntitiesSession) UpdateSentinel(sentinelId *big.Int, name string, description string, signer [32]byte, emailHash [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.UpdateSentinel(&_ClueEntities.TransactOpts, sentinelId, name, description, signer, emailHash)
}

// UpdateSentinel is a paid mutator transaction binding the contract method 0xc73c971b.
//
// Solidity: function updateSentinel(uint256 sentinelId, string name, string description, bytes32 signer, bytes32 emailHash) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) UpdateSentinel(sentinelId *big.Int, name string, description string, signer [32]byte, emailHash [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.UpdateSentinel(&_ClueEntities.TransactOpts, sentinelId, name, description, signer, emailHash)
}

// ClueEntitiesCodeSentinelLinkedIterator is returned from FilterCodeSentinelLinked and is used to iterate over the raw logs and unpacked data for CodeSentinelLinked events raised by the ClueEntities contract.
type ClueEntitiesCodeSentinelLinkedIterator struct {
	Event *ClueEntitiesCodeSentinelLinked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesCodeSentinelLinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesCodeSentinelLinked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesCodeSentinelLinked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesCodeSentinelLinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesCodeSentinelLinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesCodeSentinelLinked represents a CodeSentinelLinked event raised by the ClueEntities contract.
type ClueEntitiesCodeSentinelLinked struct {
	Code       uint32
	SentinelId *big.Int
	OrgId      *big.Int
	Kind       uint8
	Account    common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterCodeSentinelLinked is a free log retrieval operation binding the contract event 0x483b1091fbd61c23ee153d36a5906dd9ff9dca23e9c492dd9e2d52881b63d6aa.
//
// Solidity: event CodeSentinelLinked(uint32 indexed code, uint256 indexed sentinelId, uint256 indexed orgId, uint8 kind, address account)
func (_ClueEntities *ClueEntitiesFilterer) FilterCodeSentinelLinked(opts *bind.FilterOpts, code []uint32, sentinelId []*big.Int, orgId []*big.Int) (*ClueEntitiesCodeSentinelLinkedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "CodeSentinelLinked", codeRule, sentinelIdRule, orgIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesCodeSentinelLinkedIterator{contract: _ClueEntities.contract, event: "CodeSentinelLinked", logs: logs, sub: sub}, nil
}

// WatchCodeSentinelLinked is a free log subscription operation binding the contract event 0x483b1091fbd61c23ee153d36a5906dd9ff9dca23e9c492dd9e2d52881b63d6aa.
//
// Solidity: event CodeSentinelLinked(uint32 indexed code, uint256 indexed sentinelId, uint256 indexed orgId, uint8 kind, address account)
func (_ClueEntities *ClueEntitiesFilterer) WatchCodeSentinelLinked(opts *bind.WatchOpts, sink chan<- *ClueEntitiesCodeSentinelLinked, code []uint32, sentinelId []*big.Int, orgId []*big.Int) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "CodeSentinelLinked", codeRule, sentinelIdRule, orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesCodeSentinelLinked)
				if err := _ClueEntities.contract.UnpackLog(event, "CodeSentinelLinked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCodeSentinelLinked is a log parse operation binding the contract event 0x483b1091fbd61c23ee153d36a5906dd9ff9dca23e9c492dd9e2d52881b63d6aa.
//
// Solidity: event CodeSentinelLinked(uint32 indexed code, uint256 indexed sentinelId, uint256 indexed orgId, uint8 kind, address account)
func (_ClueEntities *ClueEntitiesFilterer) ParseCodeSentinelLinked(log types.Log) (*ClueEntitiesCodeSentinelLinked, error) {
	event := new(ClueEntitiesCodeSentinelLinked)
	if err := _ClueEntities.contract.UnpackLog(event, "CodeSentinelLinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesCodeSentinelUnlinkedIterator is returned from FilterCodeSentinelUnlinked and is used to iterate over the raw logs and unpacked data for CodeSentinelUnlinked events raised by the ClueEntities contract.
type ClueEntitiesCodeSentinelUnlinkedIterator struct {
	Event *ClueEntitiesCodeSentinelUnlinked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesCodeSentinelUnlinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesCodeSentinelUnlinked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesCodeSentinelUnlinked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesCodeSentinelUnlinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesCodeSentinelUnlinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesCodeSentinelUnlinked represents a CodeSentinelUnlinked event raised by the ClueEntities contract.
type ClueEntitiesCodeSentinelUnlinked struct {
	Code       uint32
	SentinelId *big.Int
	Account    common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterCodeSentinelUnlinked is a free log retrieval operation binding the contract event 0x7608c8d2560e3c16ee716dc788d2e39b7225c0e40fc5bef4c8e66dff2b39f54b.
//
// Solidity: event CodeSentinelUnlinked(uint32 indexed code, uint256 indexed sentinelId, address account)
func (_ClueEntities *ClueEntitiesFilterer) FilterCodeSentinelUnlinked(opts *bind.FilterOpts, code []uint32, sentinelId []*big.Int) (*ClueEntitiesCodeSentinelUnlinkedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "CodeSentinelUnlinked", codeRule, sentinelIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesCodeSentinelUnlinkedIterator{contract: _ClueEntities.contract, event: "CodeSentinelUnlinked", logs: logs, sub: sub}, nil
}

// WatchCodeSentinelUnlinked is a free log subscription operation binding the contract event 0x7608c8d2560e3c16ee716dc788d2e39b7225c0e40fc5bef4c8e66dff2b39f54b.
//
// Solidity: event CodeSentinelUnlinked(uint32 indexed code, uint256 indexed sentinelId, address account)
func (_ClueEntities *ClueEntitiesFilterer) WatchCodeSentinelUnlinked(opts *bind.WatchOpts, sink chan<- *ClueEntitiesCodeSentinelUnlinked, code []uint32, sentinelId []*big.Int) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "CodeSentinelUnlinked", codeRule, sentinelIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesCodeSentinelUnlinked)
				if err := _ClueEntities.contract.UnpackLog(event, "CodeSentinelUnlinked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCodeSentinelUnlinked is a log parse operation binding the contract event 0x7608c8d2560e3c16ee716dc788d2e39b7225c0e40fc5bef4c8e66dff2b39f54b.
//
// Solidity: event CodeSentinelUnlinked(uint32 indexed code, uint256 indexed sentinelId, address account)
func (_ClueEntities *ClueEntitiesFilterer) ParseCodeSentinelUnlinked(log types.Log) (*ClueEntitiesCodeSentinelUnlinked, error) {
	event := new(ClueEntitiesCodeSentinelUnlinked)
	if err := _ClueEntities.contract.UnpackLog(event, "CodeSentinelUnlinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesDefaultAdminDelayChangeCanceledIterator is returned from FilterDefaultAdminDelayChangeCanceled and is used to iterate over the raw logs and unpacked data for DefaultAdminDelayChangeCanceled events raised by the ClueEntities contract.
type ClueEntitiesDefaultAdminDelayChangeCanceledIterator struct {
	Event *ClueEntitiesDefaultAdminDelayChangeCanceled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesDefaultAdminDelayChangeCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesDefaultAdminDelayChangeCanceled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesDefaultAdminDelayChangeCanceled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesDefaultAdminDelayChangeCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesDefaultAdminDelayChangeCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesDefaultAdminDelayChangeCanceled represents a DefaultAdminDelayChangeCanceled event raised by the ClueEntities contract.
type ClueEntitiesDefaultAdminDelayChangeCanceled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminDelayChangeCanceled is a free log retrieval operation binding the contract event 0x2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5.
//
// Solidity: event DefaultAdminDelayChangeCanceled()
func (_ClueEntities *ClueEntitiesFilterer) FilterDefaultAdminDelayChangeCanceled(opts *bind.FilterOpts) (*ClueEntitiesDefaultAdminDelayChangeCanceledIterator, error) {

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "DefaultAdminDelayChangeCanceled")
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesDefaultAdminDelayChangeCanceledIterator{contract: _ClueEntities.contract, event: "DefaultAdminDelayChangeCanceled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminDelayChangeCanceled is a free log subscription operation binding the contract event 0x2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5.
//
// Solidity: event DefaultAdminDelayChangeCanceled()
func (_ClueEntities *ClueEntitiesFilterer) WatchDefaultAdminDelayChangeCanceled(opts *bind.WatchOpts, sink chan<- *ClueEntitiesDefaultAdminDelayChangeCanceled) (event.Subscription, error) {

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "DefaultAdminDelayChangeCanceled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesDefaultAdminDelayChangeCanceled)
				if err := _ClueEntities.contract.UnpackLog(event, "DefaultAdminDelayChangeCanceled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDefaultAdminDelayChangeCanceled is a log parse operation binding the contract event 0x2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5.
//
// Solidity: event DefaultAdminDelayChangeCanceled()
func (_ClueEntities *ClueEntitiesFilterer) ParseDefaultAdminDelayChangeCanceled(log types.Log) (*ClueEntitiesDefaultAdminDelayChangeCanceled, error) {
	event := new(ClueEntitiesDefaultAdminDelayChangeCanceled)
	if err := _ClueEntities.contract.UnpackLog(event, "DefaultAdminDelayChangeCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesDefaultAdminDelayChangeScheduledIterator is returned from FilterDefaultAdminDelayChangeScheduled and is used to iterate over the raw logs and unpacked data for DefaultAdminDelayChangeScheduled events raised by the ClueEntities contract.
type ClueEntitiesDefaultAdminDelayChangeScheduledIterator struct {
	Event *ClueEntitiesDefaultAdminDelayChangeScheduled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesDefaultAdminDelayChangeScheduledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesDefaultAdminDelayChangeScheduled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesDefaultAdminDelayChangeScheduled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesDefaultAdminDelayChangeScheduledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesDefaultAdminDelayChangeScheduledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesDefaultAdminDelayChangeScheduled represents a DefaultAdminDelayChangeScheduled event raised by the ClueEntities contract.
type ClueEntitiesDefaultAdminDelayChangeScheduled struct {
	NewDelay       *big.Int
	EffectSchedule *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminDelayChangeScheduled is a free log retrieval operation binding the contract event 0xf1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b.
//
// Solidity: event DefaultAdminDelayChangeScheduled(uint48 newDelay, uint48 effectSchedule)
func (_ClueEntities *ClueEntitiesFilterer) FilterDefaultAdminDelayChangeScheduled(opts *bind.FilterOpts) (*ClueEntitiesDefaultAdminDelayChangeScheduledIterator, error) {

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "DefaultAdminDelayChangeScheduled")
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesDefaultAdminDelayChangeScheduledIterator{contract: _ClueEntities.contract, event: "DefaultAdminDelayChangeScheduled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminDelayChangeScheduled is a free log subscription operation binding the contract event 0xf1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b.
//
// Solidity: event DefaultAdminDelayChangeScheduled(uint48 newDelay, uint48 effectSchedule)
func (_ClueEntities *ClueEntitiesFilterer) WatchDefaultAdminDelayChangeScheduled(opts *bind.WatchOpts, sink chan<- *ClueEntitiesDefaultAdminDelayChangeScheduled) (event.Subscription, error) {

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "DefaultAdminDelayChangeScheduled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesDefaultAdminDelayChangeScheduled)
				if err := _ClueEntities.contract.UnpackLog(event, "DefaultAdminDelayChangeScheduled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDefaultAdminDelayChangeScheduled is a log parse operation binding the contract event 0xf1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b.
//
// Solidity: event DefaultAdminDelayChangeScheduled(uint48 newDelay, uint48 effectSchedule)
func (_ClueEntities *ClueEntitiesFilterer) ParseDefaultAdminDelayChangeScheduled(log types.Log) (*ClueEntitiesDefaultAdminDelayChangeScheduled, error) {
	event := new(ClueEntitiesDefaultAdminDelayChangeScheduled)
	if err := _ClueEntities.contract.UnpackLog(event, "DefaultAdminDelayChangeScheduled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesDefaultAdminTransferCanceledIterator is returned from FilterDefaultAdminTransferCanceled and is used to iterate over the raw logs and unpacked data for DefaultAdminTransferCanceled events raised by the ClueEntities contract.
type ClueEntitiesDefaultAdminTransferCanceledIterator struct {
	Event *ClueEntitiesDefaultAdminTransferCanceled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesDefaultAdminTransferCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesDefaultAdminTransferCanceled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesDefaultAdminTransferCanceled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesDefaultAdminTransferCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesDefaultAdminTransferCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesDefaultAdminTransferCanceled represents a DefaultAdminTransferCanceled event raised by the ClueEntities contract.
type ClueEntitiesDefaultAdminTransferCanceled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminTransferCanceled is a free log retrieval operation binding the contract event 0x8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109.
//
// Solidity: event DefaultAdminTransferCanceled()
func (_ClueEntities *ClueEntitiesFilterer) FilterDefaultAdminTransferCanceled(opts *bind.FilterOpts) (*ClueEntitiesDefaultAdminTransferCanceledIterator, error) {

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "DefaultAdminTransferCanceled")
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesDefaultAdminTransferCanceledIterator{contract: _ClueEntities.contract, event: "DefaultAdminTransferCanceled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminTransferCanceled is a free log subscription operation binding the contract event 0x8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109.
//
// Solidity: event DefaultAdminTransferCanceled()
func (_ClueEntities *ClueEntitiesFilterer) WatchDefaultAdminTransferCanceled(opts *bind.WatchOpts, sink chan<- *ClueEntitiesDefaultAdminTransferCanceled) (event.Subscription, error) {

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "DefaultAdminTransferCanceled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesDefaultAdminTransferCanceled)
				if err := _ClueEntities.contract.UnpackLog(event, "DefaultAdminTransferCanceled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDefaultAdminTransferCanceled is a log parse operation binding the contract event 0x8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109.
//
// Solidity: event DefaultAdminTransferCanceled()
func (_ClueEntities *ClueEntitiesFilterer) ParseDefaultAdminTransferCanceled(log types.Log) (*ClueEntitiesDefaultAdminTransferCanceled, error) {
	event := new(ClueEntitiesDefaultAdminTransferCanceled)
	if err := _ClueEntities.contract.UnpackLog(event, "DefaultAdminTransferCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesDefaultAdminTransferScheduledIterator is returned from FilterDefaultAdminTransferScheduled and is used to iterate over the raw logs and unpacked data for DefaultAdminTransferScheduled events raised by the ClueEntities contract.
type ClueEntitiesDefaultAdminTransferScheduledIterator struct {
	Event *ClueEntitiesDefaultAdminTransferScheduled // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesDefaultAdminTransferScheduledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesDefaultAdminTransferScheduled)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesDefaultAdminTransferScheduled)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesDefaultAdminTransferScheduledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesDefaultAdminTransferScheduledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesDefaultAdminTransferScheduled represents a DefaultAdminTransferScheduled event raised by the ClueEntities contract.
type ClueEntitiesDefaultAdminTransferScheduled struct {
	NewAdmin       common.Address
	AcceptSchedule *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminTransferScheduled is a free log retrieval operation binding the contract event 0x3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed6.
//
// Solidity: event DefaultAdminTransferScheduled(address indexed newAdmin, uint48 acceptSchedule)
func (_ClueEntities *ClueEntitiesFilterer) FilterDefaultAdminTransferScheduled(opts *bind.FilterOpts, newAdmin []common.Address) (*ClueEntitiesDefaultAdminTransferScheduledIterator, error) {

	var newAdminRule []interface{}
	for _, newAdminItem := range newAdmin {
		newAdminRule = append(newAdminRule, newAdminItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "DefaultAdminTransferScheduled", newAdminRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesDefaultAdminTransferScheduledIterator{contract: _ClueEntities.contract, event: "DefaultAdminTransferScheduled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminTransferScheduled is a free log subscription operation binding the contract event 0x3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed6.
//
// Solidity: event DefaultAdminTransferScheduled(address indexed newAdmin, uint48 acceptSchedule)
func (_ClueEntities *ClueEntitiesFilterer) WatchDefaultAdminTransferScheduled(opts *bind.WatchOpts, sink chan<- *ClueEntitiesDefaultAdminTransferScheduled, newAdmin []common.Address) (event.Subscription, error) {

	var newAdminRule []interface{}
	for _, newAdminItem := range newAdmin {
		newAdminRule = append(newAdminRule, newAdminItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "DefaultAdminTransferScheduled", newAdminRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesDefaultAdminTransferScheduled)
				if err := _ClueEntities.contract.UnpackLog(event, "DefaultAdminTransferScheduled", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDefaultAdminTransferScheduled is a log parse operation binding the contract event 0x3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed6.
//
// Solidity: event DefaultAdminTransferScheduled(address indexed newAdmin, uint48 acceptSchedule)
func (_ClueEntities *ClueEntitiesFilterer) ParseDefaultAdminTransferScheduled(log types.Log) (*ClueEntitiesDefaultAdminTransferScheduled, error) {
	event := new(ClueEntitiesDefaultAdminTransferScheduled)
	if err := _ClueEntities.contract.UnpackLog(event, "DefaultAdminTransferScheduled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesOrgRoleAdminSetIterator is returned from FilterOrgRoleAdminSet and is used to iterate over the raw logs and unpacked data for OrgRoleAdminSet events raised by the ClueEntities contract.
type ClueEntitiesOrgRoleAdminSetIterator struct {
	Event *ClueEntitiesOrgRoleAdminSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesOrgRoleAdminSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrgRoleAdminSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesOrgRoleAdminSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesOrgRoleAdminSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrgRoleAdminSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrgRoleAdminSet represents a OrgRoleAdminSet event raised by the ClueEntities contract.
type ClueEntitiesOrgRoleAdminSet struct {
	OrgId     *big.Int
	Role      [32]byte
	AdminRole [32]byte
	Sender    common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOrgRoleAdminSet is a free log retrieval operation binding the contract event 0x43742a101bac9bccb292ef33a868fd0e7744471bd7bc8a5729c40ebfd66810ff.
//
// Solidity: event OrgRoleAdminSet(uint256 indexed orgId, bytes32 indexed role, bytes32 indexed adminRole, address sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrgRoleAdminSet(opts *bind.FilterOpts, orgId []*big.Int, role [][32]byte, adminRole [][32]byte) (*ClueEntitiesOrgRoleAdminSetIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var adminRoleRule []interface{}
	for _, adminRoleItem := range adminRole {
		adminRoleRule = append(adminRoleRule, adminRoleItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrgRoleAdminSet", orgIdRule, roleRule, adminRoleRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrgRoleAdminSetIterator{contract: _ClueEntities.contract, event: "OrgRoleAdminSet", logs: logs, sub: sub}, nil
}

// WatchOrgRoleAdminSet is a free log subscription operation binding the contract event 0x43742a101bac9bccb292ef33a868fd0e7744471bd7bc8a5729c40ebfd66810ff.
//
// Solidity: event OrgRoleAdminSet(uint256 indexed orgId, bytes32 indexed role, bytes32 indexed adminRole, address sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrgRoleAdminSet(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrgRoleAdminSet, orgId []*big.Int, role [][32]byte, adminRole [][32]byte) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var adminRoleRule []interface{}
	for _, adminRoleItem := range adminRole {
		adminRoleRule = append(adminRoleRule, adminRoleItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrgRoleAdminSet", orgIdRule, roleRule, adminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrgRoleAdminSet)
				if err := _ClueEntities.contract.UnpackLog(event, "OrgRoleAdminSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgRoleAdminSet is a log parse operation binding the contract event 0x43742a101bac9bccb292ef33a868fd0e7744471bd7bc8a5729c40ebfd66810ff.
//
// Solidity: event OrgRoleAdminSet(uint256 indexed orgId, bytes32 indexed role, bytes32 indexed adminRole, address sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrgRoleAdminSet(log types.Log) (*ClueEntitiesOrgRoleAdminSet, error) {
	event := new(ClueEntitiesOrgRoleAdminSet)
	if err := _ClueEntities.contract.UnpackLog(event, "OrgRoleAdminSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesOrgRoleGrantedIterator is returned from FilterOrgRoleGranted and is used to iterate over the raw logs and unpacked data for OrgRoleGranted events raised by the ClueEntities contract.
type ClueEntitiesOrgRoleGrantedIterator struct {
	Event *ClueEntitiesOrgRoleGranted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesOrgRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrgRoleGranted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesOrgRoleGranted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesOrgRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrgRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrgRoleGranted represents a OrgRoleGranted event raised by the ClueEntities contract.
type ClueEntitiesOrgRoleGranted struct {
	OrgId   *big.Int
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOrgRoleGranted is a free log retrieval operation binding the contract event 0x85380349b6a7787969a141ed1c18a0e7ab27da2a0ba531f10c41f02b8823ab09.
//
// Solidity: event OrgRoleGranted(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrgRoleGranted(opts *bind.FilterOpts, orgId []*big.Int, role [][32]byte, account []common.Address) (*ClueEntitiesOrgRoleGrantedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrgRoleGranted", orgIdRule, roleRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrgRoleGrantedIterator{contract: _ClueEntities.contract, event: "OrgRoleGranted", logs: logs, sub: sub}, nil
}

// WatchOrgRoleGranted is a free log subscription operation binding the contract event 0x85380349b6a7787969a141ed1c18a0e7ab27da2a0ba531f10c41f02b8823ab09.
//
// Solidity: event OrgRoleGranted(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrgRoleGranted(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrgRoleGranted, orgId []*big.Int, role [][32]byte, account []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrgRoleGranted", orgIdRule, roleRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrgRoleGranted)
				if err := _ClueEntities.contract.UnpackLog(event, "OrgRoleGranted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgRoleGranted is a log parse operation binding the contract event 0x85380349b6a7787969a141ed1c18a0e7ab27da2a0ba531f10c41f02b8823ab09.
//
// Solidity: event OrgRoleGranted(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrgRoleGranted(log types.Log) (*ClueEntitiesOrgRoleGranted, error) {
	event := new(ClueEntitiesOrgRoleGranted)
	if err := _ClueEntities.contract.UnpackLog(event, "OrgRoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesOrgRoleLockedIterator is returned from FilterOrgRoleLocked and is used to iterate over the raw logs and unpacked data for OrgRoleLocked events raised by the ClueEntities contract.
type ClueEntitiesOrgRoleLockedIterator struct {
	Event *ClueEntitiesOrgRoleLocked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesOrgRoleLockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrgRoleLocked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesOrgRoleLocked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesOrgRoleLockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrgRoleLockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrgRoleLocked represents a OrgRoleLocked event raised by the ClueEntities contract.
type ClueEntitiesOrgRoleLocked struct {
	OrgId  *big.Int
	Role   [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrgRoleLocked is a free log retrieval operation binding the contract event 0x32022fa3904ee6d4641532bbf3e041ffe32346f5c071417eaf04ae2c18bcfe24.
//
// Solidity: event OrgRoleLocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrgRoleLocked(opts *bind.FilterOpts, orgId []*big.Int, role [][32]byte, sender []common.Address) (*ClueEntitiesOrgRoleLockedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrgRoleLocked", orgIdRule, roleRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrgRoleLockedIterator{contract: _ClueEntities.contract, event: "OrgRoleLocked", logs: logs, sub: sub}, nil
}

// WatchOrgRoleLocked is a free log subscription operation binding the contract event 0x32022fa3904ee6d4641532bbf3e041ffe32346f5c071417eaf04ae2c18bcfe24.
//
// Solidity: event OrgRoleLocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrgRoleLocked(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrgRoleLocked, orgId []*big.Int, role [][32]byte, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrgRoleLocked", orgIdRule, roleRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrgRoleLocked)
				if err := _ClueEntities.contract.UnpackLog(event, "OrgRoleLocked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgRoleLocked is a log parse operation binding the contract event 0x32022fa3904ee6d4641532bbf3e041ffe32346f5c071417eaf04ae2c18bcfe24.
//
// Solidity: event OrgRoleLocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrgRoleLocked(log types.Log) (*ClueEntitiesOrgRoleLocked, error) {
	event := new(ClueEntitiesOrgRoleLocked)
	if err := _ClueEntities.contract.UnpackLog(event, "OrgRoleLocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesOrgRoleRevokedIterator is returned from FilterOrgRoleRevoked and is used to iterate over the raw logs and unpacked data for OrgRoleRevoked events raised by the ClueEntities contract.
type ClueEntitiesOrgRoleRevokedIterator struct {
	Event *ClueEntitiesOrgRoleRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesOrgRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrgRoleRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesOrgRoleRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesOrgRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrgRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrgRoleRevoked represents a OrgRoleRevoked event raised by the ClueEntities contract.
type ClueEntitiesOrgRoleRevoked struct {
	OrgId   *big.Int
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOrgRoleRevoked is a free log retrieval operation binding the contract event 0x5ec7f1c04aca4288b6c9dc916fa87ed1f6a2ac2e31bcdd0ba0eca7486abda434.
//
// Solidity: event OrgRoleRevoked(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrgRoleRevoked(opts *bind.FilterOpts, orgId []*big.Int, role [][32]byte, account []common.Address) (*ClueEntitiesOrgRoleRevokedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrgRoleRevoked", orgIdRule, roleRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrgRoleRevokedIterator{contract: _ClueEntities.contract, event: "OrgRoleRevoked", logs: logs, sub: sub}, nil
}

// WatchOrgRoleRevoked is a free log subscription operation binding the contract event 0x5ec7f1c04aca4288b6c9dc916fa87ed1f6a2ac2e31bcdd0ba0eca7486abda434.
//
// Solidity: event OrgRoleRevoked(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrgRoleRevoked(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrgRoleRevoked, orgId []*big.Int, role [][32]byte, account []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrgRoleRevoked", orgIdRule, roleRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrgRoleRevoked)
				if err := _ClueEntities.contract.UnpackLog(event, "OrgRoleRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgRoleRevoked is a log parse operation binding the contract event 0x5ec7f1c04aca4288b6c9dc916fa87ed1f6a2ac2e31bcdd0ba0eca7486abda434.
//
// Solidity: event OrgRoleRevoked(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrgRoleRevoked(log types.Log) (*ClueEntitiesOrgRoleRevoked, error) {
	event := new(ClueEntitiesOrgRoleRevoked)
	if err := _ClueEntities.contract.UnpackLog(event, "OrgRoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesOrgRoleUnlockedIterator is returned from FilterOrgRoleUnlocked and is used to iterate over the raw logs and unpacked data for OrgRoleUnlocked events raised by the ClueEntities contract.
type ClueEntitiesOrgRoleUnlockedIterator struct {
	Event *ClueEntitiesOrgRoleUnlocked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesOrgRoleUnlockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrgRoleUnlocked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesOrgRoleUnlocked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesOrgRoleUnlockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrgRoleUnlockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrgRoleUnlocked represents a OrgRoleUnlocked event raised by the ClueEntities contract.
type ClueEntitiesOrgRoleUnlocked struct {
	OrgId  *big.Int
	Role   [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrgRoleUnlocked is a free log retrieval operation binding the contract event 0xdb34eae716ee0fb72cbe7812fd3cf5f76fa03cd998d58ac3237c1e483171ae5b.
//
// Solidity: event OrgRoleUnlocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrgRoleUnlocked(opts *bind.FilterOpts, orgId []*big.Int, role [][32]byte, sender []common.Address) (*ClueEntitiesOrgRoleUnlockedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrgRoleUnlocked", orgIdRule, roleRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrgRoleUnlockedIterator{contract: _ClueEntities.contract, event: "OrgRoleUnlocked", logs: logs, sub: sub}, nil
}

// WatchOrgRoleUnlocked is a free log subscription operation binding the contract event 0xdb34eae716ee0fb72cbe7812fd3cf5f76fa03cd998d58ac3237c1e483171ae5b.
//
// Solidity: event OrgRoleUnlocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrgRoleUnlocked(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrgRoleUnlocked, orgId []*big.Int, role [][32]byte, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrgRoleUnlocked", orgIdRule, roleRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrgRoleUnlocked)
				if err := _ClueEntities.contract.UnpackLog(event, "OrgRoleUnlocked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrgRoleUnlocked is a log parse operation binding the contract event 0xdb34eae716ee0fb72cbe7812fd3cf5f76fa03cd998d58ac3237c1e483171ae5b.
//
// Solidity: event OrgRoleUnlocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrgRoleUnlocked(log types.Log) (*ClueEntitiesOrgRoleUnlocked, error) {
	event := new(ClueEntitiesOrgRoleUnlocked)
	if err := _ClueEntities.contract.UnpackLog(event, "OrgRoleUnlocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesOrganisationCreatedIterator is returned from FilterOrganisationCreated and is used to iterate over the raw logs and unpacked data for OrganisationCreated events raised by the ClueEntities contract.
type ClueEntitiesOrganisationCreatedIterator struct {
	Event *ClueEntitiesOrganisationCreated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesOrganisationCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrganisationCreated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesOrganisationCreated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesOrganisationCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrganisationCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrganisationCreated represents a OrganisationCreated event raised by the ClueEntities contract.
type ClueEntitiesOrganisationCreated struct {
	OrgId     *big.Int
	Creator   common.Address
	Name      string
	Website   string
	EmailHash [32]byte
	Signer    [32]byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOrganisationCreated is a free log retrieval operation binding the contract event 0xcf73e74b7288bab90267665c283b18d770839e36e9fabd825520c31b86bf16cc.
//
// Solidity: event OrganisationCreated(uint256 indexed orgId, address indexed creator, string name, string website, bytes32 emailHash, bytes32 signer)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrganisationCreated(opts *bind.FilterOpts, orgId []*big.Int, creator []common.Address) (*ClueEntitiesOrganisationCreatedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrganisationCreated", orgIdRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrganisationCreatedIterator{contract: _ClueEntities.contract, event: "OrganisationCreated", logs: logs, sub: sub}, nil
}

// WatchOrganisationCreated is a free log subscription operation binding the contract event 0xcf73e74b7288bab90267665c283b18d770839e36e9fabd825520c31b86bf16cc.
//
// Solidity: event OrganisationCreated(uint256 indexed orgId, address indexed creator, string name, string website, bytes32 emailHash, bytes32 signer)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrganisationCreated(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrganisationCreated, orgId []*big.Int, creator []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrganisationCreated", orgIdRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrganisationCreated)
				if err := _ClueEntities.contract.UnpackLog(event, "OrganisationCreated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrganisationCreated is a log parse operation binding the contract event 0xcf73e74b7288bab90267665c283b18d770839e36e9fabd825520c31b86bf16cc.
//
// Solidity: event OrganisationCreated(uint256 indexed orgId, address indexed creator, string name, string website, bytes32 emailHash, bytes32 signer)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrganisationCreated(log types.Log) (*ClueEntitiesOrganisationCreated, error) {
	event := new(ClueEntitiesOrganisationCreated)
	if err := _ClueEntities.contract.UnpackLog(event, "OrganisationCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesOrganisationStatusSetIterator is returned from FilterOrganisationStatusSet and is used to iterate over the raw logs and unpacked data for OrganisationStatusSet events raised by the ClueEntities contract.
type ClueEntitiesOrganisationStatusSetIterator struct {
	Event *ClueEntitiesOrganisationStatusSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesOrganisationStatusSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrganisationStatusSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesOrganisationStatusSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesOrganisationStatusSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrganisationStatusSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrganisationStatusSet represents a OrganisationStatusSet event raised by the ClueEntities contract.
type ClueEntitiesOrganisationStatusSet struct {
	OrgId  *big.Int
	Status uint8
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrganisationStatusSet is a free log retrieval operation binding the contract event 0x6cd1821b5b2695a5ef3f89c394dc4f867f8830814ef9b0badb5eb781e60c18dd.
//
// Solidity: event OrganisationStatusSet(uint256 indexed orgId, uint8 status, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrganisationStatusSet(opts *bind.FilterOpts, orgId []*big.Int, sender []common.Address) (*ClueEntitiesOrganisationStatusSetIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrganisationStatusSet", orgIdRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrganisationStatusSetIterator{contract: _ClueEntities.contract, event: "OrganisationStatusSet", logs: logs, sub: sub}, nil
}

// WatchOrganisationStatusSet is a free log subscription operation binding the contract event 0x6cd1821b5b2695a5ef3f89c394dc4f867f8830814ef9b0badb5eb781e60c18dd.
//
// Solidity: event OrganisationStatusSet(uint256 indexed orgId, uint8 status, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrganisationStatusSet(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrganisationStatusSet, orgId []*big.Int, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrganisationStatusSet", orgIdRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrganisationStatusSet)
				if err := _ClueEntities.contract.UnpackLog(event, "OrganisationStatusSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrganisationStatusSet is a log parse operation binding the contract event 0x6cd1821b5b2695a5ef3f89c394dc4f867f8830814ef9b0badb5eb781e60c18dd.
//
// Solidity: event OrganisationStatusSet(uint256 indexed orgId, uint8 status, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrganisationStatusSet(log types.Log) (*ClueEntitiesOrganisationStatusSet, error) {
	event := new(ClueEntitiesOrganisationStatusSet)
	if err := _ClueEntities.contract.UnpackLog(event, "OrganisationStatusSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesOrganisationUpdatedIterator is returned from FilterOrganisationUpdated and is used to iterate over the raw logs and unpacked data for OrganisationUpdated events raised by the ClueEntities contract.
type ClueEntitiesOrganisationUpdatedIterator struct {
	Event *ClueEntitiesOrganisationUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesOrganisationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrganisationUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesOrganisationUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesOrganisationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrganisationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrganisationUpdated represents a OrganisationUpdated event raised by the ClueEntities contract.
type ClueEntitiesOrganisationUpdated struct {
	OrgId     *big.Int
	Name      string
	Website   string
	EmailHash [32]byte
	Sender    common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOrganisationUpdated is a free log retrieval operation binding the contract event 0x41eefeabe099264a9d78666f8bf3c6571e39f069716273a0a18a9b78bd2cf8a8.
//
// Solidity: event OrganisationUpdated(uint256 indexed orgId, string name, string website, bytes32 emailHash, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrganisationUpdated(opts *bind.FilterOpts, orgId []*big.Int, sender []common.Address) (*ClueEntitiesOrganisationUpdatedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrganisationUpdated", orgIdRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrganisationUpdatedIterator{contract: _ClueEntities.contract, event: "OrganisationUpdated", logs: logs, sub: sub}, nil
}

// WatchOrganisationUpdated is a free log subscription operation binding the contract event 0x41eefeabe099264a9d78666f8bf3c6571e39f069716273a0a18a9b78bd2cf8a8.
//
// Solidity: event OrganisationUpdated(uint256 indexed orgId, string name, string website, bytes32 emailHash, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrganisationUpdated(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrganisationUpdated, orgId []*big.Int, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrganisationUpdated", orgIdRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrganisationUpdated)
				if err := _ClueEntities.contract.UnpackLog(event, "OrganisationUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrganisationUpdated is a log parse operation binding the contract event 0x41eefeabe099264a9d78666f8bf3c6571e39f069716273a0a18a9b78bd2cf8a8.
//
// Solidity: event OrganisationUpdated(uint256 indexed orgId, string name, string website, bytes32 emailHash, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrganisationUpdated(log types.Log) (*ClueEntitiesOrganisationUpdated, error) {
	event := new(ClueEntitiesOrganisationUpdated)
	if err := _ClueEntities.contract.UnpackLog(event, "OrganisationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesOrganisationVerificationFlagSetIterator is returned from FilterOrganisationVerificationFlagSet and is used to iterate over the raw logs and unpacked data for OrganisationVerificationFlagSet events raised by the ClueEntities contract.
type ClueEntitiesOrganisationVerificationFlagSetIterator struct {
	Event *ClueEntitiesOrganisationVerificationFlagSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesOrganisationVerificationFlagSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrganisationVerificationFlagSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesOrganisationVerificationFlagSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesOrganisationVerificationFlagSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrganisationVerificationFlagSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrganisationVerificationFlagSet represents a OrganisationVerificationFlagSet event raised by the ClueEntities contract.
type ClueEntitiesOrganisationVerificationFlagSet struct {
	OrgId  *big.Int
	Flag   uint32
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrganisationVerificationFlagSet is a free log retrieval operation binding the contract event 0xf01c788a310d04c6e2454cc1004082cda75fe6fb8cecf3fbc35a9a5d6714d0ca.
//
// Solidity: event OrganisationVerificationFlagSet(uint256 indexed orgId, uint32 flag, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrganisationVerificationFlagSet(opts *bind.FilterOpts, orgId []*big.Int, sender []common.Address) (*ClueEntitiesOrganisationVerificationFlagSetIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrganisationVerificationFlagSet", orgIdRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrganisationVerificationFlagSetIterator{contract: _ClueEntities.contract, event: "OrganisationVerificationFlagSet", logs: logs, sub: sub}, nil
}

// WatchOrganisationVerificationFlagSet is a free log subscription operation binding the contract event 0xf01c788a310d04c6e2454cc1004082cda75fe6fb8cecf3fbc35a9a5d6714d0ca.
//
// Solidity: event OrganisationVerificationFlagSet(uint256 indexed orgId, uint32 flag, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrganisationVerificationFlagSet(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrganisationVerificationFlagSet, orgId []*big.Int, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrganisationVerificationFlagSet", orgIdRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrganisationVerificationFlagSet)
				if err := _ClueEntities.contract.UnpackLog(event, "OrganisationVerificationFlagSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrganisationVerificationFlagSet is a log parse operation binding the contract event 0xf01c788a310d04c6e2454cc1004082cda75fe6fb8cecf3fbc35a9a5d6714d0ca.
//
// Solidity: event OrganisationVerificationFlagSet(uint256 indexed orgId, uint32 flag, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrganisationVerificationFlagSet(log types.Log) (*ClueEntitiesOrganisationVerificationFlagSet, error) {
	event := new(ClueEntitiesOrganisationVerificationFlagSet)
	if err := _ClueEntities.contract.UnpackLog(event, "OrganisationVerificationFlagSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the ClueEntities contract.
type ClueEntitiesRoleAdminChangedIterator struct {
	Event *ClueEntitiesRoleAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesRoleAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesRoleAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesRoleAdminChanged represents a RoleAdminChanged event raised by the ClueEntities contract.
type ClueEntitiesRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueEntities *ClueEntitiesFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*ClueEntitiesRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesRoleAdminChangedIterator{contract: _ClueEntities.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueEntities *ClueEntitiesFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *ClueEntitiesRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesRoleAdminChanged)
				if err := _ClueEntities.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueEntities *ClueEntitiesFilterer) ParseRoleAdminChanged(log types.Log) (*ClueEntitiesRoleAdminChanged, error) {
	event := new(ClueEntitiesRoleAdminChanged)
	if err := _ClueEntities.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the ClueEntities contract.
type ClueEntitiesRoleGrantedIterator struct {
	Event *ClueEntitiesRoleGranted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesRoleGranted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesRoleGranted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesRoleGranted represents a RoleGranted event raised by the ClueEntities contract.
type ClueEntitiesRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*ClueEntitiesRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesRoleGrantedIterator{contract: _ClueEntities.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *ClueEntitiesRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesRoleGranted)
				if err := _ClueEntities.contract.UnpackLog(event, "RoleGranted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseRoleGranted(log types.Log) (*ClueEntitiesRoleGranted, error) {
	event := new(ClueEntitiesRoleGranted)
	if err := _ClueEntities.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the ClueEntities contract.
type ClueEntitiesRoleRevokedIterator struct {
	Event *ClueEntitiesRoleRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesRoleRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesRoleRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesRoleRevoked represents a RoleRevoked event raised by the ClueEntities contract.
type ClueEntitiesRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*ClueEntitiesRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesRoleRevokedIterator{contract: _ClueEntities.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *ClueEntitiesRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesRoleRevoked)
				if err := _ClueEntities.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseRoleRevoked(log types.Log) (*ClueEntitiesRoleRevoked, error) {
	event := new(ClueEntitiesRoleRevoked)
	if err := _ClueEntities.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSentinelAccountTransferredIterator is returned from FilterSentinelAccountTransferred and is used to iterate over the raw logs and unpacked data for SentinelAccountTransferred events raised by the ClueEntities contract.
type ClueEntitiesSentinelAccountTransferredIterator struct {
	Event *ClueEntitiesSentinelAccountTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSentinelAccountTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSentinelAccountTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSentinelAccountTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSentinelAccountTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSentinelAccountTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSentinelAccountTransferred represents a SentinelAccountTransferred event raised by the ClueEntities contract.
type ClueEntitiesSentinelAccountTransferred struct {
	SentinelId      *big.Int
	PreviousAccount common.Address
	NewAccount      common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterSentinelAccountTransferred is a free log retrieval operation binding the contract event 0xb7d944f9db3b6dcfc6376671bc08a595fe11e3b0878030a000be08df103a280f.
//
// Solidity: event SentinelAccountTransferred(uint256 indexed sentinelId, address indexed previousAccount, address indexed newAccount)
func (_ClueEntities *ClueEntitiesFilterer) FilterSentinelAccountTransferred(opts *bind.FilterOpts, sentinelId []*big.Int, previousAccount []common.Address, newAccount []common.Address) (*ClueEntitiesSentinelAccountTransferredIterator, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var previousAccountRule []interface{}
	for _, previousAccountItem := range previousAccount {
		previousAccountRule = append(previousAccountRule, previousAccountItem)
	}
	var newAccountRule []interface{}
	for _, newAccountItem := range newAccount {
		newAccountRule = append(newAccountRule, newAccountItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SentinelAccountTransferred", sentinelIdRule, previousAccountRule, newAccountRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSentinelAccountTransferredIterator{contract: _ClueEntities.contract, event: "SentinelAccountTransferred", logs: logs, sub: sub}, nil
}

// WatchSentinelAccountTransferred is a free log subscription operation binding the contract event 0xb7d944f9db3b6dcfc6376671bc08a595fe11e3b0878030a000be08df103a280f.
//
// Solidity: event SentinelAccountTransferred(uint256 indexed sentinelId, address indexed previousAccount, address indexed newAccount)
func (_ClueEntities *ClueEntitiesFilterer) WatchSentinelAccountTransferred(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSentinelAccountTransferred, sentinelId []*big.Int, previousAccount []common.Address, newAccount []common.Address) (event.Subscription, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var previousAccountRule []interface{}
	for _, previousAccountItem := range previousAccount {
		previousAccountRule = append(previousAccountRule, previousAccountItem)
	}
	var newAccountRule []interface{}
	for _, newAccountItem := range newAccount {
		newAccountRule = append(newAccountRule, newAccountItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SentinelAccountTransferred", sentinelIdRule, previousAccountRule, newAccountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSentinelAccountTransferred)
				if err := _ClueEntities.contract.UnpackLog(event, "SentinelAccountTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSentinelAccountTransferred is a log parse operation binding the contract event 0xb7d944f9db3b6dcfc6376671bc08a595fe11e3b0878030a000be08df103a280f.
//
// Solidity: event SentinelAccountTransferred(uint256 indexed sentinelId, address indexed previousAccount, address indexed newAccount)
func (_ClueEntities *ClueEntitiesFilterer) ParseSentinelAccountTransferred(log types.Log) (*ClueEntitiesSentinelAccountTransferred, error) {
	event := new(ClueEntitiesSentinelAccountTransferred)
	if err := _ClueEntities.contract.UnpackLog(event, "SentinelAccountTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSentinelActiveSetIterator is returned from FilterSentinelActiveSet and is used to iterate over the raw logs and unpacked data for SentinelActiveSet events raised by the ClueEntities contract.
type ClueEntitiesSentinelActiveSetIterator struct {
	Event *ClueEntitiesSentinelActiveSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSentinelActiveSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSentinelActiveSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSentinelActiveSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSentinelActiveSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSentinelActiveSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSentinelActiveSet represents a SentinelActiveSet event raised by the ClueEntities contract.
type ClueEntitiesSentinelActiveSet struct {
	SentinelId *big.Int
	Active     bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSentinelActiveSet is a free log retrieval operation binding the contract event 0xee005de85eb30512cdcf0830ff06248c436dcfe8c089aef5323850ed862535ab.
//
// Solidity: event SentinelActiveSet(uint256 indexed sentinelId, bool active)
func (_ClueEntities *ClueEntitiesFilterer) FilterSentinelActiveSet(opts *bind.FilterOpts, sentinelId []*big.Int) (*ClueEntitiesSentinelActiveSetIterator, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SentinelActiveSet", sentinelIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSentinelActiveSetIterator{contract: _ClueEntities.contract, event: "SentinelActiveSet", logs: logs, sub: sub}, nil
}

// WatchSentinelActiveSet is a free log subscription operation binding the contract event 0xee005de85eb30512cdcf0830ff06248c436dcfe8c089aef5323850ed862535ab.
//
// Solidity: event SentinelActiveSet(uint256 indexed sentinelId, bool active)
func (_ClueEntities *ClueEntitiesFilterer) WatchSentinelActiveSet(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSentinelActiveSet, sentinelId []*big.Int) (event.Subscription, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SentinelActiveSet", sentinelIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSentinelActiveSet)
				if err := _ClueEntities.contract.UnpackLog(event, "SentinelActiveSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSentinelActiveSet is a log parse operation binding the contract event 0xee005de85eb30512cdcf0830ff06248c436dcfe8c089aef5323850ed862535ab.
//
// Solidity: event SentinelActiveSet(uint256 indexed sentinelId, bool active)
func (_ClueEntities *ClueEntitiesFilterer) ParseSentinelActiveSet(log types.Log) (*ClueEntitiesSentinelActiveSet, error) {
	event := new(ClueEntitiesSentinelActiveSet)
	if err := _ClueEntities.contract.UnpackLog(event, "SentinelActiveSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSentinelAuthorizerSetIterator is returned from FilterSentinelAuthorizerSet and is used to iterate over the raw logs and unpacked data for SentinelAuthorizerSet events raised by the ClueEntities contract.
type ClueEntitiesSentinelAuthorizerSetIterator struct {
	Event *ClueEntitiesSentinelAuthorizerSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSentinelAuthorizerSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSentinelAuthorizerSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSentinelAuthorizerSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSentinelAuthorizerSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSentinelAuthorizerSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSentinelAuthorizerSet represents a SentinelAuthorizerSet event raised by the ClueEntities contract.
type ClueEntitiesSentinelAuthorizerSet struct {
	PreviousAuthorizer common.Address
	NewAuthorizer      common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterSentinelAuthorizerSet is a free log retrieval operation binding the contract event 0x2a993d4e871d073b9f4666033ce39824e9c27550b82c6bcc87f9d0d5e44ed5d6.
//
// Solidity: event SentinelAuthorizerSet(address indexed previousAuthorizer, address indexed newAuthorizer)
func (_ClueEntities *ClueEntitiesFilterer) FilterSentinelAuthorizerSet(opts *bind.FilterOpts, previousAuthorizer []common.Address, newAuthorizer []common.Address) (*ClueEntitiesSentinelAuthorizerSetIterator, error) {

	var previousAuthorizerRule []interface{}
	for _, previousAuthorizerItem := range previousAuthorizer {
		previousAuthorizerRule = append(previousAuthorizerRule, previousAuthorizerItem)
	}
	var newAuthorizerRule []interface{}
	for _, newAuthorizerItem := range newAuthorizer {
		newAuthorizerRule = append(newAuthorizerRule, newAuthorizerItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SentinelAuthorizerSet", previousAuthorizerRule, newAuthorizerRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSentinelAuthorizerSetIterator{contract: _ClueEntities.contract, event: "SentinelAuthorizerSet", logs: logs, sub: sub}, nil
}

// WatchSentinelAuthorizerSet is a free log subscription operation binding the contract event 0x2a993d4e871d073b9f4666033ce39824e9c27550b82c6bcc87f9d0d5e44ed5d6.
//
// Solidity: event SentinelAuthorizerSet(address indexed previousAuthorizer, address indexed newAuthorizer)
func (_ClueEntities *ClueEntitiesFilterer) WatchSentinelAuthorizerSet(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSentinelAuthorizerSet, previousAuthorizer []common.Address, newAuthorizer []common.Address) (event.Subscription, error) {

	var previousAuthorizerRule []interface{}
	for _, previousAuthorizerItem := range previousAuthorizer {
		previousAuthorizerRule = append(previousAuthorizerRule, previousAuthorizerItem)
	}
	var newAuthorizerRule []interface{}
	for _, newAuthorizerItem := range newAuthorizer {
		newAuthorizerRule = append(newAuthorizerRule, newAuthorizerItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SentinelAuthorizerSet", previousAuthorizerRule, newAuthorizerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSentinelAuthorizerSet)
				if err := _ClueEntities.contract.UnpackLog(event, "SentinelAuthorizerSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSentinelAuthorizerSet is a log parse operation binding the contract event 0x2a993d4e871d073b9f4666033ce39824e9c27550b82c6bcc87f9d0d5e44ed5d6.
//
// Solidity: event SentinelAuthorizerSet(address indexed previousAuthorizer, address indexed newAuthorizer)
func (_ClueEntities *ClueEntitiesFilterer) ParseSentinelAuthorizerSet(log types.Log) (*ClueEntitiesSentinelAuthorizerSet, error) {
	event := new(ClueEntitiesSentinelAuthorizerSet)
	if err := _ClueEntities.contract.UnpackLog(event, "SentinelAuthorizerSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSentinelLinkRequestAcceptedIterator is returned from FilterSentinelLinkRequestAccepted and is used to iterate over the raw logs and unpacked data for SentinelLinkRequestAccepted events raised by the ClueEntities contract.
type ClueEntitiesSentinelLinkRequestAcceptedIterator struct {
	Event *ClueEntitiesSentinelLinkRequestAccepted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSentinelLinkRequestAcceptedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSentinelLinkRequestAccepted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSentinelLinkRequestAccepted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSentinelLinkRequestAcceptedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSentinelLinkRequestAcceptedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSentinelLinkRequestAccepted represents a SentinelLinkRequestAccepted event raised by the ClueEntities contract.
type ClueEntitiesSentinelLinkRequestAccepted struct {
	Code       uint32
	SentinelId *big.Int
	OrgId      *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSentinelLinkRequestAccepted is a free log retrieval operation binding the contract event 0xce42d01b4b62e071f1b7278005978c13690345628d81b3a800596f18bee3ec71.
//
// Solidity: event SentinelLinkRequestAccepted(uint32 indexed code, uint256 indexed sentinelId, uint256 indexed orgId)
func (_ClueEntities *ClueEntitiesFilterer) FilterSentinelLinkRequestAccepted(opts *bind.FilterOpts, code []uint32, sentinelId []*big.Int, orgId []*big.Int) (*ClueEntitiesSentinelLinkRequestAcceptedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SentinelLinkRequestAccepted", codeRule, sentinelIdRule, orgIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSentinelLinkRequestAcceptedIterator{contract: _ClueEntities.contract, event: "SentinelLinkRequestAccepted", logs: logs, sub: sub}, nil
}

// WatchSentinelLinkRequestAccepted is a free log subscription operation binding the contract event 0xce42d01b4b62e071f1b7278005978c13690345628d81b3a800596f18bee3ec71.
//
// Solidity: event SentinelLinkRequestAccepted(uint32 indexed code, uint256 indexed sentinelId, uint256 indexed orgId)
func (_ClueEntities *ClueEntitiesFilterer) WatchSentinelLinkRequestAccepted(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSentinelLinkRequestAccepted, code []uint32, sentinelId []*big.Int, orgId []*big.Int) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SentinelLinkRequestAccepted", codeRule, sentinelIdRule, orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSentinelLinkRequestAccepted)
				if err := _ClueEntities.contract.UnpackLog(event, "SentinelLinkRequestAccepted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSentinelLinkRequestAccepted is a log parse operation binding the contract event 0xce42d01b4b62e071f1b7278005978c13690345628d81b3a800596f18bee3ec71.
//
// Solidity: event SentinelLinkRequestAccepted(uint32 indexed code, uint256 indexed sentinelId, uint256 indexed orgId)
func (_ClueEntities *ClueEntitiesFilterer) ParseSentinelLinkRequestAccepted(log types.Log) (*ClueEntitiesSentinelLinkRequestAccepted, error) {
	event := new(ClueEntitiesSentinelLinkRequestAccepted)
	if err := _ClueEntities.contract.UnpackLog(event, "SentinelLinkRequestAccepted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSentinelLinkRequestDeletedIterator is returned from FilterSentinelLinkRequestDeleted and is used to iterate over the raw logs and unpacked data for SentinelLinkRequestDeleted events raised by the ClueEntities contract.
type ClueEntitiesSentinelLinkRequestDeletedIterator struct {
	Event *ClueEntitiesSentinelLinkRequestDeleted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSentinelLinkRequestDeletedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSentinelLinkRequestDeleted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSentinelLinkRequestDeleted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSentinelLinkRequestDeletedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSentinelLinkRequestDeletedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSentinelLinkRequestDeleted represents a SentinelLinkRequestDeleted event raised by the ClueEntities contract.
type ClueEntitiesSentinelLinkRequestDeleted struct {
	Code       uint32
	SentinelId *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSentinelLinkRequestDeleted is a free log retrieval operation binding the contract event 0x5f58ccef439eab99c8b6a28625d0becfea71ac8e06f667b5ba6ca6cac6ffd69a.
//
// Solidity: event SentinelLinkRequestDeleted(uint32 indexed code, uint256 indexed sentinelId)
func (_ClueEntities *ClueEntitiesFilterer) FilterSentinelLinkRequestDeleted(opts *bind.FilterOpts, code []uint32, sentinelId []*big.Int) (*ClueEntitiesSentinelLinkRequestDeletedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SentinelLinkRequestDeleted", codeRule, sentinelIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSentinelLinkRequestDeletedIterator{contract: _ClueEntities.contract, event: "SentinelLinkRequestDeleted", logs: logs, sub: sub}, nil
}

// WatchSentinelLinkRequestDeleted is a free log subscription operation binding the contract event 0x5f58ccef439eab99c8b6a28625d0becfea71ac8e06f667b5ba6ca6cac6ffd69a.
//
// Solidity: event SentinelLinkRequestDeleted(uint32 indexed code, uint256 indexed sentinelId)
func (_ClueEntities *ClueEntitiesFilterer) WatchSentinelLinkRequestDeleted(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSentinelLinkRequestDeleted, code []uint32, sentinelId []*big.Int) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SentinelLinkRequestDeleted", codeRule, sentinelIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSentinelLinkRequestDeleted)
				if err := _ClueEntities.contract.UnpackLog(event, "SentinelLinkRequestDeleted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSentinelLinkRequestDeleted is a log parse operation binding the contract event 0x5f58ccef439eab99c8b6a28625d0becfea71ac8e06f667b5ba6ca6cac6ffd69a.
//
// Solidity: event SentinelLinkRequestDeleted(uint32 indexed code, uint256 indexed sentinelId)
func (_ClueEntities *ClueEntitiesFilterer) ParseSentinelLinkRequestDeleted(log types.Log) (*ClueEntitiesSentinelLinkRequestDeleted, error) {
	event := new(ClueEntitiesSentinelLinkRequestDeleted)
	if err := _ClueEntities.contract.UnpackLog(event, "SentinelLinkRequestDeleted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSentinelLinkRequestedIterator is returned from FilterSentinelLinkRequested and is used to iterate over the raw logs and unpacked data for SentinelLinkRequested events raised by the ClueEntities contract.
type ClueEntitiesSentinelLinkRequestedIterator struct {
	Event *ClueEntitiesSentinelLinkRequested // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSentinelLinkRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSentinelLinkRequested)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSentinelLinkRequested)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSentinelLinkRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSentinelLinkRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSentinelLinkRequested represents a SentinelLinkRequested event raised by the ClueEntities contract.
type ClueEntitiesSentinelLinkRequested struct {
	Code       uint32
	SentinelId *big.Int
	OrgId      *big.Int
	Kind       uint8
	Requester  common.Address
	Message    string
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSentinelLinkRequested is a free log retrieval operation binding the contract event 0xd76d71581efeddc77a1fccf7bcbcfaf9b6f8df4cda98bb916a6c67fed40af764.
//
// Solidity: event SentinelLinkRequested(uint32 indexed code, uint256 indexed sentinelId, uint256 indexed orgId, uint8 kind, address requester, string message)
func (_ClueEntities *ClueEntitiesFilterer) FilterSentinelLinkRequested(opts *bind.FilterOpts, code []uint32, sentinelId []*big.Int, orgId []*big.Int) (*ClueEntitiesSentinelLinkRequestedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SentinelLinkRequested", codeRule, sentinelIdRule, orgIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSentinelLinkRequestedIterator{contract: _ClueEntities.contract, event: "SentinelLinkRequested", logs: logs, sub: sub}, nil
}

// WatchSentinelLinkRequested is a free log subscription operation binding the contract event 0xd76d71581efeddc77a1fccf7bcbcfaf9b6f8df4cda98bb916a6c67fed40af764.
//
// Solidity: event SentinelLinkRequested(uint32 indexed code, uint256 indexed sentinelId, uint256 indexed orgId, uint8 kind, address requester, string message)
func (_ClueEntities *ClueEntitiesFilterer) WatchSentinelLinkRequested(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSentinelLinkRequested, code []uint32, sentinelId []*big.Int, orgId []*big.Int) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SentinelLinkRequested", codeRule, sentinelIdRule, orgIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSentinelLinkRequested)
				if err := _ClueEntities.contract.UnpackLog(event, "SentinelLinkRequested", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSentinelLinkRequested is a log parse operation binding the contract event 0xd76d71581efeddc77a1fccf7bcbcfaf9b6f8df4cda98bb916a6c67fed40af764.
//
// Solidity: event SentinelLinkRequested(uint32 indexed code, uint256 indexed sentinelId, uint256 indexed orgId, uint8 kind, address requester, string message)
func (_ClueEntities *ClueEntitiesFilterer) ParseSentinelLinkRequested(log types.Log) (*ClueEntitiesSentinelLinkRequested, error) {
	event := new(ClueEntitiesSentinelLinkRequested)
	if err := _ClueEntities.contract.UnpackLog(event, "SentinelLinkRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSentinelRegisteredIterator is returned from FilterSentinelRegistered and is used to iterate over the raw logs and unpacked data for SentinelRegistered events raised by the ClueEntities contract.
type ClueEntitiesSentinelRegisteredIterator struct {
	Event *ClueEntitiesSentinelRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSentinelRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSentinelRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSentinelRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSentinelRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSentinelRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSentinelRegistered represents a SentinelRegistered event raised by the ClueEntities contract.
type ClueEntitiesSentinelRegistered struct {
	SentinelId *big.Int
	Account    common.Address
	Kind       uint8
	Signer     [32]byte
	EmailHash  [32]byte
	Name       string
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSentinelRegistered is a free log retrieval operation binding the contract event 0xfa9ea57a362168c75ca48d908207ef3878d9c79a2951bb9b3a48946888d5b521.
//
// Solidity: event SentinelRegistered(uint256 indexed sentinelId, address indexed account, uint8 kind, bytes32 signer, bytes32 emailHash, string name)
func (_ClueEntities *ClueEntitiesFilterer) FilterSentinelRegistered(opts *bind.FilterOpts, sentinelId []*big.Int, account []common.Address) (*ClueEntitiesSentinelRegisteredIterator, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SentinelRegistered", sentinelIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSentinelRegisteredIterator{contract: _ClueEntities.contract, event: "SentinelRegistered", logs: logs, sub: sub}, nil
}

// WatchSentinelRegistered is a free log subscription operation binding the contract event 0xfa9ea57a362168c75ca48d908207ef3878d9c79a2951bb9b3a48946888d5b521.
//
// Solidity: event SentinelRegistered(uint256 indexed sentinelId, address indexed account, uint8 kind, bytes32 signer, bytes32 emailHash, string name)
func (_ClueEntities *ClueEntitiesFilterer) WatchSentinelRegistered(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSentinelRegistered, sentinelId []*big.Int, account []common.Address) (event.Subscription, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SentinelRegistered", sentinelIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSentinelRegistered)
				if err := _ClueEntities.contract.UnpackLog(event, "SentinelRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSentinelRegistered is a log parse operation binding the contract event 0xfa9ea57a362168c75ca48d908207ef3878d9c79a2951bb9b3a48946888d5b521.
//
// Solidity: event SentinelRegistered(uint256 indexed sentinelId, address indexed account, uint8 kind, bytes32 signer, bytes32 emailHash, string name)
func (_ClueEntities *ClueEntitiesFilterer) ParseSentinelRegistered(log types.Log) (*ClueEntitiesSentinelRegistered, error) {
	event := new(ClueEntitiesSentinelRegistered)
	if err := _ClueEntities.contract.UnpackLog(event, "SentinelRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSentinelResolvedIterator is returned from FilterSentinelResolved and is used to iterate over the raw logs and unpacked data for SentinelResolved events raised by the ClueEntities contract.
type ClueEntitiesSentinelResolvedIterator struct {
	Event *ClueEntitiesSentinelResolved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSentinelResolvedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSentinelResolved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSentinelResolved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSentinelResolvedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSentinelResolvedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSentinelResolved represents a SentinelResolved event raised by the ClueEntities contract.
type ClueEntitiesSentinelResolved struct {
	SentinelId *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSentinelResolved is a free log retrieval operation binding the contract event 0x61a21a69c9662202eb61fc9bba382c5e1b729708db5a92283f16849327c8d6f2.
//
// Solidity: event SentinelResolved(uint256 indexed sentinelId)
func (_ClueEntities *ClueEntitiesFilterer) FilterSentinelResolved(opts *bind.FilterOpts, sentinelId []*big.Int) (*ClueEntitiesSentinelResolvedIterator, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SentinelResolved", sentinelIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSentinelResolvedIterator{contract: _ClueEntities.contract, event: "SentinelResolved", logs: logs, sub: sub}, nil
}

// WatchSentinelResolved is a free log subscription operation binding the contract event 0x61a21a69c9662202eb61fc9bba382c5e1b729708db5a92283f16849327c8d6f2.
//
// Solidity: event SentinelResolved(uint256 indexed sentinelId)
func (_ClueEntities *ClueEntitiesFilterer) WatchSentinelResolved(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSentinelResolved, sentinelId []*big.Int) (event.Subscription, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SentinelResolved", sentinelIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSentinelResolved)
				if err := _ClueEntities.contract.UnpackLog(event, "SentinelResolved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSentinelResolved is a log parse operation binding the contract event 0x61a21a69c9662202eb61fc9bba382c5e1b729708db5a92283f16849327c8d6f2.
//
// Solidity: event SentinelResolved(uint256 indexed sentinelId)
func (_ClueEntities *ClueEntitiesFilterer) ParseSentinelResolved(log types.Log) (*ClueEntitiesSentinelResolved, error) {
	event := new(ClueEntitiesSentinelResolved)
	if err := _ClueEntities.contract.UnpackLog(event, "SentinelResolved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSentinelSignerSetIterator is returned from FilterSentinelSignerSet and is used to iterate over the raw logs and unpacked data for SentinelSignerSet events raised by the ClueEntities contract.
type ClueEntitiesSentinelSignerSetIterator struct {
	Event *ClueEntitiesSentinelSignerSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSentinelSignerSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSentinelSignerSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSentinelSignerSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSentinelSignerSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSentinelSignerSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSentinelSignerSet represents a SentinelSignerSet event raised by the ClueEntities contract.
type ClueEntitiesSentinelSignerSet struct {
	SentinelId     *big.Int
	PreviousSigner [32]byte
	NewSigner      [32]byte
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterSentinelSignerSet is a free log retrieval operation binding the contract event 0x4ce80eaa3f4ae232897ebe24a75796bd31816faf211b88f290ee37f3233d981d.
//
// Solidity: event SentinelSignerSet(uint256 indexed sentinelId, bytes32 previousSigner, bytes32 newSigner)
func (_ClueEntities *ClueEntitiesFilterer) FilterSentinelSignerSet(opts *bind.FilterOpts, sentinelId []*big.Int) (*ClueEntitiesSentinelSignerSetIterator, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SentinelSignerSet", sentinelIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSentinelSignerSetIterator{contract: _ClueEntities.contract, event: "SentinelSignerSet", logs: logs, sub: sub}, nil
}

// WatchSentinelSignerSet is a free log subscription operation binding the contract event 0x4ce80eaa3f4ae232897ebe24a75796bd31816faf211b88f290ee37f3233d981d.
//
// Solidity: event SentinelSignerSet(uint256 indexed sentinelId, bytes32 previousSigner, bytes32 newSigner)
func (_ClueEntities *ClueEntitiesFilterer) WatchSentinelSignerSet(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSentinelSignerSet, sentinelId []*big.Int) (event.Subscription, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SentinelSignerSet", sentinelIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSentinelSignerSet)
				if err := _ClueEntities.contract.UnpackLog(event, "SentinelSignerSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSentinelSignerSet is a log parse operation binding the contract event 0x4ce80eaa3f4ae232897ebe24a75796bd31816faf211b88f290ee37f3233d981d.
//
// Solidity: event SentinelSignerSet(uint256 indexed sentinelId, bytes32 previousSigner, bytes32 newSigner)
func (_ClueEntities *ClueEntitiesFilterer) ParseSentinelSignerSet(log types.Log) (*ClueEntitiesSentinelSignerSet, error) {
	event := new(ClueEntitiesSentinelSignerSet)
	if err := _ClueEntities.contract.UnpackLog(event, "SentinelSignerSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSentinelUpdatedIterator is returned from FilterSentinelUpdated and is used to iterate over the raw logs and unpacked data for SentinelUpdated events raised by the ClueEntities contract.
type ClueEntitiesSentinelUpdatedIterator struct {
	Event *ClueEntitiesSentinelUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSentinelUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSentinelUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSentinelUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSentinelUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSentinelUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSentinelUpdated represents a SentinelUpdated event raised by the ClueEntities contract.
type ClueEntitiesSentinelUpdated struct {
	SentinelId *big.Int
	Account    common.Address
	Signer     [32]byte
	EmailHash  [32]byte
	Name       string
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSentinelUpdated is a free log retrieval operation binding the contract event 0xbc162e15874d4df940fabd50543239a1cc64b8de273ad729ed48965ff0365fba.
//
// Solidity: event SentinelUpdated(uint256 indexed sentinelId, address indexed account, bytes32 signer, bytes32 emailHash, string name)
func (_ClueEntities *ClueEntitiesFilterer) FilterSentinelUpdated(opts *bind.FilterOpts, sentinelId []*big.Int, account []common.Address) (*ClueEntitiesSentinelUpdatedIterator, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SentinelUpdated", sentinelIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSentinelUpdatedIterator{contract: _ClueEntities.contract, event: "SentinelUpdated", logs: logs, sub: sub}, nil
}

// WatchSentinelUpdated is a free log subscription operation binding the contract event 0xbc162e15874d4df940fabd50543239a1cc64b8de273ad729ed48965ff0365fba.
//
// Solidity: event SentinelUpdated(uint256 indexed sentinelId, address indexed account, bytes32 signer, bytes32 emailHash, string name)
func (_ClueEntities *ClueEntitiesFilterer) WatchSentinelUpdated(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSentinelUpdated, sentinelId []*big.Int, account []common.Address) (event.Subscription, error) {

	var sentinelIdRule []interface{}
	for _, sentinelIdItem := range sentinelId {
		sentinelIdRule = append(sentinelIdRule, sentinelIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SentinelUpdated", sentinelIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSentinelUpdated)
				if err := _ClueEntities.contract.UnpackLog(event, "SentinelUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSentinelUpdated is a log parse operation binding the contract event 0xbc162e15874d4df940fabd50543239a1cc64b8de273ad729ed48965ff0365fba.
//
// Solidity: event SentinelUpdated(uint256 indexed sentinelId, address indexed account, bytes32 signer, bytes32 emailHash, string name)
func (_ClueEntities *ClueEntitiesFilterer) ParseSentinelUpdated(log types.Log) (*ClueEntitiesSentinelUpdated, error) {
	event := new(ClueEntitiesSentinelUpdated)
	if err := _ClueEntities.contract.UnpackLog(event, "SentinelUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSignerAddedIterator is returned from FilterSignerAdded and is used to iterate over the raw logs and unpacked data for SignerAdded events raised by the ClueEntities contract.
type ClueEntitiesSignerAddedIterator struct {
	Event *ClueEntitiesSignerAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSignerAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSignerAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSignerAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSignerAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSignerAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSignerAdded represents a SignerAdded event raised by the ClueEntities contract.
type ClueEntitiesSignerAdded struct {
	OrgId  *big.Int
	Signer [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSignerAdded is a free log retrieval operation binding the contract event 0x770f4046d493d83145f902e1d3a3b07839b9d102b0f63a294f3c264be338002f.
//
// Solidity: event SignerAdded(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterSignerAdded(opts *bind.FilterOpts, orgId []*big.Int, signer [][32]byte, sender []common.Address) (*ClueEntitiesSignerAddedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SignerAdded", orgIdRule, signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSignerAddedIterator{contract: _ClueEntities.contract, event: "SignerAdded", logs: logs, sub: sub}, nil
}

// WatchSignerAdded is a free log subscription operation binding the contract event 0x770f4046d493d83145f902e1d3a3b07839b9d102b0f63a294f3c264be338002f.
//
// Solidity: event SignerAdded(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchSignerAdded(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSignerAdded, orgId []*big.Int, signer [][32]byte, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SignerAdded", orgIdRule, signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSignerAdded)
				if err := _ClueEntities.contract.UnpackLog(event, "SignerAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSignerAdded is a log parse operation binding the contract event 0x770f4046d493d83145f902e1d3a3b07839b9d102b0f63a294f3c264be338002f.
//
// Solidity: event SignerAdded(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseSignerAdded(log types.Log) (*ClueEntitiesSignerAdded, error) {
	event := new(ClueEntitiesSignerAdded)
	if err := _ClueEntities.contract.UnpackLog(event, "SignerAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueEntitiesSignerBreachedIterator is returned from FilterSignerBreached and is used to iterate over the raw logs and unpacked data for SignerBreached events raised by the ClueEntities contract.
type ClueEntitiesSignerBreachedIterator struct {
	Event *ClueEntitiesSignerBreached // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueEntitiesSignerBreachedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesSignerBreached)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueEntitiesSignerBreached)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueEntitiesSignerBreachedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesSignerBreachedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesSignerBreached represents a SignerBreached event raised by the ClueEntities contract.
type ClueEntitiesSignerBreached struct {
	OrgId  *big.Int
	Signer [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSignerBreached is a free log retrieval operation binding the contract event 0x4e8cd433497908dcc5739a29549740ad020f448f4eed1f2fe0c283af8b8f1a78.
//
// Solidity: event SignerBreached(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterSignerBreached(opts *bind.FilterOpts, orgId []*big.Int, signer [][32]byte, sender []common.Address) (*ClueEntitiesSignerBreachedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "SignerBreached", orgIdRule, signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesSignerBreachedIterator{contract: _ClueEntities.contract, event: "SignerBreached", logs: logs, sub: sub}, nil
}

// WatchSignerBreached is a free log subscription operation binding the contract event 0x4e8cd433497908dcc5739a29549740ad020f448f4eed1f2fe0c283af8b8f1a78.
//
// Solidity: event SignerBreached(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchSignerBreached(opts *bind.WatchOpts, sink chan<- *ClueEntitiesSignerBreached, orgId []*big.Int, signer [][32]byte, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "SignerBreached", orgIdRule, signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesSignerBreached)
				if err := _ClueEntities.contract.UnpackLog(event, "SignerBreached", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSignerBreached is a log parse operation binding the contract event 0x4e8cd433497908dcc5739a29549740ad020f448f4eed1f2fe0c283af8b8f1a78.
//
// Solidity: event SignerBreached(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseSignerBreached(log types.Log) (*ClueEntitiesSignerBreached, error) {
	event := new(ClueEntitiesSignerBreached)
	if err := _ClueEntities.contract.UnpackLog(event, "SignerBreached", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
