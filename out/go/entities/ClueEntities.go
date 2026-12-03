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
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"adminDelay\",\"type\":\"uint48\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"name\":\"AccessControlEnforcedDefaultAdminDelay\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AccessControlEnforcedDefaultAdminRules\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"defaultAdmin\",\"type\":\"address\"}],\"name\":\"AccessControlInvalidDefaultAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"CallerNotSentinel\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CannotRemoveLastOrgAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"CodeSentinelAlreadyAdded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"CodeSentinelNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidLinkMessage\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"InvalidOrganisation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"InvalidOrganisationSigner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"InvalidOrganisationStatus\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelAuthorizer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelDescription\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"}],\"name\":\"InvalidSentinelKind\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelName\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSentinelSigner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSigner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"adminRole\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"MissingOrgRole\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOrgAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotSentinelAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotSentinelAuthorizer\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"OrgSignerNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"OrganisationNotActive\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"OrganisationNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"OrganisationSignerAlreadyAdded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"RoleAlreadyLocked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"RoleLocked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"RoleNotLocked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SentinelAccountMustBeCaller\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"SentinelAccountNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"SentinelAccountTaken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"requestedKind\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"sentinelKind\",\"type\":\"uint8\"}],\"name\":\"SentinelKindMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelLinkAlreadyRequested\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelLinkRequestNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"SentinelNameTaken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelNotActive\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"SentinelSignerTaken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"name\":\"SentinelStillLinked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"name\":\"SentinelStillRequested\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"UnauthorizedOrgRole\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CodeSentinelLinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CodeSentinelUnlinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"DefaultAdminDelayChangeCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"effectSchedule\",\"type\":\"uint48\"}],\"name\":\"DefaultAdminDelayChangeScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"DefaultAdminTransferCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"acceptSchedule\",\"type\":\"uint48\"}],\"name\":\"DefaultAdminTransferScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"adminRole\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleAdminSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleLocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleUnlocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgSignerBreached\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"OrganisationCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationSignerAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationStatusSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"flag\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationVerificationFlagSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousAccount\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAccount\",\"type\":\"address\"}],\"name\":\"SentinelAccountTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"SentinelActiveSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousAuthorizer\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAuthorizer\",\"type\":\"address\"}],\"name\":\"SentinelAuthorizerSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"SentinelLinkRequestAccepted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelLinkRequestDeleted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"requester\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"name\":\"SentinelLinkRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"SentinelRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"SentinelResolved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"previousSigner\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"newSigner\",\"type\":\"bytes32\"}],\"name\":\"SentinelSignerSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"SentinelUpdated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"acceptSentinelLink\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint8\",\"name\":\"kindMask\",\"type\":\"uint8\"}],\"name\":\"activeLinkedSentinelsOf\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"result\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"addOrganisationSigner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"archiveOrganisation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"authorizer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"beginDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cancelDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"}],\"name\":\"changeDefaultAdminDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"clearCodeSentinelLinks\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"createOrganisation\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdminDelay\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdminDelayIncreaseWait\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"deleteSentinelLinkRequest\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasOrgRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"isCodeSentinel\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"isSentinelActive\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"isSentinelLinked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"linkedCodesOf\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"linkedSentinelsOf\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"listSentinels\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"lockOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"markOrgSignerBreached\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"myLinkedCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"mySentinelLinkRequests\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"requester\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"internalType\":\"structIClueSentinel.SentinelLinkRequest[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"offset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"mySentinelLinkRequests\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"requester\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"internalType\":\"structIClueSentinel.SentinelLinkRequest[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"orgSignerExists\",\"outputs\":[{\"internalType\":\"enumIClueOrganisation.OrgSignerStatus\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"organisationOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"id\",\"type\":\"uint64\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"verificationFlag\",\"type\":\"uint32\"}],\"internalType\":\"structIClueOrganisation.Organisation\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"organisationSignersOf\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingDefaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingDefaultAdminDelay\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"},{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"registerSentinel\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"sentinel\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"name\":\"requestSentinelLink\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"resolveSentinel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollbackDefaultAdminDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"sentinelIdByAccount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"sentinelIdByName\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"sentinelIdBySigner\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"sentinelKindOnCode\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"sentinelLinkCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sentinel\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"offset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"sentinelLinkRequestsOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"requester\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"internalType\":\"structIClueSentinel.SentinelLinkRequest[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sentinel\",\"type\":\"address\"}],\"name\":\"sentinelLinkRequestsOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"requester\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"message\",\"type\":\"string\"}],\"internalType\":\"structIClueSentinel.SentinelLinkRequest[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"sentinelOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"}],\"internalType\":\"structIClueSentinel.Sentinel\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"adminRole\",\"type\":\"bytes32\"}],\"name\":\"setOrgRoleAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"setOrganisationStatus\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"flag\",\"type\":\"uint32\"}],\"name\":\"setOrganisationVerificationFlag\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"active\",\"type\":\"bool\"}],\"name\":\"setSentinelActive\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"setSentinelSigner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"id\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalOrganisation\",\"outputs\":[{\"internalType\":\"uint248\",\"name\":\"\",\"type\":\"uint248\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSentinel\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newAuthorizer\",\"type\":\"address\"}],\"name\":\"transferAuthorizer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"newAccount\",\"type\":\"address\"}],\"name\":\"transferSentinelAccount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"}],\"name\":\"unlinkSentinel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"unlockOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"}],\"name\":\"updateOrganisation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"sentinelId\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"}],\"name\":\"updateSentinel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x6080346200010357601f6200582e38819003918201601f19168301916001600160401b0383118484101762000108578084926040948552833981010312620001035780516001600160a01b038082169290919083820362000103576020015165ffffffffffff8116810362000103578315620000ea57600180546001600160d01b031660d09290921b6001600160d01b031916919091179055600254918216620000d8576001600160a01b03199182168317600255620000bf906200011e565b50600a541617600a5560405161567e9081620001b08239f35b604051631fe1e13d60e11b8152600490fd5b604051636116401160e11b815260006004820152602490fd5b600080fd5b634e487b7160e01b600052604160045260246000fd5b6001600160a01b031660008181527fad3228b676f7d3cd4284a5443f17f1962b36e491b30a40b2405849e597ba5fb5602052604081205490919060ff16620001ab57818052816020526040822081835260205260408220600160ff1982541617905533917f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d8180a4600190565b509056fe608080604052600436101561001357600080fd5b60003560e01c90816301ffc9a714613c3e57508063022d63fb14613c2057806305c4a7cd14613bf457806305cb548814613bc757806307a476f4146136b45780630aa6220b146136205780630ef21589146135f45780630fae75481461357357806311d66e53146132b15780631266fbae1461327757806317d9f9da14612fe857806319eb78c214612ead578063248a9ca314612e7e57806328c291ad1461288d5780632f2ff15d1461284857806332e7ecde1461270e57806336568abe14612622578063385f8581146124cc5780633b026931146124ad5780634212ed55146123c7578063484759281461234457806352cd18461461226e5780635a70b23e146120c657806361a051141461208c57806361ae4aac14611f54578063634e93da14611e7b578063649a5ec714611cfe5780636665622014611c1d5780636d6646f014611bc4578063737315b414611b62578063767389101461167b57806378c7c8b41461154c5780637cc60f06146115305780638406e8d21461146d57806384ef8ffc146113f8578063852e86ab146114215780638da5cb5b146113f85780638f2863e61461138057806391d148541461133357806391d2232c1461117e578063a1eda53c1461111b578063a217fddf146110ff578063a4dec55c1461107a578063a718636714610fb8578063aedeb0a314610f94578063b9c58cb614610f6a578063ba39702814610f27578063be7f364414610ef5578063c22240e214610dee578063c36eac1814610da0578063c447085714610d62578063c73c971b14610940578063cb64a0a91461086b578063cc300af51461083f578063cc8463c814610814578063cefc142914610741578063cf6eefb714610706578063d09edf31146106dd578063d547741f14610684578063d602b9fd14610621578063d946aeaa146105f3578063e0b79e09146104cb578063e70b90101461049a578063ead8e8511461047c578063ebc29b4b1461035a578063f05bf3911461032e5763f72951691461030057600080fd5b34610329576000366003190112610329576004546040516001600160f81b039091168152602090f35b600080fd5b346103295760003660031901126103295761035661034a6146b4565b60405191829182613ea9565b0390f35b34610329576020806003193601126103295760043561037881614801565b806000526005825260406000207f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc90816000528352604060002033600052835260ff6040600020541615610458575060005260088152604060002060405190818382549182815201908192600052846000209060005b8682821061044457868661040482880383613f72565b604051928392818401908285525180915260408401929160005b82811061042d57505050500390f35b83518552869550938101939281019260010161041e565b8354855290930192600192830192016103ee565b6064925060405191636a2ec10960e01b835260048301526024820152336044820152fd5b34610329576000366003190112610329576020601154604051908152f35b3461032957602036600319011261032957600435600052600d602052602060ff604060002054166040519015158152f35b34610329576040366003190112610329576004356104e7613cf5565b33600052600f60205281604060002054036105d35781600052600c6020526040600020918254156105bb576001600160a01b039182169283156105a95783600052600f60205260406000205461059057600301918254169182600052600f6020526000604081205583600052816040600020558360018060a01b03198254161790557fb7d944f9db3b6dcfc6376671bc08a595fe11e3b0878030a000be08df103a280f600080a4005b60405163df1a0ee960e01b815260048101859052602490fd5b6040516329b3e46760e21b8152600490fd5b60249060405190631df1207360e31b82526004820152fd5b60405163ba2635f960e01b8152806105ef3385600484016141e4565b0390fd5b3461032957604036600319011261032957610356610615602435600435614687565b60405191829182613d53565b346103295760003660031901126103295761063a614834565b65ffffffffffff610649614668565b90508160d01b600154166001551661065d57005b7f8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109600080a1005b34610329576040366003190112610329576004356106a0613cf5565b81156106cb57816106c99260005260006020526106c460016040600020015461487a565b61520d565b005b604051631fe1e13d60e11b8152600490fd5b3461032957600036600319011261032957600a546040516001600160a01b039091168152602090f35b3461032957600036600319011261032957604065ffffffffffff610728614668565b83516001600160a01b0390921682529091166020820152f35b346103295760003660031901126103295761075a614668565b506001600160a01b0390811633036107fc5765ffffffffffff61077b614668565b909116801580156107f2575b6107da5750600280546001600160a01b03198082169092556107aa90841661553b565b50600254908382166106cb576107c7938316911617600255615444565b50600180546001600160d01b0319169055005b602490604051906319ca5ebb60e01b82526004820152fd5b5042811015610787565b604051636116401160e11b8152336004820152602490fd5b3461032957600036600319011261032957602061082f61462f565b65ffffffffffff60405191168152f35b346103295760203660031901126103295760043560005260166020526020604060002054604051908152f35b3461032957604036600319011261032957610884613e30565b60243563ffffffff8216600052601760205260406000208160005260205260406000205481151580610929575b8115159182610915575b5015908161090c575b50806108f7575b6108d8576106c991614e79565b60405163ba2635f960e01b81529081906105ef903390600484016141e4565b50600a546001600160a01b03163314156108cb565b905015836108c4565b61092291925033906150d8565b90846108bb565b5033600052600f60205281604060002054146108b1565b346103295760a0366003190112610329576024356001600160401b03811161032957610970903690600401613e03565b6044356001600160401b0381116103295761098f903690600401613e03565b9033600052600f60205260043560406000205403610d4457600435600052600c602052604060002091825415610d2b5760643515610d19576101008111610d07576109da84866149de565b6109e5368587614014565b6020815191012080600052600e6020526040600020548015159081610cfa575b50610cd75760643560005260106020526040600020548015159081610cca575b50610cb057610a36600185016141fd565b60208151910120600052600e6020526000604081205560005260043560406000205560048301546000526010602052600060408120556064356000526004356040600020556001600160401b038411610c2257610aa384610a9a600186015461407b565b600186016140cc565b600084601f8111600114610c435780610ac492600091610c38575b50614113565b60018401555b60028301916001600160401b038211610c2257610af182610aeb855461407b565b856140cc565b600090601f8311600114610b9457827fbc162e15874d4df940fabd50543239a1cc64b8de273ad729ed48965ff0365fba9593610b849593610b3b93600092610b89575b5050614113565b90555b60643560048201556084356005820155600360018060a01b039101541693604051918291606435835260843560208401526060604084015260043595606084019161404b565b0390a3005b013590508980610b34565b601f198316918460005260206000209260005b818110610c0a57509260019285927fbc162e15874d4df940fabd50543239a1cc64b8de273ad729ed48965ff0365fba9896610b84989610610bf0575b505050811b019055610b3e565b0135600019600384901b60f8161c19169055888080610be3565b91936020600181928787013581550195019201610ba7565b634e487b7160e01b600052604160045260246000fd5b905087013588610abe565b506001840160005260206000209060005b601f1987168110610c98575085601f19811610610c7e575b5050600184811b016001840155610aca565b860135600019600387901b60f8161c191690558580610c6c565b9091602060018192858b013581550193019101610c54565b604051637469d4d360e01b81526064356004820152602490fd5b9050600435141587610a25565b60405163670492cb60e01b815260206004820152806105ef60248201888a61404b565b9050600435141587610a05565b60405163b3556f7760e01b8152600490fd5b604051634b9fc77760e11b8152600490fd5b6024604051631df1207360e31b81526004356004820152fd5b60405163ba2635f960e01b8152806105ef33600480359084016141e4565b346103295760403660031901126103295760043560243580151581036103295733600052600f60205281604060002054036105d3576106c9916145a1565b3461032957602036600319011261032957610db9613e30565b33600052600f6020526040600020548015610dd7576106c991614c17565b604051621a36dd60e91b8152336004820152602490fd5b3461032957610dfc36613eeb565b610e0582614801565b81600052600560205260406000206000805260205260406000203360005260205260ff6040600020541615610ecf57610e3d82614ad8565b8015610eb057610e4d818361508c565b610e9157816000526008602052610e688160406000206143b4565b33917f6a609b983356435edbf5f72ff3239970c0b88d9299c32464d5a36e78dad6aefa600080a4005b60405163a56a26ef60e01b815260048101929092526024820152604490fd5b6040516331c4c79360e21b815260048101929092526024820152604490fd5b604051636a2ec10960e01b81526004810183905260006024820152336044820152606490fd5b34610329576040366003190112610329576020610f1c610f13613e30565b60243590614f72565b60ff60405191168152f35b346103295760403660031901126103295763ffffffff610f45613e30565b1660005260136020526020610f60602435604060002061542f565b6040519015158152f35b34610329576020610f83610f7d36613eeb565b9061455d565b60405190610f9081613f01565b8152f35b3461032957602036600319011261032957610356610615610fb3613cdf565b6144dd565b3461032957610fc636613eeb565b610fcf82614801565b81600052600560205260406000206000805260205260406000203360005260205260ff6040600020541615610ecf57611008818361508c565b1561105b578160005260096020526040600020816000526020526040600020600160ff1982541617905533917fc68857047dab2fc67a80036ade1f79af15b0915c70029c7481eef67ff8e067ba600080a4005b60405163125a9da960e31b815260048101929092526024820152604490fd5b3461032957600036600319011261032957604051601180548083526000918252602080840193927f31ecc21a745e3968a04e9570e4425bc18fa8019c68028196b546d1669c200c6892915b8282106110e857610356856110dc81890382613f72565b60405191829182613e6d565b8354865294850194600193840193909101906110c5565b3461032957600036600319011261032957602060405160008152f35b34610329576000366003190112610329576002548060d01c9081151580611174575b1561116a5760a01c65ffffffffffff165b6040805165ffffffffffff928316815292909116602083015290f35b505060008061114e565b504282101561113d565b346103295761118c36613e43565b9161119681614801565b806000526020600581526040600020836000528152604060002090600182015491600019928381146113155780611310575060005b84600052600583526040600020816000528352604060002033600052835260ff60406000205416156112f057506001600160a01b0386166000818152828452604090205490969060ff1661121b57005b8515611262575b507f5ec7f1c04aca4288b6c9dc916fa87ed1f6a2ac2e31bcdd0ba0eca7486abda4349250856000528152604060002060ff198154169055604051338152a4005b8460005260078352600160406000205411156112d25750836000526007825260406000209283549081019081116112bc577f5ec7f1c04aca4288b6c9dc916fa87ed1f6a2ac2e31bcdd0ba0eca7486abda434935586611222565b634e487b7160e01b600052601160045260246000fd5b604051635c8bb54760e11b81529081906105ef9087600484016141e4565b60405163387751e760e11b81529081906105ef9033908860048501614126565b6111cb565b6044858760405191630b251bfb60e01b835260048301526024820152fd5b346103295760403660031901126103295761134c613cf5565b600435600052600060205260406000209060018060a01b0316600052602052602060ff604060002054166040519015158152f35b34610329576020806003193601126103295763ffffffff61139f613e30565b1660005260136020526040600020906040519081602084549182815201936000526020600020916000905b8282106113e157610356856110dc81890382613f72565b8354865294850194600193840193909101906113ca565b34610329576000366003190112610329576002546040516001600160a01b039091168152602090f35b346103295761142f36613e43565b91600052600560205260406000209060005260205260406000209060018060a01b0316600052602052602060ff604060002054166040519015158152f35b346103295761147b36613eeb565b61148482614801565b81600052600560205260406000206000805260205260406000203360005260205260ff6040600020541615610ecf5781600052600560205260406000208160005260205260406000206001810190600019825403611512579060026000920190815490555533917fdb34eae716ee0fb72cbe7812fd3cf5f76fa03cd998d58ac3237c1e483171ae5b600080a4005b604484846040519163b0fadbf560e01b835260048301526024820152fd5b3461032957600036600319011261032957610356610615614452565b346103295760208060031936011261032957600435600060a060405161157181613f3c565b828152606085820152826040820152606080820152826080820152015261159781614801565b600052600681526040600020604051906115b082613f3c565b60056001600160401b03938483541684526116696115d0600185016142e9565b82860190815260ff6002860154169060408701916115ed81613f01565b82526116476115fe600388016142e9565b916060890192835260048801549760808a0198895263ffffffff9788910154169560a08a019687526040519a8b9a828c525116908a01525160c060408a015260e0890190613d2e565b915161165281613f01565b606088015251868203601f19016080880152613d2e565b925160a0850152511660c08301520390f35b34610329576080366003190112610329576004356001600160401b038111610329576116ab903690600401613e03565b906024356001600160401b038111610329576116cb903690600401613e03565b92909160643515611b50576003546001600160401b03811015611b38576116f19061406c565b928360035560045460018060f81b03600181831601169060ff60f81b16176004556040519461171f86613f3c565b6001600160401b0385168652611736368585614014565b926020870193845260016040880152611750368385614014565b60608801526044356080880152600060a08801528560005260066020526040600020936001600160401b038851166001600160401b0319865416178555518051906001600160401b038211610c22576117b9826117b0600189015461407b565b600189016140cc565b602090601f8311600114611ac6576117db929160009183611abb575050614113565b60018501555b6117fb60408801516117f281613f01565b60028601614369565b6060870151938451976001600160401b038911610c225788889661183160209b611828600387015461407b565b600387016140cc565b8a90601f8311600114611a1e579261187f837fcf73e74b7288bab90267665c283b18d770839e36e9fabd825520c31b86bf16cc9997946119f49997946119e797600092611a13575050614113565b60038301555b6080810151600483015563ffffffff60a060058094019201511663ffffffff198254161790558760005260088b526118c360643560406000206143b4565b87600052808b526040600020600080528b526040600020336000528b5260406000209060ff199160018382541617905588600052808c5260406000207f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc90816000528d526040600020336000528d52604060002060018482541617905589600052818d526040600020927fe96936c5a4ccb559e93af90724d9deaac580b12f4b2c2a3e3f7e64e7abf7393093846000528e526040600020336000528e52600160406000209182541617905589600052818d526040600020906000528c5260006001604082200155886000528b526040600020906000528a52600060016040822001558660005260078a5260016040600020556040519760808952608089019161404b565b918683038988015261404b565b92604435604082015260643560608201528033940390a3604051908152f35b015190508f80610b34565b90600385016000528b6000209160005b601f1985168110611aa15750836119f49896936119e796936001937fcf73e74b7288bab90267665c283b18d770839e36e9fabd825520c31b86bf16cc9c9a97601f19811610611a88575b505050811b016003830155611885565b015160001960f88460031b161c191690558e8080611a78565b8183015184558c9a50600190930192918d01918d01611a2e565b015190508a80610b34565b9190600187016000526020600020906000935b601f1984168510611b1d576001945083601f19811610611b04575b505050811b0160018501556117e1565b015160001960f88460031b161c19169055898080611af4565b81810151835560209485019460019093019290910190611ad9565b602490604051906310c96e2960e01b82526004820152fd5b604051632057875960e21b8152600490fd5b34610329576020366003190112610329576020611b7d613e30565b33600052600f82526040600020548015159182611ba1575b50506040519015158152f35b611bbd925063ffffffff1660005260138352604060002061542f565b8280611b95565b34610329576020366003190112610329576004356001600160401b03811161032957611bf7611bfe913690600401613e03565b3691614014565b60208151910120600052600e6020526020604060002054604051908152f35b3461032957611c2b36613eeb565b611c3482614801565b81600052600560205260406000206000805260205260406000203360005260205260ff6040600020541615610ecf578015611cdf57816000526005602052604060002081600052602052604060002060018101805460001992838214611cc257600201555533917f32022fa3904ee6d4641532bbf3e041ffe32346f5c071417eaf04ae2c18bcfe24600080a4005b604486866040519162f0830560e31b835260048301526024820152fd5b604051630b251bfb60e01b815260048101929092526024820152604490fd5b346103295760203660031901126103295765ffffffffffff6004358181169182820361032957611d2c614834565b611d35426153fd565b9281611d3f61462f565b1680821115611e47575092611d87917ff1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b9462069780808210600014611e4057505b1690615072565b906002548060d01c80611de3575b5050600280546001600160a01b031660a083901b65ffffffffffff60a01b161760d084901b6001600160d01b0319161790556040805165ffffffffffff9283168152919092166020820152a1005b421115611e1557600180546001600160d01b031660309290921b6001600160d01b0319169190911790555b8380611d95565b507f2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5600080a1611e0e565b9050611d80565b039081116112bc577ff1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b92611d879190615072565b3461032957602036600319011261032957611e94613cdf565b611e9c614834565b7f3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed66020611ed9611ecb426153fd565b611ed361462f565b90615072565b611ee1614668565b600180546001600160d01b0319166001600160a01b0390971696871760a085901b65ffffffffffff60a01b1617905565ffffffffffff91508116611f2a575b60405191168152a2005b7f8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109600080a1611f20565b34610329576020806003193601126103295760043590600060c0604051611f7a81613f21565b828152606084820152606060408201528260608201528260808201528260a0820152015281600052600c815260406000209160405190611fb982613f21565b83548252611fc9600185016142e9565b90838301918252611fdc600286016142e9565b946040840195865260018060a01b03928360038301541693606086019485526004830154916080870192835260ff600660058601549560a08a019687520154169460c088019586528751156105bb575060ff9596979861205a61206d926040519b8c9b818d5251908c01525160e060408c01526101008b0190613d2e565b9051898203601f190160608b0152613d2e565b95511660808701525160a08601525160c0850152511660e08301520390f35b34610329576020366003190112610329576001600160a01b036120ad613cdf565b16600052600f6020526020604060002054604051908152f35b346103295760208060031936011261032957600a546001600160a01b039160043591831633036122565781600052600c815260406000209283541561223d5782600052601682526040600020548061221f57508260005260198252604060002054806122015750836004916121406001600c9697016141fd565b848151910120600052600e845260006040812055600382015416600052600f835260006040812055015460005260108152600060408120556121818361524b565b5082600052600d8152604060002060ff19815416905560168152600060408120555260006006604082208281556121ba600182016142a0565b6121c6600282016142a0565b82600382015582600482015582600582015501557f61a21a69c9662202eb61fc9bba382c5e1b729708db5a92283f16849327c8d6f2600080a2005b8360449160405191630362c08760e01b835260048301526024820152fd5b836044916040519163142bd12360e31b835260048301526024820152fd5b604051631df1207360e31b815260048101849052602490fd5b604051635b1d948360e11b8152336004820152602490fd5b346103295761227c36613eeb565b33600052600f60205281604060002054036105d35781600052600c602052604060002080541561223d578115610d1957816000526010602052604060002054838115159182612339575b5050612320577f4ce80eaa3f4ae232897ebe24a75796bd31816faf211b88f290ee37f3233d981d916004604092019080825492836000526010602052600085812055816000528685600020555582519182526020820152a2005b604051637469d4d360e01b815260048101839052602490fd5b1415905083856122c6565b34610329576040366003190112610329576004356024359063ffffffff82168092036103295761237381614801565b61237b614834565b80600052600660205260056040600020018263ffffffff198254161790556040519182527ff01c788a310d04c6e2454cc1004082cda75fe6fb8cecf3fbc35a9a5d6714d0ca60203393a3005b34610329576060366003190112610329576044356024356004356123ea81614801565b806000526020600581526040600020600080528152604060002033600052815260ff6040600020541615610ecf57821561248f578160005260058152604060002083600052815260016040600020016000198154146124715790847f43742a101bac9bccb292ef33a868fd0e7744471bd7bc8a5729c40ebfd66810ff9255604051338152a4005b6044838560405191630b251bfb60e01b835260048301526024820152fd5b5060449160405191630b251bfb60e01b835260048301526024820152fd5b346103295760203660031901126103295761035661034a600435614fdb565b34610329576040366003190112610329576124e5613e30565b60243560ff9160ff8216808303610329576124ff836149c3565b1561260a575063ffffffff8116600052602092601360205260406000209360405180958691602082549182815201916000526020600020936000905b8282106125f05750505061255192500385613f72565b61255b84516141b2565b9060009060005b86518110156125ad57806125786001928961419e565b518388612585838a614f72565b1616612593575b5001612562565b6125a661259f8661406c565b958761419e565b528861258c565b50506125b8816141b2565b9160005b8281106125d157604051806103568682613e6d565b806125de6001928461419e565b516125e9828761419e565b52016125bc565b855484526001958601958a9550938101939091019061253b565b6024906040519063f3cdd0c360e01b82526004820152fd5b346103295760403660031901126103295760043561263e613cf5565b8115806126f7575b612676575b336001600160a01b03821603612664576106c99161520d565b60405163334bd91960e11b8152600490fd5b61267e614668565b906001600160a01b0316158015906126e7575b80156126d5575b6126b457506001805465ffffffffffff60a01b1916905561264b565b6040516319ca5ebb60e01b815265ffffffffffff9091166004820152602490fd5b504265ffffffffffff82161015612698565b5065ffffffffffff811615612691565b506002546001600160a01b03828116911614612646565b346103295760208060031936011261032957612728613e30565b600a549091906001600160a01b031633036122565763ffffffff8216908160005260138152604060002090604051808383829554938481520190600052836000209260005b858282106128325750505061278492500383613f72565b60005b82518110156127ad57806127a76127a06001938661419e565b5187614e79565b01612787565b848285600052601581526040600020906040518092839183825491828152019160005283600020936000905b828210612818575050506127ef92500382613f72565b60005b81518110156106c9578061281261280b6001938561419e565b5185614c17565b016127f2565b8554845260019586019587955093810193909101906127d9565b855484526001958601958895509301920161276d565b3461032957604036600319011261032957600435612864613cf5565b81156106cb57816106c992600052600060205261288860016040600020015461487a565b6154c2565b346103295760a0366003190112610329576128a6613e30565b6044356001600160a01b038116908190036103295760ff6064351660643503610329576084356001600160401b038111610329576128e8903690600401613e03565b906128f5336024356150d8565b15612e6057604051631e31f22d60e21b81526024356004820152600081602481305afa8015612e5457600090612d74575b60409150016001815161293881613f01565b61294181613f01565b03612d41575063ffffffff841615612d2f5761295e6064356149c3565b15612d12576101008211612d005782156105a95782600052600f602052604060002054928315612ce8575082600052600d60205260ff6040600020541615612ccf5782600052600c60205260066040600020015460ff6064351660ff82606435161603612ca8575063ffffffff841660005260136020526129e383604060002061542f565b612c8c5782600052601a602052604060002063ffffffff8516600052602052604060002054612c70578260005260196020526040600020604051612a2681613f3c565b63ffffffff861681526020810190602435825260408101908682526060810160ff60643516815260808201338152612a5f368989614014565b9360a084019485528654600160401b811015610c2257806001612a85920189558861416c565b969096612c5a5763ffffffff612ad195511663ffffffff1988541617875551600187015551600286015560ff6003860192511660ff1983541617825560018060a01b0390511690614b2b565b518051906001600160401b038211610c2257612afd82612af4600486015461407b565b600486016140cc565b602090601f8311600114612bc357612b4983612bb396947fd76d71581efeddc77a1fccf7bcbcfaf9b6f8df4cda98bb916a6c67fed40af764989694600494600092612bb8575050614113565b9101555b5485600052601a602052604060002063ffffffff88166000526020526040600020556015602052612b828560406000206151dd565b5060405191829160ff6064351683523360208401526060604084015263ffffffff602435981695606084019161404b565b0390a4005b015190508c80610b34565b906004840160005260206000209160005b601f1985168110612c425750837fd76d71581efeddc77a1fccf7bcbcfaf9b6f8df4cda98bb916a6c67fed40af764979593600493600193612bb39997601f19811610612c29575b505050811b01910155612b4d565b015160001960f88460031b161c191690558b8080612c1b565b91926020600181928685015181550194019201612bd4565b634e487b7160e01b600052600060045260246000fd5b604051632e2a94f360e21b8152806105ef858760048401614147565b604051630ed3358760e11b8152806105ef858760048401614147565b604051633194a35d60e21b815260ff60643581166004830152919091166024820152604490fd5b604051631a85295d60e21b815260048101849052602490fd5b6024906040519063fac650c760e01b82526004820152fd5b6040516323fec20760e21b8152600490fd5b60405163f3cdd0c360e01b815260643560ff166004820152602490fd5b6040516379390be560e01b8152600490fd5b60449051612d4e81613f01565b604051630cb72fc560e01b8152602435600482015290612d6d81613f01565b6024820152fd5b503d806000833e612d858183613f72565b810190602081830312610329578051906001600160401b03821161032957019060c0828203126103295760405191612dbc83613f3c565b80516001600160401b038116810361032957835260208101516001600160401b0381116103295782612def918301614e37565b60208401526040810151600381101561032957604084015260608101516001600160401b0381116103295760a092612e28918301614e37565b60608401526080810151608084015201519063ffffffff821682036103295760409160a0820152612926565b6040513d6000823e3d90fd5b60405163a0d4b64f60e01b8152806105ef33602435600484016141e4565b346103295760203660031901126103295760043560005260006020526020600160406000200154604051908152f35b3461032957612ebb36613e43565b91612ec581614ad8565b80600052602060058152604060002083600052815260406000209360018501546000198114612fca5780612fc5575060005b83600052600583526040600020816000528352604060002033600052835260ff6040600020541615612fa557506001600160a01b031660008181529482526040909420805460ff811615612f4757005b60ff191660011790558215612f82575b7f85380349b6a7787969a141ed1c18a0e7ab27da2a0ba531f10c41f02b8823ab0990604051338152a4005b81600052600781526040600020908154600181018091116112bc57909155612f57565b60405163387751e760e11b81529081906105ef9033908760048501614126565b612ef7565b6044848660405191630b251bfb60e01b835260048301526024820152fd5b346103295760208060031936011261032957613002613e30565b33600052600f8252604060002054908115610dd75781600052600d835260ff604060002054161561325e5781600052601a835260406000209063ffffffff811691826000528452604060002054801561324257836000526019855260406000209060001981019081116112bc576130789161416c565b5093600360018601549501549160ff83169285600052600c83528360ff600660406000200154809316160361321d57506130b28582614c17565b84600052600c82526040600020908154156132045785600052600d835260ff60406000205416156131eb5784600052601383526130f38660406000206151dd565b156131cc575083600052601782526040600020856000528252856040600020558360005260188252604060002085600052825260406000208360ff19825416179055601682526040600020805490600182018092116112bc578794879487947f483b1091fbd61c23ee153d36a5906dd9ff9dca23e9c492dd9e2d52881b63d6aa9460409455866000526014825261318d86856000206151dd565b506003015483519283526001600160a01b031690820152a47fce42d01b4b62e071f1b7278005978c13690345628d81b3a800596f18bee3ec71600080a4005b604051630ed3358760e11b81529081906105ef90889060048401614147565b604051631a85295d60e21b815260048101879052602490fd5b604051631df1207360e31b815260048101879052602490fd5b604051633194a35d60e21b815260ff8581166004830152919091166024820152604490fd5b604051633a7c9a7360e01b8152806105ef868560048401614147565b604051631a85295d60e21b815260048101839052602490fd5b3461032957604036600319011261032957600435602435600381101561032957816132a46106c993614801565b6132ac614834565b614913565b34610329576080366003190112610329576001600160401b03600435602435828111610329576132e5903690600401613e03565b9092604435818111610329576132ff903690600401613e03565b906064359561330d86614801565b85600052602093600585526040600020600080528552604060002033600052855260ff604060002054161561354d5761334587614ad8565b86600052600685526040600020600191828201818911610c22576133738961336d835461407b565b836140cc565b600089601f81116001146134e85780613393926000916134dd5750614113565b90555b60038201908611610c225789926133b7876133b1845461407b565b846140cc565b600090601f881160011461344757509260046134219388969361340a8861342e9b7f41eefeabe099264a9d78666f8bf3c6571e39f069716273a0a18a9b78bd2cf8a89e9d9b9960009161343c5750614113565b90555b01556040519660608852606088019161404b565b928584039086015261404b565b9360408201528033940390a3005b905089013538610abe565b90601f1988169083600052896000209160005b8181106134c55750937f41eefeabe099264a9d78666f8bf3c6571e39f069716273a0a18a9b78bd2cf8a89b9a98969360049361342197938c61342e9d9b98106134ab575b505088811b01905561340d565b89013560001960038c901b60f8161c191690558f8061349e565b8983013584558e975092840192918b01918b0161345a565b90508701358e610abe565b50601f198a1690826000528a8a6000209260005b8c89838310613536575050501061351c575b50508389811b019055613396565b86013560001960038c901b60f8161c191690558b8061350e565b858c0135875590950194938401938e9350016134fc565b604051636a2ec10960e01b81526004810188905260006024820152336044820152606490fd5b346103295760203660031901126103295761358c613cdf565b600a54906001600160a01b03808316913383900361225657169182156135e2576001600160a01b0319168217600a557f2a993d4e871d073b9f4666033ce39824e9c27550b82c6bcc87f9d0d5e44ed5d6600080a3005b604051636c5e4ba760e01b8152600490fd5b346103295760203660031901126103295760043560005260106020526020604060002054604051908152f35b3461032957600036600319011261032957613639614834565b6002548060d01c80613657575b600280546001600160a01b03169055005b42111561368957600180546001600160d01b031660309290921b6001600160d01b0319169190911790555b8080613646565b507f2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5600080a1613682565b346103295760c0366003190112610329576004356001600160401b038111610329576136e4903690600401613e03565b6024356001600160401b03811161032957613703903690600401613e03565b60449291923560ff811681036103295760a435946001600160a01b038616860361032957336001600160a01b03871603613bb5576001600160a01b038616156105a95761374f826149c3565b15613b9a5760643515610d19576101008311610d075761376f84826149de565b61377a368583614014565b602081519101209586600052600e602052604060002054613b74576001600160a01b0381166000908152600f6020526040902054613b52576064356000526010602052604060002054610cb0576138016137d5600b5461406c565b9687600b55604051956137e787613f21565b8887526137f5368987614014565b60208801523691614014565b604085015260018060a01b0381166060850152606435608085015260843560a085015260ff831660c085015285600052600c6020526040600020968451885560208501518051906001600160401b038211610c22576138708261386760018d015461407b565b60018d016140cc565b602090601f8311600114613ae057613892929160009183613ad5575050614113565b60018901555b6040850151948551986001600160401b038a11610c22578989976138ce60209c6138c5600286015461407b565b600286016140cc565b8b90601f8311600114613a335760c060067ffa9ea57a362168c75ca48d908207ef3878d9c79a2951bb9b3a48946888d5b5219a9895613921866139f29a9760ff9d9a978e97600092613a28575050614113565b60028201555b6003810160018060a01b0360608701511660018060a01b03198254161790556080850151600482015560a085015160058201550192015116908719918282541617905588600052600d8c526001604060002091825416179055600052600e8a528660406000205560018060a01b038116600052600f8a528660406000205560643560005260108a52866040600020556139bf87615177565b506040519485941684526064358a85015260843560408501526080606085015260018060a01b031696608084019161404b565b0390a3807fee005de85eb30512cdcf0830ff06248c436dcfe8c089aef5323850ed862535ab8360405160018152a2604051908152f35b015190503880610b34565b90600284016000528c6000209160005b601f1985168110613abb575060067ffa9ea57a362168c75ca48d908207ef3878d9c79a2951bb9b3a48946888d5b5219a989560018660ff9c99968d9660c0966139f29d9a601f19811610613aa2575b505050811b016002820155613927565b015160001960f88460031b161c19169055388080613a92565b8183015184558d9b50600190930192918e01918e01613a43565b015190508b80610b34565b919060018b016000526020600020906000935b601f1984168510613b37576001945083601f19811610613b1e575b505050811b016001890155613898565b015160001960f88460031b161c191690558a8080613b0e565b81810151835560209485019460019093019290910190613af3565b60405163df1a0ee960e01b81526001600160a01b039091166004820152602490fd5b50836105ef60405192839263670492cb60e01b845260206004850152602484019161404b565b60405163f3cdd0c360e01b815260ff83166004820152602490fd5b60405163082031ab60e31b8152600490fd5b34610329576020366003190112610329576106c9600435613be781614801565b613bef614834565b6148a0565b3461032957606036600319011261032957610356610615613c13613cdf565b6044359060243590613faa565b34610329576000366003190112610329576020604051620697808152f35b34610329576020366003190112610329576004359063ffffffff60e01b821680920361032957602091630d4d665760e21b8114908115613c80575b5015158152f35b6316fd030560e11b811491508115613c9a575b5083613c79565b6318a4c3c360e11b811491508115613cb4575b5083613c93565b637965db0b60e01b811491508115613cce575b5083613cad565b6301ffc9a760e01b14905083613cc7565b600435906001600160a01b038216820361032957565b602435906001600160a01b038216820361032957565b60005b838110613d1e5750506000910152565b8181015183820152602001613d0e565b90602091613d4781518092818552858086019101613d0b565b601f01601f1916010190565b6020808201908083528351809252604092604081018260408560051b8401019601946000925b858410613d8a575050505050505090565b909192939495968580613df2600193603f198682030188528b519060c09063ffffffff835116815284830151858201528883015189820152606060ff8185015116908201526080878060a01b038185015116908201528160a080940151938201520190613d2e565b990194019401929594939190613d79565b9181601f84011215610329578235916001600160401b038311610329576020838186019501011161032957565b6004359063ffffffff8216820361032957565b60609060031901126103295760043590602435906044356001600160a01b03811681036103295790565b602090602060408183019282815285518094520193019160005b828110613e95575050505090565b835185529381019392810192600101613e87565b602090602060408183019282815285518094520193019160005b828110613ed1575050505090565b835163ffffffff1685529381019392810192600101613ec3565b6040906003190112610329576004359060243590565b60031115613f0b57565b634e487b7160e01b600052602160045260246000fd5b60e081019081106001600160401b03821117610c2257604052565b60c081019081106001600160401b03821117610c2257604052565b602081019081106001600160401b03821117610c2257604052565b90601f801991011681019081106001600160401b03821117610c2257604052565b6001600160401b038111610c225760051b60200190565b6001600160a01b03166000908152600f602052604090205491908215613fe357613fe092600052601960205260406000206146eb565b90565b505050604051613ff281613f57565b6000815290565b6001600160401b038111610c2257601f01601f191660200190565b92919261402082613ff9565b9161402e6040519384613f72565b829481845281830111610329578281602093846000960137010152565b908060209392818452848401376000828201840152601f01601f1916010190565b60001981146112bc5760010190565b90600182811c921680156140ab575b602083101461409557565b634e487b7160e01b600052602260045260246000fd5b91607f169161408a565b8181106140c0575050565b600081556001016140b5565b9190601f81116140db57505050565b614107926000526020600020906020601f840160051c83019310614109575b601f0160051c01906140b5565b565b90915081906140fa565b8160011b916000199060031b1c19161790565b90815260208101919091526001600160a01b03909116604082015260600190565b6020909392919363ffffffff60408201951681520152565b919082039182116112bc57565b8054821015614188576000526005602060002091020190600090565b634e487b7160e01b600052603260045260246000fd5b80518210156141885760209160051b010190565b906141bc82613f93565b6141c96040519182613f72565b82815280926141da601f1991613f93565b0190602036910137565b9081526001600160a01b03909116602082015260400190565b906040519182600082546142108161407b565b9081845260209460019160018116908160001461427e575060011461423f575b50505061410792500383613f72565b600090815285812095935091905b8183106142665750506141079350820101388080614230565b8554888401850152948501948794509183019161424d565b9250505061410794925060ff191682840152151560051b820101388080614230565b6142aa815461407b565b90816142b4575050565b81601f600093116001146142c6575055565b9080839182526142e5601f60208420940160051c8401600185016140b5565b5555565b906040519182600082546142fc8161407b565b9081845260209460019160018116908160001461427e575060011461432a5750505061410792500383613f72565b600090815285812095935091905b8183106143515750506141079350820101388080614230565b85548884018501529485019487945091830191614338565b9061437381613f01565b60ff80198354169116179055565b60115481101561418857601160005260206000200190600090565b80548210156141885760005260206000200190600090565b805490600160401b821015610c2257816143d69160016143ed9401815561439c565b819391549060031b91821b91600019901b19161790565b9055565b906040516143fe81613f3c565b825463ffffffff1681526001830154602082015260028301546040820152600383015460ff8116606083015260081c6001600160a01b0316608082015291829060a09061444d906004016142e9565b910152565b60003381526020600f602052604082205480156144c957825260196020526040822080549161448083613f93565b9361448e6040519586613f72565b83855291825260208083209085015b8484106144ac57505050505090565b6005836001926144bb856143f1565b81520192019301929061449d565b5050604051906144d882613f57565b815290565b6001600160a01b03166000908152600f6020908152604082205480156144c957825260196020526040822080549161451483613f93565b936145226040519586613f72565b83855291825260208083209085015b84841061454057505050505090565b60058360019261454f856143f1565b815201920193019290614531565b614567828261508c565b1561459a57600052600960205260406000209060005260205260ff6040600020541660001461459557600290565b600190565b5050600090565b9081600052600c602052604060002054156146165781600052600d60205260406000209081549015158060ff8316151514614610577fee005de85eb30512cdcf0830ff06248c436dcfe8c089aef5323850ed862535ab9260209260ff83169060ff1916179055604051908152a2565b50505050565b604051631df1207360e31b815260048101839052602490fd5b6002548060d01c801515908161465e575b50156146545760a01c65ffffffffffff1690565b5060015460d01c90565b9050421138614640565b6001546001600160a01b0381169160a09190911c65ffffffffffff1690565b9033600052600f602052604060002054918215613fe357613fe092600052601960205260406000206146eb565b33600052600f60205260406000205480156146d257613fe090614fdb565b506040516146df81613f57565b60008152600036813790565b929183548083108015906147f9575b6147e8578061470a84809361415f565b83116147d7575b505061471c81613f93565b91604061472c6040519485613f72565b828452601f1961473b84613f93565b019060005b82811061479957505050829460005b83811061475d575050505050565b808301908184116112bc5761477d6147776001938561416c565b506143f1565b614787828861419e565b52614792818761419e565b500161474f565b60209082516147a781613f3c565b600081528260008183015260008583015260606000818401526000608084015260a0830152828901015201614740565b6147e1925061415f565b8138614711565b5050509050604051613ff281613f57565b5081156146fa565b80158015614829575b6148115750565b60249060405190632f55709960e01b82526004820152fd5b50600354811161480a565b336000908152600080516020615629833981519152602052604081205460ff161561485c5750565b6044906040519063e2517d3f60e01b82523360048301526024820152fd5b80600052600060205260406000203360005260205260ff604060002054161561485c5750565b806000526006602052600260ff8160406000200154166148bf81613f01565b14614910578060005260066020526002604060002001600260ff1982541617905560405190600282527f6cd1821b5b2695a5ef3f89c394dc4f867f8830814ef9b0badb5eb781e60c18dd60203393a3565b50565b61491c82613f01565b81156149a4578060005260066020528160ff6002604060002001541661494182613f01565b61494a81613f01565b146149a057806000526006602052614969826002604060002001614369565b6040519161497681613f01565b82527f6cd1821b5b2695a5ef3f89c394dc4f867f8830814ef9b0badb5eb781e60c18dd60203393a3565b5050565b60449160405191632626b9e160e11b83526004830152612d6d81613f01565b60ff16600181101590816149d5575090565b60039150111590565b600382108015614ace575b614a6b5760005b8281106149fc57505050565b818101356001600160f81b031916606160f81b81101580614ac0575b600360fc1b8210159182614ab1575b601760f91b8114908115614aa3575b8115614a95575b5081159283614a8d575b508115614a85575b5015614a6b5781159081614a7d575b50614a6b576001016149f0565b60405163dee7956b60e01b8152600490fd5b905038614a5e565b905038614a4f565b915038614a47565b602d60f81b14905038614a3d565b605f60f81b81149150614a36565b603960f81b8111159250614a27565b50603d60f91b811115614a18565b50602082116149e9565b614ae181614801565b80600052600660205260ff60026040600020015416614aff81613f01565b60018103614b0b575050565b6044925060405191630cb72fc560e01b83526004830152612d6d81613f01565b8054610100600160a81b03191660089290921b610100600160a81b0316919091179055565b908082146149a057614b62815461407b565b906001600160401b038211610c2257614b7f82610aeb855461407b565b600090601f8311600114614bac576143ed929160009183614ba1575050614113565b015490503880610b34565b815260208082208483528183209291601f1985169083905b828210614bfe575050908460019594939210614be5575b505050811b019055565b015460001960f88460031b161c19169055388080614bdb565b8495819295850154815560018091019601940190614bc4565b60008281526020601a81526040908183209363ffffffff80821695868652835283852054918215614e19575086855260198352838520916000199182820190828211614e0557845491848301928311614df157828103614d25575b5050505081548015614d11570190614c8a828261416c565b614cfd57614cf8938893879693614cdb6004857f5f58ccef439eab99c8b6a28625d0becfea71ac8e06f667b5ba6ca6cac6ffd69a9b601597558a60018201558a60028201558a6003820155016142a0565b55838652601a815282862088875281528583812055528320615335565b5080a3565b634e487b7160e01b86526004869052602486fd5b634e487b7160e01b86526031600452602486fd5b614d48614d4083614d36868a61416c565b505416948861416c565b50918761416c565b919091614ddd57808203614d76575b505050888752601a855285872090875284528486205538808080614c72565b600481614dd5948293541663ffffffff198554161784556001810154600185015560028101546002850155614dcd600385016003830160ff81541660ff1983541617825560018060a01b03905460081c1690614b2b565b019101614b50565b388080614d57565b634e487b7160e01b8a5260048a905260248afd5b634e487b7160e01b89526011600452602489fd5b634e487b7160e01b88526011600452602488fd5b8451633a7c9a7360e01b81529081906105ef908a9060048401614147565b81601f82011215610329578051614e4d81613ff9565b92614e5b6040519485613f72565b8184526020828401011161032957613fe09160208085019101613d0b565b919063ffffffff831660009381855260209060138252604090614e9e85838920615335565b15614f565750828652601782528086208487528252858181205582865260188252808620848752825280862060ff198154169055601682528086209586546000198101908111614f42577f7608c8d2560e3c16ee716dc788d2e39b7225c0e40fc5bef4c8e66dff2b39f54b949596975585815260148352614f2185838320615335565b50858152600c83528190206003015490516001600160a01b039091168152a3565b634e487b7160e01b82526011600452602482fd5b6105ef8592519283926368b8a40760e01b845260048401614147565b63ffffffff16906000908282526013602052614f91816040842061542f565b15614fd557808252600d60205260ff60408320541615614fd55760ff928252601860205260408220908252602052600660408083205492600c602052200154161690565b50905090565b90600091825260206014602052604083209060405180928391602082549182815201918752602087209387905b8282106150585750505061501e92500382613f72565b61502881516141b2565b925b81518110156149a0578063ffffffff6150456001938561419e565b5116615051828761419e565b520161502a565b855484526001958601958795509381019390910190615008565b91909165ffffffffffff808094169116019182116112bc57565b600052600860205260406000209081549160005b8381106150b05750505050600090565b826150bb828461439c565b90549060031b1c146150cf576001016150a0565b50505050600190565b90811561459a5760405163852e86ab60e01b815260048101929092526000602483018190526001600160a01b039091166044830152602082606481305afa91821561516a57819261512857505090565b9091506020813d602011615162575b8161514460209383613f72565b8101031261515e575190811515820361515b575090565b80fd5b5080fd5b3d9150615137565b50604051903d90823e3d90fd5b6000818152601260205260408120546151d857601154600160401b8110156151c45790826151b06143d684600160409601601155614381565b905560115492815260126020522055600190565b634e487b7160e01b82526041600452602482fd5b905090565b6151e7828261542f565b61459a57806151f8836001936143b4565b80549260005201602052604060002055600190565b90613fe091801580615234575b156155b357600280546001600160a01b03191690556155b3565b506002546001600160a01b0383811691161461521a565b6000818152601260205260408120549091908015615330576000199080820181811161531c5760115490838201918211615308578181036152d4575b50505060115480156152c05781019061529f82614381565b909182549160031b1b19169055601155815260126020526040812055600190565b634e487b7160e01b84526031600452602484fd5b6152f26152e36143d693614381565b90549060031b1c928392614381565b9055845260126020526040842055388080615287565b634e487b7160e01b86526011600452602486fd5b634e487b7160e01b85526011600452602485fd5b505090565b906001820190600092818452826020526040842054908115156000146153f657600019918083018181116153e257825490848201918211614e05578181036153ad575b50505080548015614d1157820191615390838361439c565b909182549160031b1b191690555582526020526040812055600190565b6153cd6153bd6143d6938661439c565b90549060031b1c9283928661439c565b90558652846020526040862055388080615378565b634e487b7160e01b87526011600452602487fd5b5050505090565b65ffffffffffff90818111615410571690565b604490604051906306dfcc6560e41b8252603060048301526024820152fd5b60019160005201602052604060002054151590565b6001600160a01b03166000818152600080516020615629833981519152602052604081205490919060ff166154be57818052816020526040822081835260205260408220600160ff1982541617905533917f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d8180a4600190565b5090565b9060009180835282602052604083209160018060a01b03169182845260205260ff6040842054161560001461533057808352826020526040832082845260205260408320600160ff198254161790557f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d339380a4600190565b6001600160a01b03166000818152600080516020615629833981519152602052604081205490919060ff16156154be5781805281602052604082208183526020526040822060ff19815416905533917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b8180a4600190565b9060009180835282602052604083209160018060a01b03169182845260205260ff6040842054166000146153305780835282602052604083208284526020526040832060ff1981541690557ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b339380a460019056fead3228b676f7d3cd4284a5443f17f1962b36e491b30a40b2405849e597ba5fb5a2646970667358221220c630832eee7cc0ea6235cbeaa08515cbe876581116ebaf55c32009ba8eda252e64736f6c63430008180033",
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

// OrgSignerExists is a free data retrieval call binding the contract method 0xb9c58cb6.
//
// Solidity: function orgSignerExists(uint256 orgId, bytes32 signer) view returns(uint8)
func (_ClueEntities *ClueEntitiesCaller) OrgSignerExists(opts *bind.CallOpts, orgId *big.Int, signer [32]byte) (uint8, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "orgSignerExists", orgId, signer)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// OrgSignerExists is a free data retrieval call binding the contract method 0xb9c58cb6.
//
// Solidity: function orgSignerExists(uint256 orgId, bytes32 signer) view returns(uint8)
func (_ClueEntities *ClueEntitiesSession) OrgSignerExists(orgId *big.Int, signer [32]byte) (uint8, error) {
	return _ClueEntities.Contract.OrgSignerExists(&_ClueEntities.CallOpts, orgId, signer)
}

// OrgSignerExists is a free data retrieval call binding the contract method 0xb9c58cb6.
//
// Solidity: function orgSignerExists(uint256 orgId, bytes32 signer) view returns(uint8)
func (_ClueEntities *ClueEntitiesCallerSession) OrgSignerExists(orgId *big.Int, signer [32]byte) (uint8, error) {
	return _ClueEntities.Contract.OrgSignerExists(&_ClueEntities.CallOpts, orgId, signer)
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

// OrganisationSignersOf is a free data retrieval call binding the contract method 0xebc29b4b.
//
// Solidity: function organisationSignersOf(uint256 orgId) view returns(bytes32[])
func (_ClueEntities *ClueEntitiesCaller) OrganisationSignersOf(opts *bind.CallOpts, orgId *big.Int) ([][32]byte, error) {
	var out []interface{}
	err := _ClueEntities.contract.Call(opts, &out, "organisationSignersOf", orgId)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// OrganisationSignersOf is a free data retrieval call binding the contract method 0xebc29b4b.
//
// Solidity: function organisationSignersOf(uint256 orgId) view returns(bytes32[])
func (_ClueEntities *ClueEntitiesSession) OrganisationSignersOf(orgId *big.Int) ([][32]byte, error) {
	return _ClueEntities.Contract.OrganisationSignersOf(&_ClueEntities.CallOpts, orgId)
}

// OrganisationSignersOf is a free data retrieval call binding the contract method 0xebc29b4b.
//
// Solidity: function organisationSignersOf(uint256 orgId) view returns(bytes32[])
func (_ClueEntities *ClueEntitiesCallerSession) OrganisationSignersOf(orgId *big.Int) ([][32]byte, error) {
	return _ClueEntities.Contract.OrganisationSignersOf(&_ClueEntities.CallOpts, orgId)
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

// AddOrganisationSigner is a paid mutator transaction binding the contract method 0xc22240e2.
//
// Solidity: function addOrganisationSigner(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesTransactor) AddOrganisationSigner(opts *bind.TransactOpts, orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "addOrganisationSigner", orgId, signer)
}

// AddOrganisationSigner is a paid mutator transaction binding the contract method 0xc22240e2.
//
// Solidity: function addOrganisationSigner(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesSession) AddOrganisationSigner(orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.AddOrganisationSigner(&_ClueEntities.TransactOpts, orgId, signer)
}

// AddOrganisationSigner is a paid mutator transaction binding the contract method 0xc22240e2.
//
// Solidity: function addOrganisationSigner(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) AddOrganisationSigner(orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.AddOrganisationSigner(&_ClueEntities.TransactOpts, orgId, signer)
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

// MarkOrgSignerBreached is a paid mutator transaction binding the contract method 0xa7186367.
//
// Solidity: function markOrgSignerBreached(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesTransactor) MarkOrgSignerBreached(opts *bind.TransactOpts, orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.contract.Transact(opts, "markOrgSignerBreached", orgId, signer)
}

// MarkOrgSignerBreached is a paid mutator transaction binding the contract method 0xa7186367.
//
// Solidity: function markOrgSignerBreached(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesSession) MarkOrgSignerBreached(orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.MarkOrgSignerBreached(&_ClueEntities.TransactOpts, orgId, signer)
}

// MarkOrgSignerBreached is a paid mutator transaction binding the contract method 0xa7186367.
//
// Solidity: function markOrgSignerBreached(uint256 orgId, bytes32 signer) returns()
func (_ClueEntities *ClueEntitiesTransactorSession) MarkOrgSignerBreached(orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueEntities.Contract.MarkOrgSignerBreached(&_ClueEntities.TransactOpts, orgId, signer)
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

// ClueEntitiesOrgSignerBreachedIterator is returned from FilterOrgSignerBreached and is used to iterate over the raw logs and unpacked data for OrgSignerBreached events raised by the ClueEntities contract.
type ClueEntitiesOrgSignerBreachedIterator struct {
	Event *ClueEntitiesOrgSignerBreached // Event containing the contract specifics and raw log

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
func (it *ClueEntitiesOrgSignerBreachedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrgSignerBreached)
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
		it.Event = new(ClueEntitiesOrgSignerBreached)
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
func (it *ClueEntitiesOrgSignerBreachedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrgSignerBreachedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrgSignerBreached represents a OrgSignerBreached event raised by the ClueEntities contract.
type ClueEntitiesOrgSignerBreached struct {
	OrgId  *big.Int
	Signer [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrgSignerBreached is a free log retrieval operation binding the contract event 0xc68857047dab2fc67a80036ade1f79af15b0915c70029c7481eef67ff8e067ba.
//
// Solidity: event OrgSignerBreached(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrgSignerBreached(opts *bind.FilterOpts, orgId []*big.Int, signer [][32]byte, sender []common.Address) (*ClueEntitiesOrgSignerBreachedIterator, error) {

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

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrgSignerBreached", orgIdRule, signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrgSignerBreachedIterator{contract: _ClueEntities.contract, event: "OrgSignerBreached", logs: logs, sub: sub}, nil
}

// WatchOrgSignerBreached is a free log subscription operation binding the contract event 0xc68857047dab2fc67a80036ade1f79af15b0915c70029c7481eef67ff8e067ba.
//
// Solidity: event OrgSignerBreached(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrgSignerBreached(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrgSignerBreached, orgId []*big.Int, signer [][32]byte, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrgSignerBreached", orgIdRule, signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrgSignerBreached)
				if err := _ClueEntities.contract.UnpackLog(event, "OrgSignerBreached", log); err != nil {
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

// ParseOrgSignerBreached is a log parse operation binding the contract event 0xc68857047dab2fc67a80036ade1f79af15b0915c70029c7481eef67ff8e067ba.
//
// Solidity: event OrgSignerBreached(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrgSignerBreached(log types.Log) (*ClueEntitiesOrgSignerBreached, error) {
	event := new(ClueEntitiesOrgSignerBreached)
	if err := _ClueEntities.contract.UnpackLog(event, "OrgSignerBreached", log); err != nil {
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

// ClueEntitiesOrganisationSignerAddedIterator is returned from FilterOrganisationSignerAdded and is used to iterate over the raw logs and unpacked data for OrganisationSignerAdded events raised by the ClueEntities contract.
type ClueEntitiesOrganisationSignerAddedIterator struct {
	Event *ClueEntitiesOrganisationSignerAdded // Event containing the contract specifics and raw log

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
func (it *ClueEntitiesOrganisationSignerAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueEntitiesOrganisationSignerAdded)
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
		it.Event = new(ClueEntitiesOrganisationSignerAdded)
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
func (it *ClueEntitiesOrganisationSignerAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueEntitiesOrganisationSignerAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueEntitiesOrganisationSignerAdded represents a OrganisationSignerAdded event raised by the ClueEntities contract.
type ClueEntitiesOrganisationSignerAdded struct {
	OrgId  *big.Int
	Signer [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrganisationSignerAdded is a free log retrieval operation binding the contract event 0x6a609b983356435edbf5f72ff3239970c0b88d9299c32464d5a36e78dad6aefa.
//
// Solidity: event OrganisationSignerAdded(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) FilterOrganisationSignerAdded(opts *bind.FilterOpts, orgId []*big.Int, signer [][32]byte, sender []common.Address) (*ClueEntitiesOrganisationSignerAddedIterator, error) {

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

	logs, sub, err := _ClueEntities.contract.FilterLogs(opts, "OrganisationSignerAdded", orgIdRule, signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueEntitiesOrganisationSignerAddedIterator{contract: _ClueEntities.contract, event: "OrganisationSignerAdded", logs: logs, sub: sub}, nil
}

// WatchOrganisationSignerAdded is a free log subscription operation binding the contract event 0x6a609b983356435edbf5f72ff3239970c0b88d9299c32464d5a36e78dad6aefa.
//
// Solidity: event OrganisationSignerAdded(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) WatchOrganisationSignerAdded(opts *bind.WatchOpts, sink chan<- *ClueEntitiesOrganisationSignerAdded, orgId []*big.Int, signer [][32]byte, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueEntities.contract.WatchLogs(opts, "OrganisationSignerAdded", orgIdRule, signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueEntitiesOrganisationSignerAdded)
				if err := _ClueEntities.contract.UnpackLog(event, "OrganisationSignerAdded", log); err != nil {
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

// ParseOrganisationSignerAdded is a log parse operation binding the contract event 0x6a609b983356435edbf5f72ff3239970c0b88d9299c32464d5a36e78dad6aefa.
//
// Solidity: event OrganisationSignerAdded(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueEntities *ClueEntitiesFilterer) ParseOrganisationSignerAdded(log types.Log) (*ClueEntitiesOrganisationSignerAdded, error) {
	event := new(ClueEntitiesOrganisationSignerAdded)
	if err := _ClueEntities.contract.UnpackLog(event, "OrganisationSignerAdded", log); err != nil {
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
