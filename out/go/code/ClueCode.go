// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package code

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

// IClueCodeCodeMetadata is an auto generated low-level Go binding around an user-defined struct.
type IClueCodeCodeMetadata struct {
	Name        string
	Description string
	Image       string
	ExternalUrl string
	Traits      []IClueCodeTrait
}

// IClueCodeTrait is an auto generated low-level Go binding around an user-defined struct.
type IClueCodeTrait struct {
	TraitType string
	Value     string
}

// IClueProviderCodeOrganisation is an auto generated low-level Go binding around an user-defined struct.
type IClueProviderCodeOrganisation struct {
	Id               uint64
	Name             string
	Status           uint8
	Website          string
	VerificationFlag uint32
}

// ClueCodeMetaData contains all meta data concerning the ClueCode contract.
var ClueCodeMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"adminDelay\",\"type\":\"uint48\"},{\"internalType\":\"address\",\"name\":\"minter\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"initialURI\",\"type\":\"string\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"name\":\"AccessControlEnforcedDefaultAdminDelay\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AccessControlEnforcedDefaultAdminRules\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"defaultAdmin\",\"type\":\"address\"}],\"name\":\"AccessControlInvalidDefaultAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CannotSetOpenViaStatus\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"CodeAlreadyMinted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"existingOrgId\",\"type\":\"uint256\"}],\"name\":\"CodeAlreadyVaulted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"CodeMetadataIsFrozen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueProviderCode.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotStateless\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotVaulted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConstrictEmptyName\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"ConstrictInterfaceAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"ConstrictInterfaceNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictInterfaceNotSupported\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"ConstrictInvalidInterfaceId\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictMissingRole\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConstrictZeroAddress\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC721IncorrectOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ERC721InsufficientApproval\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC721InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"ERC721InvalidOperator\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC721InvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC721InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC721InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ERC721NonexistentToken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"InvalidERC721Sender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"InvalidOrganisation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"InvalidOrganisationSigner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"InvalidProviderCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSigner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MetadataIsFrozen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"adminRole\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"MissingOrgRole\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotCodeOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"OrganisationNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"OrganisationSignerAlreadyAdded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReceiverZeroAddress\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"RoleAlreadyLocked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"RoleLocked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"RoleNotLocked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"UnauthorizedOrgRole\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"approved\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"newBaseURI\",\"type\":\"string\"}],\"name\":\"BaseURIUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_fromTokenId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_toTokenId\",\"type\":\"uint256\"}],\"name\":\"BatchMetadataUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"CodeMetadataFrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"CodeReleased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"enumIClueProviderCode.CodeStatus\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"CodeStatusSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"initiator\",\"type\":\"address\"}],\"name\":\"CodeVaulted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"ContractInterfaceRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"DefaultAdminDelayChangeCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"effectSchedule\",\"type\":\"uint48\"}],\"name\":\"DefaultAdminDelayChangeScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"DefaultAdminTransferCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"acceptSchedule\",\"type\":\"uint48\"}],\"name\":\"DefaultAdminTransferScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"MetadataFrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"MetadataSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_tokenId\",\"type\":\"uint256\"}],\"name\":\"MetadataUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"adminRole\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleAdminSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleLocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrgRoleUnlocked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"OrganisationCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationSignerAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"flag\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationVerificationFlagSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SUPPLY\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"METADATA_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MINTER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"addOrganisationSigner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"baseURI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"beginDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cancelDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"canonical\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"}],\"name\":\"changeDefaultAdminDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"clearMetadata\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"codeFrozen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeOrg\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeStatus\",\"outputs\":[{\"internalType\":\"enumIClueProviderCode.CodeStatus\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"createOrganisation\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdminDelay\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdminDelayIncreaseWait\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"freezeCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"freezeMetadata\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"getApproved\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"gradeOf\",\"outputs\":[{\"internalType\":\"enumIClueCode.Grade\",\"name\":\"g\",\"type\":\"uint8\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantConstrictRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"hasMetadata\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasOrgRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"isMinted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"isValidCode\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"lockOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"metadata\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"metadataFrozen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"metadataOf\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"image\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"externalUrl\",\"type\":\"string\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"traitType\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"internalType\":\"structIClueCode.Trait[]\",\"name\":\"traits\",\"type\":\"tuple[]\"}],\"internalType\":\"structIClueCode.CodeMetadata\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"codes\",\"type\":\"uint256[]\"}],\"name\":\"mintBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"image\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"externalUrl\",\"type\":\"string\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"traitType\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"internalType\":\"structIClueCode.Trait[]\",\"name\":\"traits\",\"type\":\"tuple[]\"}],\"internalType\":\"structIClueCode.CodeMetadata\",\"name\":\"md\",\"type\":\"tuple\"}],\"name\":\"mintWithMetadata\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onERC721Received\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"organisationOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"id\",\"type\":\"uint64\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"enumIClueProviderCode.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"uint32\",\"name\":\"verificationFlag\",\"type\":\"uint32\"}],\"internalType\":\"structIClueProviderCode.Organisation\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"organisationSigner\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"organisationSignersOf\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ownerOf\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingDefaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingDefaultAdminDelay\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"},{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"releaseVaultCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollbackDefaultAdminDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"newBaseURI\",\"type\":\"string\"}],\"name\":\"setBaseURI\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueProviderCode.CodeStatus\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"setCodeStatus\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"image\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"externalUrl\",\"type\":\"string\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"traitType\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"internalType\":\"structIClueCode.Trait[]\",\"name\":\"traits\",\"type\":\"tuple[]\"}],\"internalType\":\"structIClueCode.CodeMetadata\",\"name\":\"md\",\"type\":\"tuple\"}],\"name\":\"setMetadata\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"codes\",\"type\":\"uint256[]\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"image\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"externalUrl\",\"type\":\"string\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"traitType\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"internalType\":\"structIClueCode.Trait[]\",\"name\":\"traits\",\"type\":\"tuple[]\"}],\"internalType\":\"structIClueCode.CodeMetadata[]\",\"name\":\"mds\",\"type\":\"tuple[]\"}],\"name\":\"setMetadataBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"adminRole\",\"type\":\"bytes32\"}],\"name\":\"setOrgRoleAdmin\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"flag\",\"type\":\"uint32\"}],\"name\":\"setOrganisationVerificationFlag\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueProviderCode.CodeStatus\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"setProviderCodeStatus\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"id\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"tokenURI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalMinted\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalOrganisation\",\"outputs\":[{\"internalType\":\"uint248\",\"name\":\"\",\"type\":\"uint248\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"unlockOrgRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"vaultCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x60806040523480156200001157600080fd5b50604051620063103803806200631083398101604081905262000034916200044b565b828460405180604001604052806012815260200171436c75652050726f766964657220436f646560701b8152506040518060400160405280600381526020016243504360e81b81525081600090816200008e9190620005d9565b5060016200009d8282620005d9565b5050506001600160a01b038116620000d057604051636116401160e11b8152600060048201526024015b60405180910390fd5b600780546001600160d01b0316600160d01b65ffffffffffff851602179055620000fc600082620001af565b505050620001317f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a683620001af60201b60201c565b506200015e7f6bd6b5318a46e5fff572d5e4258a20774aab40cc35ac7680654b9081fcc82f8085620001af565b5060136200016d8282620005d9565b5060408051808201909152600d81526c49436c7565526567697374727960981b6020820152620001a59063457a824f60e01b62000225565b50505050620006da565b60008262000210576000620001cc6008546001600160a01b031690565b6001600160a01b031614620001f457604051631fe1e13d60e11b815260040160405180910390fd5b600880546001600160a01b0319166001600160a01b0384161790555b6200021c838362000340565b90505b92915050565b81516000036200024857604051631ce6c16d60e01b815260040160405180910390fd5b6001600160e01b0319811615806200026957506001600160e01b0319808216145b15620002955760405163e8c0a25960e01b81526001600160e01b031982166004820152602401620000c7565b6001600160e01b0319811660009081526010602052604090205460ff1615620002de5760405163fb6b2a0d60e01b81526001600160e01b031982166004820152602401620000c7565b6001600160e01b0319811660008181526010602052604090819020805460ff19166001179055517f74e70808afaa5c2676329d083dea7412982d9f92f570e6e2f7117d0e406854939062000334908590620006a5565b60405180910390a25050565b60008281526006602090815260408083206001600160a01b038516845290915281205460ff16620003e95760008381526006602090815260408083206001600160a01b03861684529091529020805460ff19166001179055620003a03390565b6001600160a01b0316826001600160a01b0316847f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a45060016200021f565b5060006200021f565b80516001600160a01b03811681146200040a57600080fd5b919050565b634e487b7160e01b600052604160045260246000fd5b60005b838110156200044257818101518382015260200162000428565b50506000910152565b600080600080608085870312156200046257600080fd5b6200046d85620003f2565b9350602085015165ffffffffffff811681146200048957600080fd5b92506200049960408601620003f2565b60608601519092506001600160401b0380821115620004b757600080fd5b818701915087601f830112620004cc57600080fd5b815181811115620004e157620004e16200040f565b604051601f8201601f19908116603f011681019083821181831017156200050c576200050c6200040f565b816040528281528a60208487010111156200052657600080fd5b6200053983602083016020880162000425565b979a9699509497505050505050565b600181811c908216806200055d57607f821691505b6020821081036200057e57634e487b7160e01b600052602260045260246000fd5b50919050565b601f821115620005d4576000816000526020600020601f850160051c81016020861015620005af5750805b601f850160051c820191505b81811015620005d057828155600101620005bb565b5050505b505050565b81516001600160401b03811115620005f557620005f56200040f565b6200060d8162000606845462000548565b8462000584565b602080601f8311600181146200064557600084156200062c5750858301515b600019600386901b1c1916600185901b178555620005d0565b600085815260208120601f198616915b82811015620006765788860151825594840194600190910190840162000655565b5085821015620006955787850151600019600388901b60f8161c191681555b5050505050600190811b01905550565b6020815260008251806020840152620006c681604085016020870162000425565b601f01601f19169190910160400192915050565b615c2680620006ea6000396000f3fe608060405234801561001057600080fd5b506004361061043e5760003560e01c806375ceb34111610236578063c15b34171161013b578063d547741f116100c3578063e985e9c511610087578063e985e9c514610a16578063eb04aca214610a29578063ebc29b4b14610a3c578063f729516914610a5c578063fb3cc6c214610a7757600080fd5b8063d547741f146109ac578063d602b9fd146109bf578063dca99a28146109c7578063e3684e39146109da578063e7402d2a146109ed57600080fd5b8063cc8463c81161010a578063cc8463c814610951578063cefc142914610959578063cf6eefb714610961578063d111515d1461098f578063d53913931461099757600080fd5b8063c15b3417146108f5578063c22240e214610908578063c7c02bf51461091b578063c87b56dd1461093e57600080fd5b806391d14854116101be578063a1eda53c1161018d578063a1eda53c14610897578063a217fddf146108be578063a22cb465146108c6578063a2309ff8146108d9578063b88d4fde146108e257600080fd5b806391d148541461085657806391d2232c146108695780639478eb061461087c57806395d89b411461088f57600080fd5b806384ef8ffc1161020557806384ef8ffc146107f4578063852e86ab146108055780638a49dc59146108185780638da5cb5b1461083b578063918ba32a1461084357600080fd5b806375ceb3411461079b57806378c7c8b4146107ae5780637e2366a6146107ce5780638406e8d2146107e157600080fd5b80632fd718ac1161034757806355f804b3116102cf578063666562201161029357806366656220146107345780636c0360eb146107475780636de17ce41461074f57806370a0823114610762578063758753be1461077557600080fd5b806355f804b3146106d55780635bdf886e146106e8578063634e93da146106fb5780636352211e1461070e578063649a5ec71461072157600080fd5b80633884178211610316578063388417821461067457806340c10f19146106895780634212ed551461069c57806342842e0e146106af57806348475928146106c257600080fd5b80632fd718ac1461061957806332cb6b0c1461062c57806333c41a901461063657806336568abe1461066157600080fd5b806319eb78c2116103ca5780631ff8cecc116103995780631ff8cecc146105aa57806323b872dd146105bd578063248a9ca3146105d05780632771ccf5146105f35780632f2ff15d1461060657600080fd5b806319eb78c2146105515780631a3eb71e146105645780631ac9a7d2146105775780631cfaf2191461059757600080fd5b8063081812fc11610411578063081812fc146104bd578063095ea7b3146104e85780630aa6220b146104fd5780630ef7cc8e14610505578063150b7a021461052557600080fd5b806301ffc9a714610443578063022d63fb1461046b578063037deea11461048757806306fdde03146104a8575b600080fd5b610456610451366004614955565b610a84565b60405190151581526020015b60405180910390f35b620697805b60405165ffffffffffff9091168152602001610462565b61049a6104953660046149ba565b610aca565b604051908152602001610462565b6104b0610daf565b6040516104629190614a7d565b6104d06104cb366004614a90565b610e41565b6040516001600160a01b039091168152602001610462565b6104fb6104f6366004614ac0565b610e6a565b005b6104fb610e79565b610518610513366004614a90565b610e8f565b6040516104629190614aea565b610538610533366004614be7565b6112b4565b6040516001600160e01b03199091168152602001610462565b6104fb61055f366004614c55565b6112ea565b610456610572366004614a90565b6113b7565b61058a610585366004614a90565b6113dc565b6040516104629190614cb0565b6104fb6105a5366004614a90565b611423565b6104fb6105b8366004614cd7565b61150c565b6104fb6105cb366004614d12565b611579565b61049a6105de366004614a90565b60009081526006602052604090206001015490565b61049a610601366004614a90565b6115fe565b6104fb610614366004614d4e565b611675565b6104fb610627366004614a90565b61169d565b61049a6201637781565b610456610644366004614a90565b6000908152600260205260409020546001600160a01b0316151590565b6104fb61066f366004614d4e565b611703565b61049a600080516020615b2c83398151915281565b6104fb610697366004614ac0565b6117aa565b6104fb6106aa366004614d7a565b6117d1565b6104fb6106bd366004614d12565b6118ea565b6104fb6106d0366004614da6565b611905565b6104fb6106e3366004614dc9565b6119cb565b6104fb6106f6366004614e0a565b611a90565b6104fb610709366004614e26565b611be7565b6104d061071c366004614a90565b611bfb565b6104fb61072f366004614e41565b611c06565b6104fb610742366004614e69565b611c1a565b6104b0611d07565b6104fb61075d366004614e9d565b611d95565b61049a610770366004614e26565b611db7565b61049a610783366004614ee3565b63ffffffff166000908152600b602052604090205490565b6104fb6107a9366004614f42565b611dff565b6107c16107bc366004614a90565b611e53565b6040516104629190614f94565b6104fb6107dc366004615019565b612051565b6104fb6107ef366004614e69565b6121f9565b6008546001600160a01b03166104d0565b610456610813366004614c55565b6122e7565b610456610826366004614a90565b60176020526000908152604090205460ff1681565b6104d0612319565b6104fb610851366004615043565b612332565b610456610864366004614d4e565b61235e565b6104fb610877366004614c55565b612389565b6104fb61088a366004614cd7565b6124b6565b6104b061256c565b61089f61257b565b6040805165ffffffffffff938416815292909116602083015201610462565b61049a600081565b6104fb6108d4366004615099565b6125cf565b61049a60125481565b6104fb6108f03660046150e0565b6125da565b6104b0610903366004614a90565b6125f1565b6104fb610916366004614e69565b612764565b610456610929366004614a90565b60009081526016602052604090205460ff1690565b6104b061094c366004614a90565b6128a2565b610470612932565b6104fb612991565b6109696129d1565b604080516001600160a01b03909316835265ffffffffffff909116602083015201610462565b6104fb6129f2565b61049a600080516020615b8c83398151915281565b6104fb6109ba366004614d4e565b612a43565b6104fb612a6b565b6104fb6109d53660046151bb565b612a7e565b6104b06109e8366004614a90565b612b11565b61058a6109fb366004614ee3565b63ffffffff166000908152600f602052604090205460ff1690565b610456610a24366004615226565b612b26565b6104fb610a37366004615242565b612b54565b610a4f610a4a366004614a90565b612b69565b6040516104629190615260565b600a546040516001600160f81b039091168152602001610462565b6014546104569060ff1681565b60006001600160e01b03198216632483248360e11b1480610ab557506001600160e01b0319821663584e4d6f60e11b145b80610ac45750610ac482612c48565b92915050565b600081610aea57604051632057875960e21b815260040160405180910390fd5b6009546001600160401b0311610b22576009546040516310c96e2960e01b8152600401610b1991815260200190565b60405180910390fd5b600960008154610b31906152ae565b9182905550600a8054919250600191600090610b579084906001600160f81b03166152c7565b92506101000a8154816001600160f81b0302191690836001600160f81b031602179055506040518060a00160405280826001600160401b0316815260200187878080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152505050908252506020016001815260200185858080601f01602080910402602001604051908101604052809392919081815260200183838082843760009201829052509385525050506020918201819052838152600d8252604090208251815467ffffffffffffffff19166001600160401b03909116178155908201516001820190610c53908261536a565b50604082015160028201805460ff191660018381811115610c7657610c76614c8a565b021790555060608201516003820190610c8f908261536a565b50608091909101516004909101805463ffffffff191663ffffffff9092169190911790556000818152600e6020908152604080832080546001818101835591855283852001869055848452600c835281842084805280845282852033808752908552838620805460ff199081168517909155600080516020615bac83398151915287528286528487208288528087528588208054831686179055600080516020615b0c833981519152808952848852868920848a52808952878a20805490941687179093559085018890558752919094520192909255905182907f348135f88aa8ce4c1407d6793b8f20ed93e7fe49d79fb5d8874cf8b7ce4c6b7890610d9e908a908a908a908a908a90615452565b60405180910390a395945050505050565b606060008054610dbe906152ee565b80601f0160208091040260200160405190810160405280929190818152602001828054610dea906152ee565b8015610e375780601f10610e0c57610100808354040283529160200191610e37565b820191906000526020600020905b815481529060010190602001808311610e1a57829003601f168201915b5050505050905090565b6000610e4c82612c6d565b506000828152600460205260409020546001600160a01b0316610ac4565b610e75828233612ca6565b5050565b6000610e8481612cb3565b610e8c612cbd565b50565b610ec16040518060a0016040528060608152602001606081526020016060815260200160608152602001606081525090565b610eca826113dc565b5060008281526015602052604090819020815160a08101909252805482908290610ef3906152ee565b80601f0160208091040260200160405190810160405280929190818152602001828054610f1f906152ee565b8015610f6c5780601f10610f4157610100808354040283529160200191610f6c565b820191906000526020600020905b815481529060010190602001808311610f4f57829003601f168201915b50505050508152602001600182018054610f85906152ee565b80601f0160208091040260200160405190810160405280929190818152602001828054610fb1906152ee565b8015610ffe5780601f10610fd357610100808354040283529160200191610ffe565b820191906000526020600020905b815481529060010190602001808311610fe157829003601f168201915b50505050508152602001600282018054611017906152ee565b80601f0160208091040260200160405190810160405280929190818152602001828054611043906152ee565b80156110905780601f1061106557610100808354040283529160200191611090565b820191906000526020600020905b81548152906001019060200180831161107357829003601f168201915b505050505081526020016003820180546110a9906152ee565b80601f01602080910402602001604051908101604052809291908181526020018280546110d5906152ee565b80156111225780601f106110f757610100808354040283529160200191611122565b820191906000526020600020905b81548152906001019060200180831161110557829003601f168201915b5050505050815260200160048201805480602002602001604051908101604052809291908181526020016000905b828210156112a65783829060005260206000209060020201604051806040016040529081600082018054611183906152ee565b80601f01602080910402602001604051908101604052809291908181526020018280546111af906152ee565b80156111fc5780601f106111d1576101008083540402835291602001916111fc565b820191906000526020600020905b8154815290600101906020018083116111df57829003601f168201915b50505050508152602001600182018054611215906152ee565b80601f0160208091040260200160405190810160405280929190818152602001828054611241906152ee565b801561128e5780601f106112635761010080835404028352916020019161128e565b820191906000526020600020905b81548152906001019060200180831161127157829003601f168201915b50505050508152505081526020019060010190611150565b505050915250909392505050565b60003330146112d85760405163ac35c5c360e01b8152336004820152602401610b19565b50630a85bd0160e11b95945050505050565b8215806112f8575060095483115b15611319576040516310c96e2960e01b815260048101849052602401610b19565b6000838152600c60209081526040808320858452909152902060018082015490810161136257604051630b251bfb60e01b81526004810186905260248101859052604401610b19565b600081156113705781611373565b60005b90506113808682336122e7565b6113a35785813360405163387751e760e11b8152600401610b199392919061548c565b6113af86868633612cca565b505050505050565b6000806113c383612d63565b60038111156113d4576113d4614c8a565b141592915050565b60006113e782612d63565b905060008160038111156113fd576113fd614c8a565b0361141e576040516353abab0f60e01b815260048101839052602401610b19565b919050565b600080516020615b2c83398151915261143b81612cb3565b61144482612dce565b60008281526015602052604081209061145d82826148a4565b61146b6001830160006148a4565b6114796002830160006148a4565b6114876003830160006148a4565b6114956004830160006148de565b5050600082815260166020526040808220805460ff191690555183917f043282acb0221e6f17ff7e7e56f271a3c5550143829948a198bc6025fa1e7b8891a26040518281527ff8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce7906020015b60405180910390a15050565b3360008181527f7e9029b3364b5f2440e5875dde99960898710961c43a43cef47cd5e2d571f36f602052604090205463457a824f60e01b919060ff1661156957818160405163635440b160e11b8152600401610b199291906154ab565b6115738484612e2f565b50505050565b6001600160a01b0382166115a357604051633250574960e11b815260006004820152602401610b19565b60006115b0838333612ee2565b9050836001600160a01b0316816001600160a01b031614611573576040516364283d7b60e01b81526001600160a01b0380861660048301526024820184905282166044820152606401610b19565b60008180158061160f575060095481115b1561163057604051632f55709960e01b815260048101829052602401610b19565b6000838152600e602052604090208054156116685780600081548110611658576116586154ce565b906000526020600020015461166b565b60005b9250505b50919050565b8161169357604051631fe1e13d60e11b815260040160405180910390fd5b610e758282612fdb565b600080516020615b2c8339815191526116b581612cb3565b6116be826113dc565b50600082815260176020526040808220805460ff191660011790555183917ffd3328f5b1f143592b09179d213175ff381c5530dde9fadb207ecf55aa984ace91a25050565b8115801561171e57506008546001600160a01b038281169116145b156117a05760008061172e6129d1565b90925090506001600160a01b038216151580611750575065ffffffffffff8116155b8061176357504265ffffffffffff821610155b1561178b576040516319ca5ebb60e01b815265ffffffffffff82166004820152602401610b19565b50506007805465ffffffffffff60a01b191690555b610e758282613000565b600080516020615b8c8339815191526117c281612cb3565b6117cc8383613033565b505050565b828015806117e0575060095481115b1561180157604051632f55709960e01b815260048101829052602401610b19565b8361180e816000336122e7565b61183257604051636a2ec10960e01b8152610b19908290600090339060040161548c565b8361185a57604051630b251bfb60e01b81526004810186905260248101859052604401610b19565b6000858152600c602090815260408083208784529091529020600180820154016118a157604051630b251bfb60e01b81526004810187905260248101869052604401610b19565b600181018490556040513381528490869088907f43742a101bac9bccb292ef33a868fd0e7744471bd7bc8a5729c40ebfd66810ff906020015b60405180910390a4505050505050565b6117cc838383604051806020016040528060008152506125da565b81801580611914575060095481115b1561193557604051632f55709960e01b815260048101829052602401610b19565b82611942816000336122e7565b61196657604051636a2ec10960e01b8152610b19908290600090339060040161548c565b6000848152600d6020908152604091829020600401805463ffffffff191663ffffffff87169081179091559151918252339186917ff01c788a310d04c6e2454cc1004082cda75fe6fb8cecf3fbc35a9a5d6714d0ca910160405180910390a350505050565b600080516020615b2c8339815191526119e381612cb3565b60145460ff1615611a075760405163b087bbf360e01b815260040160405180910390fd5b6013611a148385836154e4565b507f6741b2fc379fad678116fe3d4d4b9a1a184ab53ba36b86ad0fa66340b1ab41ad8383604051611a469291906155a3565b60405180910390a160408051600181526201637760208201527f6bd5c950a8d8df17f772f5af37cb3655737899cbf903264b9795592da439661c91015b60405180910390a1505050565b801580611a9e575060095481115b15611abf576040516310c96e2960e01b815260048101829052602401610b19565b611ad881600080516020615b0c833981519152336122e7565b611b095780600080516020615b0c8339815191523360405163387751e760e11b8152600401610b199392919061548c565b63ffffffff82166000908152600b60205260409020548015611b4d57604051630d751d7960e31b815263ffffffff8416600482015260248101829052604401610b19565b33611b5d63ffffffff851661308d565b6001600160a01b031614611b92576040516312068bd960e01b815263ffffffff84166004820152336024820152604401610b19565b63ffffffff83166000818152600b6020526040808220859055513392859290917fb5d30d04255256acbc34ff0ce813ae8166470090721bd03779a0581cfa626c379190a46117cc33308563ffffffff16613098565b6000611bf281612cb3565b610e75826130a3565b6000610ac482612c6d565b6000611c1181612cb3565b610e758261310f565b81801580611c29575060095481115b15611c4a57604051632f55709960e01b815260048101829052602401610b19565b82611c57816000336122e7565b611c7b57604051636a2ec10960e01b8152610b19908290600090339060040161548c565b6000848152600c60209081526040808320868452909152902060018082015401611cc15760405162f0830560e31b81526004810186905260248101859052604401610b19565b600181018054600283015560001990556040513390859087907f32022fa3904ee6d4641532bbf3e041ffe32346f5c071417eaf04ae2c18bcfe2490600090a45050505050565b60138054611d14906152ee565b80601f0160208091040260200160405190810160405280929190818152602001828054611d40906152ee565b8015611d8d5780601f10611d6257610100808354040283529160200191611d8d565b820191906000526020600020905b815481529060010190602001808311611d7057829003601f168201915b505050505081565b600080516020615b2c833981519152611dad81612cb3565b6117cc8383613178565b60006001600160a01b038216611de3576040516322718ad960e21b815260006004820152602401610b19565b506001600160a01b031660009081526003602052604090205490565b600080516020615b8c833981519152611e1781612cb3565b60005b82811015611e4c57611e4485858584818110611e3857611e386154ce565b90506020020135613033565b600101611e1a565b5050505050565b611e856040805160a0810182526000808252606060208301529091820190815260606020820152600060409091015290565b81801580611e94575060095481115b15611eb557604051632f55709960e01b815260048101829052602401610b19565b6000838152600d6020908152604091829020825160a0810190935280546001600160401b031683526001810180549192840191611ef1906152ee565b80601f0160208091040260200160405190810160405280929190818152602001828054611f1d906152ee565b8015611f6a5780601f10611f3f57610100808354040283529160200191611f6a565b820191906000526020600020905b815481529060010190602001808311611f4d57829003601f168201915b5050509183525050600282015460209091019060ff166001811115611f9157611f91614c8a565b6001811115611fa257611fa2614c8a565b8152602001600382018054611fb6906152ee565b80601f0160208091040260200160405190810160405280929190818152602001828054611fe2906152ee565b801561202f5780601f106120045761010080835404028352916020019161202f565b820191906000526020600020905b81548152906001019060200180831161201257829003601f168201915b50505091835250506004919091015463ffffffff166020909101529392505050565b63ffffffff82166000908152600b602052604081205483918190036120915760405163418c05d760e11b815263ffffffff83166004820152602401610b19565b61209d816000336122e7565b1580156120c057506120be81600080516020615bac833981519152336122e7565b155b80156120e257506120e081600080516020615b0c833981519152336122e7565b155b1561210757604051636a2ec10960e01b8152610b19908290600090339060040161548c565b6001600160a01b03831661212e576040516313b4a41560e31b815260040160405180910390fd5b63ffffffff84166000908152600b6020908152604080832054600f9092529091205460ff16600181600381111561216757612167614c8a565b14612189578581604051637d6bc46b60e11b8152600401610b199291906155b7565b63ffffffff86166000818152600b60209081526040808320839055600f909152808220805460ff19169055516001600160a01b03881692859290917fdcfd0c5a905809801119c6e6ac724b029d74cbe8b1265e5a5af5dab3feee17f79190a46113af30868863ffffffff16613098565b81801580612208575060095481115b1561222957604051632f55709960e01b815260048101829052602401610b19565b82612236816000336122e7565b61225a57604051636a2ec10960e01b8152610b19908290600090339060040161548c565b6000848152600c6020908152604080832086845290915290206001810154600019146122a35760405163b0fadbf560e01b81526004810186905260248101859052604401610b19565b60028101805460018301556000908190556040513391869188917fdb34eae716ee0fb72cbe7812fd3cf5f76fa03cd998d58ac3237c1e483171ae5b91a45050505050565b6000928352600c602090815260408085209385529281528284206001600160a01b039290921684525290205460ff1690565b600061232d6008546001600160a01b031690565b905090565b600080516020615b8c83398151915261234a81612cb3565b6123548484613033565b6115738383613178565b60009182526006602090815260408084206001600160a01b0393909316845291905290205460ff1690565b821580612397575060095483115b156123b8576040516310c96e2960e01b815260048101849052602401610b19565b6000838152600c60209081526040808320858452909152902060018082015490810161240157604051630b251bfb60e01b81526004810186905260248101859052604401610b19565b6000811561240f5781612412565b60005b905061241f8682336122e7565b6124425785813360405163387751e760e11b8152600401610b199392919061548c565b6001600160a01b03841660009081526020849052604090205460ff16156113af576001600160a01b03841660008181526020858152604091829020805460ff191690559051338152879189917f5ec7f1c04aca4288b6c9dc916fa87ed1f6a2ac2e31bcdd0ba0eca7486abda43491016118da565b63ffffffff82166000908152600b602052604081205483918190036124f65760405163418c05d760e11b815263ffffffff83166004820152602401610b19565b612502816000336122e7565b158015612525575061252381600080516020615bac833981519152336122e7565b155b8015612547575061254581600080516020615b0c833981519152336122e7565b155b1561156957604051636a2ec10960e01b8152610b19908290600090339060040161548c565b606060018054610dbe906152ee565b600854600090600160d01b900465ffffffffffff1680151580156125a757504265ffffffffffff821610155b6125b3576000806125c7565b600854600160a01b900465ffffffffffff16815b915091509091565b610e753383836133d9565b6125e5848484611579565b61157384848484613478565b606060006125fe836113dc565b90506000600182600381111561261657612616614c8a565b1461264257600282600381111561262f5761262f614c8a565b1461263b576005612645565b6003612645565b60025b60ff16905060006126558561359a565b90506000826001600160401b03811115612671576126716150ca565b6040519080825280601f01601f19166020018201604052801561269b576020820181803683370190505b50905060008251846126ad91906155da565b905060005b818110156126f057600360fc1b8382815181106126d1576126d16154ce565b60200101906001600160f81b031916908160001a9053506001016126b2565b5060005b83518110156127585783818151811061270f5761270f6154ce565b01602001516001600160f81b0319168361272983856155ed565b81518110612739576127396154ce565b60200101906001600160f81b031916908160001a9053506001016126f4565b50909695505050505050565b81801580612773575060095481115b1561279457604051632f55709960e01b815260048101829052602401610b19565b826127a1816000336122e7565b6127c557604051636a2ec10960e01b8152610b19908290600090339060040161548c565b826127ed576040516331c4c79360e21b81526004810185905260248101849052604401610b19565b6000848152600e60205260408120805490915b81811015612856578583828154811061281b5761281b6154ce565b90600052602060002001540361284e5760405163a56a26ef60e01b81526004810188905260248101879052604401610b19565b600101612800565b5081546001810183556000838152602081209091018690556040513391879189917f6a609b983356435edbf5f72ff3239970c0b88d9299c32464d5a36e78dad6aefa91a4505050505050565b60606128ad82612c6d565b5060008281526016602052604090205460ff161580156128da5750601380546128d5906152ee565b151590505b156129115760136128ea836125f1565b6040516020016128fb929190615600565b6040516020818303038152906040529050919050565b61292261291d8361362c565b6139cb565b6040516020016128fb9190615687565b600854600090600160d01b900465ffffffffffff16801515801561295d57504265ffffffffffff8216105b61297857600754600160d01b900465ffffffffffff1661298b565b600854600160a01b900465ffffffffffff165b91505090565b600061299b6129d1565b509050336001600160a01b038216146129c957604051636116401160e11b8152336004820152602401610b19565b610e8c613b2a565b6007546001600160a01b03811691600160a01b90910465ffffffffffff1690565b600080516020615b2c833981519152612a0a81612cb3565b6014805460ff191660011790556040517feef043febddf4e1d1cf1f72ff1407b84e036e805aa0934418cb82095da8d716490600090a150565b81612a6157604051631fe1e13d60e11b815260040160405180910390fd5b610e758282613bc3565b6000612a7681612cb3565b610e8c613be8565b600080516020615b2c833981519152612a9681612cb3565b838214612ab9576040516001621398b960e31b0319815260040160405180910390fd5b60005b848110156113af57612b09868683818110612ad957612ad96154ce565b90506020020135858584818110612af257612af26154ce565b9050602002810190612b0491906156cc565b613178565b600101612abc565b6060612b1c826113dc565b50610ac48261362c565b6001600160a01b03918216600090815260056020908152604080832093909416825291909152205460ff1690565b6000612b5f81612cb3565b6117cc8383613bf3565b606081801580612b7a575060095481115b15612b9b57604051632f55709960e01b815260048101829052602401610b19565b82612bb581600080516020615bac833981519152336122e7565b612be65780600080516020615bac83398151915233604051636a2ec10960e01b8152600401610b199392919061548c565b6000848152600e602090815260409182902080548351818402810184019094528084529091830182828015612c3a57602002820191906000526020600020905b815481526020019060010190808311612c26575b505050505092505050919050565b60006001600160e01b031982166318a4c3c360e11b1480610ac45750610ac482613cf8565b6000818152600260205260408120546001600160a01b031680610ac457604051637e27328960e01b815260048101849052602401610b19565b6117cc8383836001613d1d565b610e8c8133613e23565b612cc8600080613e5c565b565b6000848152600c6020908152604080832086845282528083206001600160a01b0386168452918290529091205460ff16611e4c576001600160a01b0383811660008181526020848152604091829020805460ff19166001179055905192851683529091869188917f85380349b6a7787969a141ed1c18a0e7ab27da2a0ba531f10c41f02b8823ab09910160405180910390a45050505050565b600060018210158015612d77575060638211155b15612d8457506001919050565b60648210158015612d9757506103e78211155b15612da457506002919050565b6127108210158015612db957506201869f8211155b15612dc657506003919050565b506000919050565b612dd7816113dc565b5060145460ff1615612dfc5760405163b087bbf360e01b815260040160405180910390fd5b60008181526017602052604090205460ff1615610e8c57604051630c823b0160e31b815260048101829052602401610b19565b6000816003811115612e4357612e43614c8a565b03612e6957604051637b27775160e01b815263ffffffff83166004820152602401610b19565b63ffffffff82166000908152600f60205260409020805482919060ff19166001836003811115612e9b57612e9b614c8a565b02179055508163ffffffff167f0632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057a82604051612ed69190614cb0565b60405180910390a25050565b6000828152600260205260408120546001600160a01b0390811690831615612f0f57612f0f818486613f1c565b6001600160a01b03811615612f4d57612f2c600085600080613d1d565b6001600160a01b038116600090815260036020526040902080546000190190555b6001600160a01b03851615612f7c576001600160a01b0385166000908152600360205260409020805460010190555b60008481526002602052604080822080546001600160a01b0319166001600160a01b0389811691821790925591518793918516917fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef91a4949350505050565b600082815260066020526040902060010154612ff681612cb3565b6115738383613f80565b6001600160a01b03811633146130295760405163334bd91960e11b815260040160405180910390fd5b6117cc8282613fef565b61303c816113dc565b506000818152600260205260409020546001600160a01b031615613076576040516331e6b83f60e01b815260048101829052602401610b19565b613080828261402c565b5050601280546001019055565b6000610ac482611bfb565b6117cc838383614091565b60006130ad612932565b6130b642614141565b6130c091906156ec565b90506130cc8282614178565b60405165ffffffffffff821681526001600160a01b038316907f3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed690602001612ed6565b600061311a826141f7565b61312342614141565b61312d91906156ec565b90506131398282613e5c565b6040805165ffffffffffff8085168252831660208201527ff1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b9101611500565b61318182612dce565b6000828152601560205260409020613199828061570b565b82916131a69190836154e4565b506131b4602083018361570b565b60018301916131c49190836154e4565b506131d2604083018361570b565b60028301916131e29190836154e4565b506131f0606083018361570b565b60038301916132009190836154e4565b5061320f6004820160006148de565b60005b61321f6080840184615751565b9050811015613368578160040160405180604001604052808580608001906132479190615751565b85818110613257576132576154ce565b9050602002810190613269919061579a565b613273908061570b565b8080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920191909152505050908252506020016132ba6080870187615751565b858181106132ca576132ca6154ce565b90506020028101906132dc919061579a565b6132ea90602081019061570b565b8080601f0160208091040260200160405190810160405280939291908181526020018383808284376000920182905250939094525050835460018101855593815260209020825192936002020191829150613345908261536a565b506020820151600182019061335a908261536a565b505050806001019050613212565b50600083815260166020526040808220805460ff191660011790555184917f043282acb0221e6f17ff7e7e56f271a3c5550143829948a198bc6025fa1e7b8891a26040518381527ff8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce790602001611a83565b6001600160a01b03821661340b57604051630b61174360e31b81526001600160a01b0383166004820152602401610b19565b6001600160a01b03838116600081815260056020908152604080832094871680845294825291829020805460ff191686151590811790915591519182527f17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31910160405180910390a3505050565b6001600160a01b0383163b1561157357604051630a85bd0160e11b81526001600160a01b0384169063150b7a02906134ba9033908890879087906004016157b0565b6020604051808303816000875af19250505080156134f5575060408051601f3d908101601f191682019092526134f2918101906157ed565b60015b61355e573d808015613523576040519150601f19603f3d011682016040523d82523d6000602084013e613528565b606091505b50805160000361355657604051633250574960e11b81526001600160a01b0385166004820152602401610b19565b805181602001fd5b6001600160e01b03198116630a85bd0160e11b14611e4c57604051633250574960e11b81526001600160a01b0385166004820152602401610b19565b606060006135a78361423f565b60010190506000816001600160401b038111156135c6576135c66150ca565b6040519080825280601f01601f1916602001820160405280156135f0576020820181803683370190505b5090508181016020015b600019016f181899199a1a9b1b9c1cb0b131b232b360811b600a86061a8153600a85049450846135fa57509392505050565b60606000613639836113dc565b90506000613646846125f1565b6000858152601560205260408120805492935091613727908390613669906152ee565b90506000036136975783604051602001613683919061580a565b604051602081830303815290604052614317565b825483906136a4906152ee565b80601f01602080910402602001604051908101604052809291908181526020018280546136d0906152ee565b801561371d5780601f106136f25761010080835404028352916020019161371d565b820191906000526020600020905b81548152906001019060200180831161370057829003601f168201915b5050505050614317565b61376f836001018054613739906152ee565b905060000361376057604051806060016040528060258152602001615bcc60259139614317565b8360010180546136a4906152ee565b604051602001613780929190615845565b60405160208183030381529060405290508160020180546137a0906152ee565b1590506137dd57806137ba8360020180546136a4906152ee565b6040516020016137cb9291906158b5565b60405160208183030381529060405290505b8160030180546137ec906152ee565b15905061382957806138068360030180546136a4906152ee565b604051602001613817929190615908565b60405160208183030381529060405290505b6000600185600381111561383f5761383f614c8a565b1461389b57600285600381111561385857613858614c8a565b1461387c57604051806040016040528060018152602001602160f91b8152506138b6565b604051806040016040528060018152602001604160f81b8152506138b6565b604051806040016040528060018152602001605360f81b8152505b905081816138c4865161359a565b6040516020016138d693929190615959565b60408051601f19818403018152919052600484015490925060005b8181101561399d576000856004018281548110613910576139106154ce565b906000526020600020906002020190508160001461394b578460405160200161393991906159f6565b60405160208183030381529060405294505b8461395e8260000180546136a4906152ee565b6139708360010180546136a4906152ee565b60405160200161398293929190615a1b565b60408051601f198184030181529190529450506001016138f1565b50826040516020016139af9190615a8c565b6040516020818303038152906040529650505050505050919050565b606081516000036139ea57505060408051602081019091526000815290565b6000604051806060016040528060408152602001615b4c6040913990506000600384516002613a1991906155ed565b613a239190615ab3565b613a2e906004615ad5565b6001600160401b03811115613a4557613a456150ca565b6040519080825280601f01601f191660200182016040528015613a6f576020820181803683370190505b50905060018201602082018586518701602081018051600082525b82841015613ae5576003840193508351603f8160121c168701518653600186019550603f81600c1c168701518653600186019550603f8160061c168701518653600186019550603f8116870151865350600185019450613a8a565b9052505085516003900660018114613b045760028114613b1757613b1f565b603d6001830353603d6002830353613b1f565b603d60018303535b509195945050505050565b600080613b356129d1565b91509150613b4a8165ffffffffffff16151590565b1580613b5e57504265ffffffffffff821610155b15613b86576040516319ca5ebb60e01b815265ffffffffffff82166004820152602401610b19565b613ba26000613b9d6008546001600160a01b031690565b613fef565b50613bae600083613f80565b5050600780546001600160d01b031916905550565b600082815260066020526040902060010154613bde81612cb3565b6115738383613fef565b612cc8600080614178565b6001600160a01b038116613c1a57604051630de75ebb60e41b815260040160405180910390fd5b6001600160e01b0319821660009081526010602052604090205460ff16613c6057604051631c3b5ba360e31b81526001600160e01b031983166004820152602401610b19565b613c736001600160a01b038216836145fe565b613c945781816040516369d68c7360e01b8152600401610b199291906154ab565b6001600160e01b0319821660008181526011602090815260408083206001600160a01b0386168085529252808320805460ff19166001179055519092917f5f696a96225b3473fae034665456d136492127698c991a5f1172f17bedd4124d91a35050565b60006001600160e01b03198216637965db0b60e01b1480610ac45750610ac48261461a565b8080613d3157506001600160a01b03821615155b15613df3576000613d4184612c6d565b90506001600160a01b03831615801590613d6d5750826001600160a01b0316816001600160a01b031614155b8015613d805750613d7e8184612b26565b155b15613da95760405163a9fbf51f60e01b81526001600160a01b0384166004820152602401610b19565b8115613df15783856001600160a01b0316826001600160a01b03167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b92560405160405180910390a45b505b5050600090815260046020526040902080546001600160a01b0319166001600160a01b0392909216919091179055565b613e2d828261235e565b610e755760405163e2517d3f60e01b81526001600160a01b038216600482015260248101839052604401610b19565b600854600160d01b900465ffffffffffff168015613edf574265ffffffffffff82161015613eb557600854600780546001600160d01b0316600160a01b90920465ffffffffffff16600160d01b02919091179055613edf565b6040517f2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec590600090a15b50600880546001600160a01b0316600160a01b65ffffffffffff948516026001600160d01b031617600160d01b9290931691909102919091179055565b613f2783838361466a565b6117cc576001600160a01b038316613f5557604051637e27328960e01b815260048101829052602401610b19565b60405163177e802f60e01b81526001600160a01b038316600482015260248101829052604401610b19565b600082613fde576000613f9b6008546001600160a01b031690565b6001600160a01b031614613fc257604051631fe1e13d60e11b815260040160405180910390fd5b600880546001600160a01b0319166001600160a01b0384161790555b613fe883836146d0565b9392505050565b60008215801561400c57506008546001600160a01b038381169116145b1561402257600880546001600160a01b03191690555b613fe88383614764565b6001600160a01b03821661405657604051633250574960e11b815260006004820152602401610b19565b600061406483836000612ee2565b90506001600160a01b038116156117cc576040516339e3563760e11b815260006004820152602401610b19565b6001600160a01b0382166140bb57604051633250574960e11b815260006004820152602401610b19565b60006140c983836000612ee2565b90506001600160a01b0381166140f557604051637e27328960e01b815260048101839052602401610b19565b836001600160a01b0316816001600160a01b031614611573576040516364283d7b60e01b81526001600160a01b0380861660048301526024820184905282166044820152606401610b19565b600065ffffffffffff821115614174576040516306dfcc6560e41b81526030600482015260248101839052604401610b19565b5090565b60006141826129d1565b6007805465ffffffffffff8616600160a01b026001600160d01b03199091166001600160a01b0388161717905591506141c490508165ffffffffffff16151590565b156117cc576040517f8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a960510990600090a1505050565b600080614202612932565b90508065ffffffffffff168365ffffffffffff161161422a576142258382615aec565b613fe8565b613fe865ffffffffffff8416620697806147d1565b60008072184f03e93ff9f4daa797ed6e38ed64bf6a1f0160401b831061427e5772184f03e93ff9f4daa797ed6e38ed64bf6a1f0160401b830492506040015b6d04ee2d6d415b85acef810000000083106142aa576d04ee2d6d415b85acef8100000000830492506020015b662386f26fc1000083106142c857662386f26fc10000830492506010015b6305f5e10083106142e0576305f5e100830492506008015b61271083106142f457612710830492506004015b60648310614306576064830492506002015b600a8310610ac45760010192915050565b8051606090829060009061432c906006615ad5565b6001600160401b03811115614343576143436150ca565b6040519080825280601f01601f19166020018201604052801561436d576020820181803683370190505b50905060006f181899199a1a9b1b9c1cb0b131b232b360811b815b84518110156145f35760008582815181106143a5576143a56154ce565b01602001516001600160f81b0319169050601160f91b8114806143d55750601760fa1b6001600160f81b03198216145b1561444d57601760fa1b85856143ea816152ae565b9650815181106143fc576143fc6154ce565b60200101906001600160f81b031916908160001a90535080858561441f816152ae565b965081518110614431576144316154ce565b60200101906001600160f81b031916908160001a9053506145ea565b602060f882901c10156145b457601760fa1b858561446a816152ae565b96508151811061447c5761447c6154ce565b60200101906001600160f81b031916908160001a905350607560f81b85856144a3816152ae565b9650815181106144b5576144b56154ce565b60200101906001600160f81b031916908160001a905350600360fc1b85856144dc816152ae565b9650815181106144ee576144ee6154ce565b60200101906001600160f81b031916908160001a905350600360fc1b8585614515816152ae565b965081518110614527576145276154ce565b60200101906001600160f81b031916908160001a9053508260fc82901c60108110614554576145546154ce565b1a60f81b8585614563816152ae565b965081518110614575576145756154ce565b60200101906001600160f81b031916908160001a90535082600f60f883901c16601081106145a5576145a56154ce565b1a60f81b858561441f816152ae565b8085856145c0816152ae565b9650815181106145d2576145d26154ce565b60200101906001600160f81b031916908160001a9053505b50600101614388565b505081529392505050565b6000614609836147e7565b8015613fe85750613fe8838361481a565b60006001600160e01b031982166380ac58cd60e01b148061464b57506001600160e01b03198216635b5e139f60e01b145b80610ac457506301ffc9a760e01b6001600160e01b0319831614610ac4565b60006001600160a01b038316158015906146c85750826001600160a01b0316846001600160a01b031614806146a457506146a48484612b26565b806146c857506000828152600460205260409020546001600160a01b038481169116145b949350505050565b60006146dc838361235e565b61475c5760008381526006602090815260408083206001600160a01b03861684529091529020805460ff191660011790556147143390565b6001600160a01b0316826001600160a01b0316847f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d60405160405180910390a4506001610ac4565b506000610ac4565b6000614770838361235e565b1561475c5760008381526006602090815260408083206001600160a01b0386168085529252808320805460ff1916905551339286917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9190a4506001610ac4565b60008183106147e05781613fe8565b5090919050565b60006147fa826301ffc9a760e01b61481a565b8015610ac45750614813826001600160e01b031961481a565b1592915050565b6040516001600160e01b031982166024820152600090819060440160408051601f19818403018152919052602080820180516001600160e01b03166301ffc9a760e01b178152825192935060009283928392909183918a617530fa92503d9150600051905082801561488d575060208210155b80156148995750600081115b979650505050505050565b5080546148b0906152ee565b6000825580601f106148c0575050565b601f016020900490600052602060002090810190610e8c91906148ff565b5080546000825560020290600052602060002090810190610e8c9190614914565b5b808211156141745760008155600101614900565b8082111561417457600061492882826148a4565b6149366001830160006148a4565b50600201614914565b6001600160e01b031981168114610e8c57600080fd5b60006020828403121561496757600080fd5b8135613fe88161493f565b60008083601f84011261498457600080fd5b5081356001600160401b0381111561499b57600080fd5b6020830191508360208285010111156149b357600080fd5b9250929050565b6000806000806000606086880312156149d257600080fd5b85356001600160401b03808211156149e957600080fd5b6149f589838a01614972565b90975095506020880135915080821115614a0e57600080fd5b50614a1b88828901614972565b96999598509660400135949350505050565b60005b83811015614a48578181015183820152602001614a30565b50506000910152565b60008151808452614a69816020860160208601614a2d565b601f01601f19169290920160200192915050565b602081526000613fe86020830184614a51565b600060208284031215614aa257600080fd5b5035919050565b80356001600160a01b038116811461141e57600080fd5b60008060408385031215614ad357600080fd5b614adc83614aa9565b946020939093013593505050565b60006020808352835160a082850152614b0660c0850182614a51565b905081850151601f19604081878503016040880152614b258484614a51565b93506040880151925081878503016060880152614b428484614a51565b93506060880151925081878503016080880152614b5f8484614a51565b6080890151888203840160a08a015280518083529195508601935085850190600581901b8601870160005b82811015614bd8578588830301845286518051868452614bac87850182614a51565b918b0151848303858d0152919050614bc48183614a51565b988b0198958b019593505050600101614b8a565b509a9950505050505050505050565b600080600080600060808688031215614bff57600080fd5b614c0886614aa9565b9450614c1660208701614aa9565b93506040860135925060608601356001600160401b03811115614c3857600080fd5b614c4488828901614972565b969995985093965092949392505050565b600080600060608486031215614c6a57600080fd5b8335925060208401359150614c8160408501614aa9565b90509250925092565b634e487b7160e01b600052602160045260246000fd5b60048110610e8c57610e8c614c8a565b60208101614cbd83614ca0565b91905290565b803563ffffffff8116811461141e57600080fd5b60008060408385031215614cea57600080fd5b614cf383614cc3565b9150602083013560048110614d0757600080fd5b809150509250929050565b600080600060608486031215614d2757600080fd5b614d3084614aa9565b9250614d3e60208501614aa9565b9150604084013590509250925092565b60008060408385031215614d6157600080fd5b82359150614d7160208401614aa9565b90509250929050565b600080600060608486031215614d8f57600080fd5b505081359360208301359350604090920135919050565b60008060408385031215614db957600080fd5b82359150614d7160208401614cc3565b60008060208385031215614ddc57600080fd5b82356001600160401b03811115614df257600080fd5b614dfe85828601614972565b90969095509350505050565b60008060408385031215614e1d57600080fd5b614adc83614cc3565b600060208284031215614e3857600080fd5b613fe882614aa9565b600060208284031215614e5357600080fd5b813565ffffffffffff81168114613fe857600080fd5b60008060408385031215614e7c57600080fd5b50508035926020909101359150565b600060a0828403121561166f57600080fd5b60008060408385031215614eb057600080fd5b8235915060208301356001600160401b03811115614ecd57600080fd5b614ed985828601614e8b565b9150509250929050565b600060208284031215614ef557600080fd5b613fe882614cc3565b60008083601f840112614f1057600080fd5b5081356001600160401b03811115614f2757600080fd5b6020830191508360208260051b85010111156149b357600080fd5b600080600060408486031215614f5757600080fd5b614f6084614aa9565b925060208401356001600160401b03811115614f7b57600080fd5b614f8786828701614efe565b9497909650939450505050565b602081526001600160401b0382511660208201526000602083015160a06040840152614fc360c0840182614a51565b9050604084015160028110614fda57614fda614c8a565b806060850152506060840151601f19848303016080850152614ffc8282614a51565b91505063ffffffff60808501511660a08401528091505092915050565b6000806040838503121561502c57600080fd5b61503583614cc3565b9150614d7160208401614aa9565b60008060006060848603121561505857600080fd5b61506184614aa9565b92506020840135915060408401356001600160401b0381111561508357600080fd5b61508f86828701614e8b565b9150509250925092565b600080604083850312156150ac57600080fd5b6150b583614aa9565b915060208301358015158114614d0757600080fd5b634e487b7160e01b600052604160045260246000fd5b600080600080608085870312156150f657600080fd5b6150ff85614aa9565b935061510d60208601614aa9565b92506040850135915060608501356001600160401b038082111561513057600080fd5b818701915087601f83011261514457600080fd5b813581811115615156576151566150ca565b604051601f8201601f19908116603f0116810190838211818310171561517e5761517e6150ca565b816040528281528a602084870101111561519757600080fd5b82602086016020830137600060208483010152809550505050505092959194509250565b600080600080604085870312156151d157600080fd5b84356001600160401b03808211156151e857600080fd5b6151f488838901614efe565b9096509450602087013591508082111561520d57600080fd5b5061521a87828801614efe565b95989497509550505050565b6000806040838503121561523957600080fd5b61503583614aa9565b6000806040838503121561525557600080fd5b82356150358161493f565b6020808252825182820181905260009190848201906040850190845b818110156127585783518352928401929184019160010161527c565b634e487b7160e01b600052601160045260246000fd5b6000600182016152c0576152c0615298565b5060010190565b6001600160f81b038181168382160190808211156152e7576152e7615298565b5092915050565b600181811c9082168061530257607f821691505b60208210810361166f57634e487b7160e01b600052602260045260246000fd5b601f8211156117cc576000816000526020600020601f850160051c8101602086101561534b5750805b601f850160051c820191505b818110156113af57828155600101615357565b81516001600160401b03811115615383576153836150ca565b6153978161539184546152ee565b84615322565b602080601f8311600181146153cc57600084156153b45750858301515b600019600386901b1c1916600185901b1785556113af565b600085815260208120601f198616915b828110156153fb578886015182559484019460019091019084016153dc565b50858210156154195787850151600019600388901b60f8161c191681555b5050505050600190811b01905550565b81835281816020850137506000828201602090810191909152601f909101601f19169091010190565b606081526000615466606083018789615429565b8281036020840152615479818688615429565b9150508260408301529695505050505050565b92835260208301919091526001600160a01b0316604082015260600190565b6001600160e01b03199290921682526001600160a01b0316602082015260400190565b634e487b7160e01b600052603260045260246000fd5b6001600160401b038311156154fb576154fb6150ca565b61550f8361550983546152ee565b83615322565b6000601f841160018114615543576000851561552b5750838201355b600019600387901b1c1916600186901b178355611e4c565b600083815260209020601f19861690835b828110156155745786850135825560209485019460019092019101615554565b50868210156155915760001960f88860031b161c19848701351681555b505060018560011b0183555050505050565b6020815260006146c8602083018486615429565b63ffffffff83168152604081016155cd83614ca0565b8260208301529392505050565b81810381811115610ac457610ac4615298565b80820180821115610ac457610ac4615298565b600080845461560e816152ee565b60018281168015615626576001811461563b5761566a565b60ff198416875282151583028701945061566a565b8860005260208060002060005b858110156156615781548a820152908401908201615648565b50505082870194505b50505050835161567e818360208801614a2d565b01949350505050565b7f646174613a6170706c69636174696f6e2f6a736f6e3b6261736536342c0000008152600082516156bf81601d850160208701614a2d565b91909101601d0192915050565b60008235609e198336030181126156e257600080fd5b9190910192915050565b65ffffffffffff8181168382160190808211156152e7576152e7615298565b6000808335601e1984360301811261572257600080fd5b8301803591506001600160401b0382111561573c57600080fd5b6020019150368190038213156149b357600080fd5b6000808335601e1984360301811261576857600080fd5b8301803591506001600160401b0382111561578257600080fd5b6020019150600581901b36038213156149b357600080fd5b60008235603e198336030181126156e257600080fd5b6001600160a01b03858116825284166020820152604081018390526080606082018190526000906157e390830184614a51565b9695505050505050565b6000602082840312156157ff57600080fd5b8151613fe88161493f565b72021b63ab290283937bb34b232b91021b7b2329606d1b815260008251615838816013850160208701614a2d565b9190910160130192915050565b683d913730b6b2911d1160b91b8152825160009061586a816009850160208801614a2d565b701116113232b9b1b934b83a34b7b7111d1160791b600991840191820152835161589b81601a840160208801614a2d565b601160f91b601a9290910191820152601b01949350505050565b600083516158c7818460208801614a2d565b69161134b6b0b3b2911d1160b11b90830190815283516158ee81600a840160208801614a2d565b601160f91b600a9290910191820152600b01949350505050565b6000835161591a818460208801614a2d565b6716113ab936111d1160c11b908301908152835161593f816008840160208801614a2d565b601160f91b60089290910191820152600901949350505050565b6000845161596b818460208901614a2d565b7f2c2261747472696275746573223a7b226772616465223a22000000000000000090830190815284516159a5816018840160208901614a2d565b6a1116113234b3b4ba39911d60a91b6018929091019182015283516159d1816023840160208801614a2d565b6a2c22747261697473223a5b60a81b60239290910191820152602e0195945050505050565b60008251615a08818460208701614a2d565b600b60fa1b920191825250600101919050565b60008451615a2d818460208901614a2d565b612d9160f11b9083019081528451615a4c816002840160208901614a2d565b6211161160e91b600292909101918201528351615a70816005840160208801614a2d565b61225d60f01b6005929091019182015260070195945050505050565b60008251615a9e818460208701614a2d565b625d7d7d60e81b920191825250600301919050565b600082615ad057634e487b7160e01b600052601260045260246000fd5b500490565b8082028115828204841417610ac457610ac4615298565b65ffffffffffff8281168282160390808211156152e7576152e761529856fee96936c5a4ccb559e93af90724d9deaac580b12f4b2c2a3e3f7e64e7abf739306bd6b5318a46e5fff572d5e4258a20774aab40cc35ac7680654b9081fcc82f804142434445464748494a4b4c4d4e4f505152535455565758595a6162636465666768696a6b6c6d6e6f707172737475767778797a303132333435363738392b2f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a69715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc412050726f766964657220436f6465206f662074686520436c75652050726f746f636f6c2ea26469706673582212205ddd6892eaa69f5cdb36aeaea369428fb4a7357f635c0ea76073e85ed367f5d264736f6c63430008180033",
}

// ClueCodeABI is the input ABI used to generate the binding from.
// Deprecated: Use ClueCodeMetaData.ABI instead.
var ClueCodeABI = ClueCodeMetaData.ABI

// ClueCodeBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ClueCodeMetaData.Bin instead.
var ClueCodeBin = ClueCodeMetaData.Bin

// DeployClueCode deploys a new Ethereum contract, binding an instance of ClueCode to it.
func DeployClueCode(auth *bind.TransactOpts, backend bind.ContractBackend, admin common.Address, adminDelay *big.Int, minter common.Address, initialURI string) (common.Address, *types.Transaction, *ClueCode, error) {
	parsed, err := ClueCodeMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ClueCodeBin), backend, admin, adminDelay, minter, initialURI)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &ClueCode{ClueCodeCaller: ClueCodeCaller{contract: contract}, ClueCodeTransactor: ClueCodeTransactor{contract: contract}, ClueCodeFilterer: ClueCodeFilterer{contract: contract}}, nil
}

// ClueCode is an auto generated Go binding around an Ethereum contract.
type ClueCode struct {
	ClueCodeCaller     // Read-only binding to the contract
	ClueCodeTransactor // Write-only binding to the contract
	ClueCodeFilterer   // Log filterer for contract events
}

// ClueCodeCaller is an auto generated read-only Go binding around an Ethereum contract.
type ClueCodeCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueCodeTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ClueCodeTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueCodeFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ClueCodeFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueCodeSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ClueCodeSession struct {
	Contract     *ClueCode         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ClueCodeCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ClueCodeCallerSession struct {
	Contract *ClueCodeCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// ClueCodeTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ClueCodeTransactorSession struct {
	Contract     *ClueCodeTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// ClueCodeRaw is an auto generated low-level Go binding around an Ethereum contract.
type ClueCodeRaw struct {
	Contract *ClueCode // Generic contract binding to access the raw methods on
}

// ClueCodeCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ClueCodeCallerRaw struct {
	Contract *ClueCodeCaller // Generic read-only contract binding to access the raw methods on
}

// ClueCodeTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ClueCodeTransactorRaw struct {
	Contract *ClueCodeTransactor // Generic write-only contract binding to access the raw methods on
}

// NewClueCode creates a new instance of ClueCode, bound to a specific deployed contract.
func NewClueCode(address common.Address, backend bind.ContractBackend) (*ClueCode, error) {
	contract, err := bindClueCode(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ClueCode{ClueCodeCaller: ClueCodeCaller{contract: contract}, ClueCodeTransactor: ClueCodeTransactor{contract: contract}, ClueCodeFilterer: ClueCodeFilterer{contract: contract}}, nil
}

// NewClueCodeCaller creates a new read-only instance of ClueCode, bound to a specific deployed contract.
func NewClueCodeCaller(address common.Address, caller bind.ContractCaller) (*ClueCodeCaller, error) {
	contract, err := bindClueCode(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ClueCodeCaller{contract: contract}, nil
}

// NewClueCodeTransactor creates a new write-only instance of ClueCode, bound to a specific deployed contract.
func NewClueCodeTransactor(address common.Address, transactor bind.ContractTransactor) (*ClueCodeTransactor, error) {
	contract, err := bindClueCode(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ClueCodeTransactor{contract: contract}, nil
}

// NewClueCodeFilterer creates a new log filterer instance of ClueCode, bound to a specific deployed contract.
func NewClueCodeFilterer(address common.Address, filterer bind.ContractFilterer) (*ClueCodeFilterer, error) {
	contract, err := bindClueCode(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ClueCodeFilterer{contract: contract}, nil
}

// bindClueCode binds a generic wrapper to an already deployed contract.
func bindClueCode(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ClueCodeMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueCode *ClueCodeRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueCode.Contract.ClueCodeCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueCode *ClueCodeRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueCode.Contract.ClueCodeTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueCode *ClueCodeRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueCode.Contract.ClueCodeTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueCode *ClueCodeCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueCode.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueCode *ClueCodeTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueCode.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueCode *ClueCodeTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueCode.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueCode *ClueCodeCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueCode *ClueCodeSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _ClueCode.Contract.DEFAULTADMINROLE(&_ClueCode.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueCode *ClueCodeCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _ClueCode.Contract.DEFAULTADMINROLE(&_ClueCode.CallOpts)
}

// MAXSUPPLY is a free data retrieval call binding the contract method 0x32cb6b0c.
//
// Solidity: function MAX_SUPPLY() view returns(uint256)
func (_ClueCode *ClueCodeCaller) MAXSUPPLY(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "MAX_SUPPLY")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXSUPPLY is a free data retrieval call binding the contract method 0x32cb6b0c.
//
// Solidity: function MAX_SUPPLY() view returns(uint256)
func (_ClueCode *ClueCodeSession) MAXSUPPLY() (*big.Int, error) {
	return _ClueCode.Contract.MAXSUPPLY(&_ClueCode.CallOpts)
}

// MAXSUPPLY is a free data retrieval call binding the contract method 0x32cb6b0c.
//
// Solidity: function MAX_SUPPLY() view returns(uint256)
func (_ClueCode *ClueCodeCallerSession) MAXSUPPLY() (*big.Int, error) {
	return _ClueCode.Contract.MAXSUPPLY(&_ClueCode.CallOpts)
}

// METADATAROLE is a free data retrieval call binding the contract method 0x38841782.
//
// Solidity: function METADATA_ROLE() view returns(bytes32)
func (_ClueCode *ClueCodeCaller) METADATAROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "METADATA_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// METADATAROLE is a free data retrieval call binding the contract method 0x38841782.
//
// Solidity: function METADATA_ROLE() view returns(bytes32)
func (_ClueCode *ClueCodeSession) METADATAROLE() ([32]byte, error) {
	return _ClueCode.Contract.METADATAROLE(&_ClueCode.CallOpts)
}

// METADATAROLE is a free data retrieval call binding the contract method 0x38841782.
//
// Solidity: function METADATA_ROLE() view returns(bytes32)
func (_ClueCode *ClueCodeCallerSession) METADATAROLE() ([32]byte, error) {
	return _ClueCode.Contract.METADATAROLE(&_ClueCode.CallOpts)
}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_ClueCode *ClueCodeCaller) MINTERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "MINTER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_ClueCode *ClueCodeSession) MINTERROLE() ([32]byte, error) {
	return _ClueCode.Contract.MINTERROLE(&_ClueCode.CallOpts)
}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_ClueCode *ClueCodeCallerSession) MINTERROLE() ([32]byte, error) {
	return _ClueCode.Contract.MINTERROLE(&_ClueCode.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_ClueCode *ClueCodeCaller) BalanceOf(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "balanceOf", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_ClueCode *ClueCodeSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _ClueCode.Contract.BalanceOf(&_ClueCode.CallOpts, owner)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256)
func (_ClueCode *ClueCodeCallerSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _ClueCode.Contract.BalanceOf(&_ClueCode.CallOpts, owner)
}

// BaseURI is a free data retrieval call binding the contract method 0x6c0360eb.
//
// Solidity: function baseURI() view returns(string)
func (_ClueCode *ClueCodeCaller) BaseURI(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "baseURI")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// BaseURI is a free data retrieval call binding the contract method 0x6c0360eb.
//
// Solidity: function baseURI() view returns(string)
func (_ClueCode *ClueCodeSession) BaseURI() (string, error) {
	return _ClueCode.Contract.BaseURI(&_ClueCode.CallOpts)
}

// BaseURI is a free data retrieval call binding the contract method 0x6c0360eb.
//
// Solidity: function baseURI() view returns(string)
func (_ClueCode *ClueCodeCallerSession) BaseURI() (string, error) {
	return _ClueCode.Contract.BaseURI(&_ClueCode.CallOpts)
}

// Canonical is a free data retrieval call binding the contract method 0xc15b3417.
//
// Solidity: function canonical(uint256 code) pure returns(string)
func (_ClueCode *ClueCodeCaller) Canonical(opts *bind.CallOpts, code *big.Int) (string, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "canonical", code)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Canonical is a free data retrieval call binding the contract method 0xc15b3417.
//
// Solidity: function canonical(uint256 code) pure returns(string)
func (_ClueCode *ClueCodeSession) Canonical(code *big.Int) (string, error) {
	return _ClueCode.Contract.Canonical(&_ClueCode.CallOpts, code)
}

// Canonical is a free data retrieval call binding the contract method 0xc15b3417.
//
// Solidity: function canonical(uint256 code) pure returns(string)
func (_ClueCode *ClueCodeCallerSession) Canonical(code *big.Int) (string, error) {
	return _ClueCode.Contract.Canonical(&_ClueCode.CallOpts, code)
}

// CodeFrozen is a free data retrieval call binding the contract method 0x8a49dc59.
//
// Solidity: function codeFrozen(uint256 ) view returns(bool)
func (_ClueCode *ClueCodeCaller) CodeFrozen(opts *bind.CallOpts, arg0 *big.Int) (bool, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "codeFrozen", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CodeFrozen is a free data retrieval call binding the contract method 0x8a49dc59.
//
// Solidity: function codeFrozen(uint256 ) view returns(bool)
func (_ClueCode *ClueCodeSession) CodeFrozen(arg0 *big.Int) (bool, error) {
	return _ClueCode.Contract.CodeFrozen(&_ClueCode.CallOpts, arg0)
}

// CodeFrozen is a free data retrieval call binding the contract method 0x8a49dc59.
//
// Solidity: function codeFrozen(uint256 ) view returns(bool)
func (_ClueCode *ClueCodeCallerSession) CodeFrozen(arg0 *big.Int) (bool, error) {
	return _ClueCode.Contract.CodeFrozen(&_ClueCode.CallOpts, arg0)
}

// CodeOrg is a free data retrieval call binding the contract method 0x758753be.
//
// Solidity: function codeOrg(uint32 code) view returns(uint256)
func (_ClueCode *ClueCodeCaller) CodeOrg(opts *bind.CallOpts, code uint32) (*big.Int, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "codeOrg", code)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CodeOrg is a free data retrieval call binding the contract method 0x758753be.
//
// Solidity: function codeOrg(uint32 code) view returns(uint256)
func (_ClueCode *ClueCodeSession) CodeOrg(code uint32) (*big.Int, error) {
	return _ClueCode.Contract.CodeOrg(&_ClueCode.CallOpts, code)
}

// CodeOrg is a free data retrieval call binding the contract method 0x758753be.
//
// Solidity: function codeOrg(uint32 code) view returns(uint256)
func (_ClueCode *ClueCodeCallerSession) CodeOrg(code uint32) (*big.Int, error) {
	return _ClueCode.Contract.CodeOrg(&_ClueCode.CallOpts, code)
}

// CodeStatus is a free data retrieval call binding the contract method 0xe7402d2a.
//
// Solidity: function codeStatus(uint32 code) view returns(uint8)
func (_ClueCode *ClueCodeCaller) CodeStatus(opts *bind.CallOpts, code uint32) (uint8, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "codeStatus", code)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// CodeStatus is a free data retrieval call binding the contract method 0xe7402d2a.
//
// Solidity: function codeStatus(uint32 code) view returns(uint8)
func (_ClueCode *ClueCodeSession) CodeStatus(code uint32) (uint8, error) {
	return _ClueCode.Contract.CodeStatus(&_ClueCode.CallOpts, code)
}

// CodeStatus is a free data retrieval call binding the contract method 0xe7402d2a.
//
// Solidity: function codeStatus(uint32 code) view returns(uint8)
func (_ClueCode *ClueCodeCallerSession) CodeStatus(code uint32) (uint8, error) {
	return _ClueCode.Contract.CodeStatus(&_ClueCode.CallOpts, code)
}

// DefaultAdmin is a free data retrieval call binding the contract method 0x84ef8ffc.
//
// Solidity: function defaultAdmin() view returns(address)
func (_ClueCode *ClueCodeCaller) DefaultAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "defaultAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DefaultAdmin is a free data retrieval call binding the contract method 0x84ef8ffc.
//
// Solidity: function defaultAdmin() view returns(address)
func (_ClueCode *ClueCodeSession) DefaultAdmin() (common.Address, error) {
	return _ClueCode.Contract.DefaultAdmin(&_ClueCode.CallOpts)
}

// DefaultAdmin is a free data retrieval call binding the contract method 0x84ef8ffc.
//
// Solidity: function defaultAdmin() view returns(address)
func (_ClueCode *ClueCodeCallerSession) DefaultAdmin() (common.Address, error) {
	return _ClueCode.Contract.DefaultAdmin(&_ClueCode.CallOpts)
}

// DefaultAdminDelay is a free data retrieval call binding the contract method 0xcc8463c8.
//
// Solidity: function defaultAdminDelay() view returns(uint48)
func (_ClueCode *ClueCodeCaller) DefaultAdminDelay(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "defaultAdminDelay")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultAdminDelay is a free data retrieval call binding the contract method 0xcc8463c8.
//
// Solidity: function defaultAdminDelay() view returns(uint48)
func (_ClueCode *ClueCodeSession) DefaultAdminDelay() (*big.Int, error) {
	return _ClueCode.Contract.DefaultAdminDelay(&_ClueCode.CallOpts)
}

// DefaultAdminDelay is a free data retrieval call binding the contract method 0xcc8463c8.
//
// Solidity: function defaultAdminDelay() view returns(uint48)
func (_ClueCode *ClueCodeCallerSession) DefaultAdminDelay() (*big.Int, error) {
	return _ClueCode.Contract.DefaultAdminDelay(&_ClueCode.CallOpts)
}

// DefaultAdminDelayIncreaseWait is a free data retrieval call binding the contract method 0x022d63fb.
//
// Solidity: function defaultAdminDelayIncreaseWait() view returns(uint48)
func (_ClueCode *ClueCodeCaller) DefaultAdminDelayIncreaseWait(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "defaultAdminDelayIncreaseWait")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultAdminDelayIncreaseWait is a free data retrieval call binding the contract method 0x022d63fb.
//
// Solidity: function defaultAdminDelayIncreaseWait() view returns(uint48)
func (_ClueCode *ClueCodeSession) DefaultAdminDelayIncreaseWait() (*big.Int, error) {
	return _ClueCode.Contract.DefaultAdminDelayIncreaseWait(&_ClueCode.CallOpts)
}

// DefaultAdminDelayIncreaseWait is a free data retrieval call binding the contract method 0x022d63fb.
//
// Solidity: function defaultAdminDelayIncreaseWait() view returns(uint48)
func (_ClueCode *ClueCodeCallerSession) DefaultAdminDelayIncreaseWait() (*big.Int, error) {
	return _ClueCode.Contract.DefaultAdminDelayIncreaseWait(&_ClueCode.CallOpts)
}

// GetApproved is a free data retrieval call binding the contract method 0x081812fc.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (_ClueCode *ClueCodeCaller) GetApproved(opts *bind.CallOpts, tokenId *big.Int) (common.Address, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "getApproved", tokenId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetApproved is a free data retrieval call binding the contract method 0x081812fc.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (_ClueCode *ClueCodeSession) GetApproved(tokenId *big.Int) (common.Address, error) {
	return _ClueCode.Contract.GetApproved(&_ClueCode.CallOpts, tokenId)
}

// GetApproved is a free data retrieval call binding the contract method 0x081812fc.
//
// Solidity: function getApproved(uint256 tokenId) view returns(address)
func (_ClueCode *ClueCodeCallerSession) GetApproved(tokenId *big.Int) (common.Address, error) {
	return _ClueCode.Contract.GetApproved(&_ClueCode.CallOpts, tokenId)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueCode *ClueCodeCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueCode *ClueCodeSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _ClueCode.Contract.GetRoleAdmin(&_ClueCode.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueCode *ClueCodeCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _ClueCode.Contract.GetRoleAdmin(&_ClueCode.CallOpts, role)
}

// GradeOf is a free data retrieval call binding the contract method 0x1ac9a7d2.
//
// Solidity: function gradeOf(uint256 code) pure returns(uint8 g)
func (_ClueCode *ClueCodeCaller) GradeOf(opts *bind.CallOpts, code *big.Int) (uint8, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "gradeOf", code)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GradeOf is a free data retrieval call binding the contract method 0x1ac9a7d2.
//
// Solidity: function gradeOf(uint256 code) pure returns(uint8 g)
func (_ClueCode *ClueCodeSession) GradeOf(code *big.Int) (uint8, error) {
	return _ClueCode.Contract.GradeOf(&_ClueCode.CallOpts, code)
}

// GradeOf is a free data retrieval call binding the contract method 0x1ac9a7d2.
//
// Solidity: function gradeOf(uint256 code) pure returns(uint8 g)
func (_ClueCode *ClueCodeCallerSession) GradeOf(code *big.Int) (uint8, error) {
	return _ClueCode.Contract.GradeOf(&_ClueCode.CallOpts, code)
}

// HasMetadata is a free data retrieval call binding the contract method 0xc7c02bf5.
//
// Solidity: function hasMetadata(uint256 code) view returns(bool)
func (_ClueCode *ClueCodeCaller) HasMetadata(opts *bind.CallOpts, code *big.Int) (bool, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "hasMetadata", code)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasMetadata is a free data retrieval call binding the contract method 0xc7c02bf5.
//
// Solidity: function hasMetadata(uint256 code) view returns(bool)
func (_ClueCode *ClueCodeSession) HasMetadata(code *big.Int) (bool, error) {
	return _ClueCode.Contract.HasMetadata(&_ClueCode.CallOpts, code)
}

// HasMetadata is a free data retrieval call binding the contract method 0xc7c02bf5.
//
// Solidity: function hasMetadata(uint256 code) view returns(bool)
func (_ClueCode *ClueCodeCallerSession) HasMetadata(code *big.Int) (bool, error) {
	return _ClueCode.Contract.HasMetadata(&_ClueCode.CallOpts, code)
}

// HasOrgRole is a free data retrieval call binding the contract method 0x852e86ab.
//
// Solidity: function hasOrgRole(uint256 orgId, bytes32 role, address account) view returns(bool)
func (_ClueCode *ClueCodeCaller) HasOrgRole(opts *bind.CallOpts, orgId *big.Int, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "hasOrgRole", orgId, role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasOrgRole is a free data retrieval call binding the contract method 0x852e86ab.
//
// Solidity: function hasOrgRole(uint256 orgId, bytes32 role, address account) view returns(bool)
func (_ClueCode *ClueCodeSession) HasOrgRole(orgId *big.Int, role [32]byte, account common.Address) (bool, error) {
	return _ClueCode.Contract.HasOrgRole(&_ClueCode.CallOpts, orgId, role, account)
}

// HasOrgRole is a free data retrieval call binding the contract method 0x852e86ab.
//
// Solidity: function hasOrgRole(uint256 orgId, bytes32 role, address account) view returns(bool)
func (_ClueCode *ClueCodeCallerSession) HasOrgRole(orgId *big.Int, role [32]byte, account common.Address) (bool, error) {
	return _ClueCode.Contract.HasOrgRole(&_ClueCode.CallOpts, orgId, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueCode *ClueCodeCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueCode *ClueCodeSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _ClueCode.Contract.HasRole(&_ClueCode.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueCode *ClueCodeCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _ClueCode.Contract.HasRole(&_ClueCode.CallOpts, role, account)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (_ClueCode *ClueCodeCaller) IsApprovedForAll(opts *bind.CallOpts, owner common.Address, operator common.Address) (bool, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "isApprovedForAll", owner, operator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (_ClueCode *ClueCodeSession) IsApprovedForAll(owner common.Address, operator common.Address) (bool, error) {
	return _ClueCode.Contract.IsApprovedForAll(&_ClueCode.CallOpts, owner, operator)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address operator) view returns(bool)
func (_ClueCode *ClueCodeCallerSession) IsApprovedForAll(owner common.Address, operator common.Address) (bool, error) {
	return _ClueCode.Contract.IsApprovedForAll(&_ClueCode.CallOpts, owner, operator)
}

// IsMinted is a free data retrieval call binding the contract method 0x33c41a90.
//
// Solidity: function isMinted(uint256 code) view returns(bool)
func (_ClueCode *ClueCodeCaller) IsMinted(opts *bind.CallOpts, code *big.Int) (bool, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "isMinted", code)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsMinted is a free data retrieval call binding the contract method 0x33c41a90.
//
// Solidity: function isMinted(uint256 code) view returns(bool)
func (_ClueCode *ClueCodeSession) IsMinted(code *big.Int) (bool, error) {
	return _ClueCode.Contract.IsMinted(&_ClueCode.CallOpts, code)
}

// IsMinted is a free data retrieval call binding the contract method 0x33c41a90.
//
// Solidity: function isMinted(uint256 code) view returns(bool)
func (_ClueCode *ClueCodeCallerSession) IsMinted(code *big.Int) (bool, error) {
	return _ClueCode.Contract.IsMinted(&_ClueCode.CallOpts, code)
}

// IsValidCode is a free data retrieval call binding the contract method 0x1a3eb71e.
//
// Solidity: function isValidCode(uint256 code) pure returns(bool)
func (_ClueCode *ClueCodeCaller) IsValidCode(opts *bind.CallOpts, code *big.Int) (bool, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "isValidCode", code)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsValidCode is a free data retrieval call binding the contract method 0x1a3eb71e.
//
// Solidity: function isValidCode(uint256 code) pure returns(bool)
func (_ClueCode *ClueCodeSession) IsValidCode(code *big.Int) (bool, error) {
	return _ClueCode.Contract.IsValidCode(&_ClueCode.CallOpts, code)
}

// IsValidCode is a free data retrieval call binding the contract method 0x1a3eb71e.
//
// Solidity: function isValidCode(uint256 code) pure returns(bool)
func (_ClueCode *ClueCodeCallerSession) IsValidCode(code *big.Int) (bool, error) {
	return _ClueCode.Contract.IsValidCode(&_ClueCode.CallOpts, code)
}

// Metadata is a free data retrieval call binding the contract method 0xe3684e39.
//
// Solidity: function metadata(uint256 code) view returns(string)
func (_ClueCode *ClueCodeCaller) Metadata(opts *bind.CallOpts, code *big.Int) (string, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "metadata", code)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Metadata is a free data retrieval call binding the contract method 0xe3684e39.
//
// Solidity: function metadata(uint256 code) view returns(string)
func (_ClueCode *ClueCodeSession) Metadata(code *big.Int) (string, error) {
	return _ClueCode.Contract.Metadata(&_ClueCode.CallOpts, code)
}

// Metadata is a free data retrieval call binding the contract method 0xe3684e39.
//
// Solidity: function metadata(uint256 code) view returns(string)
func (_ClueCode *ClueCodeCallerSession) Metadata(code *big.Int) (string, error) {
	return _ClueCode.Contract.Metadata(&_ClueCode.CallOpts, code)
}

// MetadataFrozen is a free data retrieval call binding the contract method 0xfb3cc6c2.
//
// Solidity: function metadataFrozen() view returns(bool)
func (_ClueCode *ClueCodeCaller) MetadataFrozen(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "metadataFrozen")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// MetadataFrozen is a free data retrieval call binding the contract method 0xfb3cc6c2.
//
// Solidity: function metadataFrozen() view returns(bool)
func (_ClueCode *ClueCodeSession) MetadataFrozen() (bool, error) {
	return _ClueCode.Contract.MetadataFrozen(&_ClueCode.CallOpts)
}

// MetadataFrozen is a free data retrieval call binding the contract method 0xfb3cc6c2.
//
// Solidity: function metadataFrozen() view returns(bool)
func (_ClueCode *ClueCodeCallerSession) MetadataFrozen() (bool, error) {
	return _ClueCode.Contract.MetadataFrozen(&_ClueCode.CallOpts)
}

// MetadataOf is a free data retrieval call binding the contract method 0x0ef7cc8e.
//
// Solidity: function metadataOf(uint256 code) view returns((string,string,string,string,(string,string)[]))
func (_ClueCode *ClueCodeCaller) MetadataOf(opts *bind.CallOpts, code *big.Int) (IClueCodeCodeMetadata, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "metadataOf", code)

	if err != nil {
		return *new(IClueCodeCodeMetadata), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueCodeCodeMetadata)).(*IClueCodeCodeMetadata)

	return out0, err

}

// MetadataOf is a free data retrieval call binding the contract method 0x0ef7cc8e.
//
// Solidity: function metadataOf(uint256 code) view returns((string,string,string,string,(string,string)[]))
func (_ClueCode *ClueCodeSession) MetadataOf(code *big.Int) (IClueCodeCodeMetadata, error) {
	return _ClueCode.Contract.MetadataOf(&_ClueCode.CallOpts, code)
}

// MetadataOf is a free data retrieval call binding the contract method 0x0ef7cc8e.
//
// Solidity: function metadataOf(uint256 code) view returns((string,string,string,string,(string,string)[]))
func (_ClueCode *ClueCodeCallerSession) MetadataOf(code *big.Int) (IClueCodeCodeMetadata, error) {
	return _ClueCode.Contract.MetadataOf(&_ClueCode.CallOpts, code)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ClueCode *ClueCodeCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ClueCode *ClueCodeSession) Name() (string, error) {
	return _ClueCode.Contract.Name(&_ClueCode.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ClueCode *ClueCodeCallerSession) Name() (string, error) {
	return _ClueCode.Contract.Name(&_ClueCode.CallOpts)
}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 , bytes ) view returns(bytes4)
func (_ClueCode *ClueCodeCaller) OnERC721Received(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 []byte) ([4]byte, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "onERC721Received", arg0, arg1, arg2, arg3)

	if err != nil {
		return *new([4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)

	return out0, err

}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 , bytes ) view returns(bytes4)
func (_ClueCode *ClueCodeSession) OnERC721Received(arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 []byte) ([4]byte, error) {
	return _ClueCode.Contract.OnERC721Received(&_ClueCode.CallOpts, arg0, arg1, arg2, arg3)
}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 , bytes ) view returns(bytes4)
func (_ClueCode *ClueCodeCallerSession) OnERC721Received(arg0 common.Address, arg1 common.Address, arg2 *big.Int, arg3 []byte) ([4]byte, error) {
	return _ClueCode.Contract.OnERC721Received(&_ClueCode.CallOpts, arg0, arg1, arg2, arg3)
}

// OrganisationOf is a free data retrieval call binding the contract method 0x78c7c8b4.
//
// Solidity: function organisationOf(uint256 orgId) view returns((uint64,string,uint8,string,uint32))
func (_ClueCode *ClueCodeCaller) OrganisationOf(opts *bind.CallOpts, orgId *big.Int) (IClueProviderCodeOrganisation, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "organisationOf", orgId)

	if err != nil {
		return *new(IClueProviderCodeOrganisation), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueProviderCodeOrganisation)).(*IClueProviderCodeOrganisation)

	return out0, err

}

// OrganisationOf is a free data retrieval call binding the contract method 0x78c7c8b4.
//
// Solidity: function organisationOf(uint256 orgId) view returns((uint64,string,uint8,string,uint32))
func (_ClueCode *ClueCodeSession) OrganisationOf(orgId *big.Int) (IClueProviderCodeOrganisation, error) {
	return _ClueCode.Contract.OrganisationOf(&_ClueCode.CallOpts, orgId)
}

// OrganisationOf is a free data retrieval call binding the contract method 0x78c7c8b4.
//
// Solidity: function organisationOf(uint256 orgId) view returns((uint64,string,uint8,string,uint32))
func (_ClueCode *ClueCodeCallerSession) OrganisationOf(orgId *big.Int) (IClueProviderCodeOrganisation, error) {
	return _ClueCode.Contract.OrganisationOf(&_ClueCode.CallOpts, orgId)
}

// OrganisationSigner is a free data retrieval call binding the contract method 0x2771ccf5.
//
// Solidity: function organisationSigner(uint256 orgId) view returns(bytes32)
func (_ClueCode *ClueCodeCaller) OrganisationSigner(opts *bind.CallOpts, orgId *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "organisationSigner", orgId)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// OrganisationSigner is a free data retrieval call binding the contract method 0x2771ccf5.
//
// Solidity: function organisationSigner(uint256 orgId) view returns(bytes32)
func (_ClueCode *ClueCodeSession) OrganisationSigner(orgId *big.Int) ([32]byte, error) {
	return _ClueCode.Contract.OrganisationSigner(&_ClueCode.CallOpts, orgId)
}

// OrganisationSigner is a free data retrieval call binding the contract method 0x2771ccf5.
//
// Solidity: function organisationSigner(uint256 orgId) view returns(bytes32)
func (_ClueCode *ClueCodeCallerSession) OrganisationSigner(orgId *big.Int) ([32]byte, error) {
	return _ClueCode.Contract.OrganisationSigner(&_ClueCode.CallOpts, orgId)
}

// OrganisationSignersOf is a free data retrieval call binding the contract method 0xebc29b4b.
//
// Solidity: function organisationSignersOf(uint256 orgId) view returns(bytes32[])
func (_ClueCode *ClueCodeCaller) OrganisationSignersOf(opts *bind.CallOpts, orgId *big.Int) ([][32]byte, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "organisationSignersOf", orgId)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// OrganisationSignersOf is a free data retrieval call binding the contract method 0xebc29b4b.
//
// Solidity: function organisationSignersOf(uint256 orgId) view returns(bytes32[])
func (_ClueCode *ClueCodeSession) OrganisationSignersOf(orgId *big.Int) ([][32]byte, error) {
	return _ClueCode.Contract.OrganisationSignersOf(&_ClueCode.CallOpts, orgId)
}

// OrganisationSignersOf is a free data retrieval call binding the contract method 0xebc29b4b.
//
// Solidity: function organisationSignersOf(uint256 orgId) view returns(bytes32[])
func (_ClueCode *ClueCodeCallerSession) OrganisationSignersOf(orgId *big.Int) ([][32]byte, error) {
	return _ClueCode.Contract.OrganisationSignersOf(&_ClueCode.CallOpts, orgId)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClueCode *ClueCodeCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClueCode *ClueCodeSession) Owner() (common.Address, error) {
	return _ClueCode.Contract.Owner(&_ClueCode.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClueCode *ClueCodeCallerSession) Owner() (common.Address, error) {
	return _ClueCode.Contract.Owner(&_ClueCode.CallOpts)
}

// OwnerOf is a free data retrieval call binding the contract method 0x6352211e.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (_ClueCode *ClueCodeCaller) OwnerOf(opts *bind.CallOpts, tokenId *big.Int) (common.Address, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "ownerOf", tokenId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OwnerOf is a free data retrieval call binding the contract method 0x6352211e.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (_ClueCode *ClueCodeSession) OwnerOf(tokenId *big.Int) (common.Address, error) {
	return _ClueCode.Contract.OwnerOf(&_ClueCode.CallOpts, tokenId)
}

// OwnerOf is a free data retrieval call binding the contract method 0x6352211e.
//
// Solidity: function ownerOf(uint256 tokenId) view returns(address)
func (_ClueCode *ClueCodeCallerSession) OwnerOf(tokenId *big.Int) (common.Address, error) {
	return _ClueCode.Contract.OwnerOf(&_ClueCode.CallOpts, tokenId)
}

// PendingDefaultAdmin is a free data retrieval call binding the contract method 0xcf6eefb7.
//
// Solidity: function pendingDefaultAdmin() view returns(address newAdmin, uint48 schedule)
func (_ClueCode *ClueCodeCaller) PendingDefaultAdmin(opts *bind.CallOpts) (struct {
	NewAdmin common.Address
	Schedule *big.Int
}, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "pendingDefaultAdmin")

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
func (_ClueCode *ClueCodeSession) PendingDefaultAdmin() (struct {
	NewAdmin common.Address
	Schedule *big.Int
}, error) {
	return _ClueCode.Contract.PendingDefaultAdmin(&_ClueCode.CallOpts)
}

// PendingDefaultAdmin is a free data retrieval call binding the contract method 0xcf6eefb7.
//
// Solidity: function pendingDefaultAdmin() view returns(address newAdmin, uint48 schedule)
func (_ClueCode *ClueCodeCallerSession) PendingDefaultAdmin() (struct {
	NewAdmin common.Address
	Schedule *big.Int
}, error) {
	return _ClueCode.Contract.PendingDefaultAdmin(&_ClueCode.CallOpts)
}

// PendingDefaultAdminDelay is a free data retrieval call binding the contract method 0xa1eda53c.
//
// Solidity: function pendingDefaultAdminDelay() view returns(uint48 newDelay, uint48 schedule)
func (_ClueCode *ClueCodeCaller) PendingDefaultAdminDelay(opts *bind.CallOpts) (struct {
	NewDelay *big.Int
	Schedule *big.Int
}, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "pendingDefaultAdminDelay")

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
func (_ClueCode *ClueCodeSession) PendingDefaultAdminDelay() (struct {
	NewDelay *big.Int
	Schedule *big.Int
}, error) {
	return _ClueCode.Contract.PendingDefaultAdminDelay(&_ClueCode.CallOpts)
}

// PendingDefaultAdminDelay is a free data retrieval call binding the contract method 0xa1eda53c.
//
// Solidity: function pendingDefaultAdminDelay() view returns(uint48 newDelay, uint48 schedule)
func (_ClueCode *ClueCodeCallerSession) PendingDefaultAdminDelay() (struct {
	NewDelay *big.Int
	Schedule *big.Int
}, error) {
	return _ClueCode.Contract.PendingDefaultAdminDelay(&_ClueCode.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueCode *ClueCodeCaller) SupportsInterface(opts *bind.CallOpts, id [4]byte) (bool, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "supportsInterface", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueCode *ClueCodeSession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueCode.Contract.SupportsInterface(&_ClueCode.CallOpts, id)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueCode *ClueCodeCallerSession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueCode.Contract.SupportsInterface(&_ClueCode.CallOpts, id)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ClueCode *ClueCodeCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ClueCode *ClueCodeSession) Symbol() (string, error) {
	return _ClueCode.Contract.Symbol(&_ClueCode.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ClueCode *ClueCodeCallerSession) Symbol() (string, error) {
	return _ClueCode.Contract.Symbol(&_ClueCode.CallOpts)
}

// TokenURI is a free data retrieval call binding the contract method 0xc87b56dd.
//
// Solidity: function tokenURI(uint256 code) view returns(string)
func (_ClueCode *ClueCodeCaller) TokenURI(opts *bind.CallOpts, code *big.Int) (string, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "tokenURI", code)

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// TokenURI is a free data retrieval call binding the contract method 0xc87b56dd.
//
// Solidity: function tokenURI(uint256 code) view returns(string)
func (_ClueCode *ClueCodeSession) TokenURI(code *big.Int) (string, error) {
	return _ClueCode.Contract.TokenURI(&_ClueCode.CallOpts, code)
}

// TokenURI is a free data retrieval call binding the contract method 0xc87b56dd.
//
// Solidity: function tokenURI(uint256 code) view returns(string)
func (_ClueCode *ClueCodeCallerSession) TokenURI(code *big.Int) (string, error) {
	return _ClueCode.Contract.TokenURI(&_ClueCode.CallOpts, code)
}

// TotalMinted is a free data retrieval call binding the contract method 0xa2309ff8.
//
// Solidity: function totalMinted() view returns(uint256)
func (_ClueCode *ClueCodeCaller) TotalMinted(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "totalMinted")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalMinted is a free data retrieval call binding the contract method 0xa2309ff8.
//
// Solidity: function totalMinted() view returns(uint256)
func (_ClueCode *ClueCodeSession) TotalMinted() (*big.Int, error) {
	return _ClueCode.Contract.TotalMinted(&_ClueCode.CallOpts)
}

// TotalMinted is a free data retrieval call binding the contract method 0xa2309ff8.
//
// Solidity: function totalMinted() view returns(uint256)
func (_ClueCode *ClueCodeCallerSession) TotalMinted() (*big.Int, error) {
	return _ClueCode.Contract.TotalMinted(&_ClueCode.CallOpts)
}

// TotalOrganisation is a free data retrieval call binding the contract method 0xf7295169.
//
// Solidity: function totalOrganisation() view returns(uint248)
func (_ClueCode *ClueCodeCaller) TotalOrganisation(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "totalOrganisation")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalOrganisation is a free data retrieval call binding the contract method 0xf7295169.
//
// Solidity: function totalOrganisation() view returns(uint248)
func (_ClueCode *ClueCodeSession) TotalOrganisation() (*big.Int, error) {
	return _ClueCode.Contract.TotalOrganisation(&_ClueCode.CallOpts)
}

// TotalOrganisation is a free data retrieval call binding the contract method 0xf7295169.
//
// Solidity: function totalOrganisation() view returns(uint248)
func (_ClueCode *ClueCodeCallerSession) TotalOrganisation() (*big.Int, error) {
	return _ClueCode.Contract.TotalOrganisation(&_ClueCode.CallOpts)
}

// AcceptDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xcefc1429.
//
// Solidity: function acceptDefaultAdminTransfer() returns()
func (_ClueCode *ClueCodeTransactor) AcceptDefaultAdminTransfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "acceptDefaultAdminTransfer")
}

// AcceptDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xcefc1429.
//
// Solidity: function acceptDefaultAdminTransfer() returns()
func (_ClueCode *ClueCodeSession) AcceptDefaultAdminTransfer() (*types.Transaction, error) {
	return _ClueCode.Contract.AcceptDefaultAdminTransfer(&_ClueCode.TransactOpts)
}

// AcceptDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xcefc1429.
//
// Solidity: function acceptDefaultAdminTransfer() returns()
func (_ClueCode *ClueCodeTransactorSession) AcceptDefaultAdminTransfer() (*types.Transaction, error) {
	return _ClueCode.Contract.AcceptDefaultAdminTransfer(&_ClueCode.TransactOpts)
}

// AddOrganisationSigner is a paid mutator transaction binding the contract method 0xc22240e2.
//
// Solidity: function addOrganisationSigner(uint256 orgId, bytes32 signer) returns()
func (_ClueCode *ClueCodeTransactor) AddOrganisationSigner(opts *bind.TransactOpts, orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "addOrganisationSigner", orgId, signer)
}

// AddOrganisationSigner is a paid mutator transaction binding the contract method 0xc22240e2.
//
// Solidity: function addOrganisationSigner(uint256 orgId, bytes32 signer) returns()
func (_ClueCode *ClueCodeSession) AddOrganisationSigner(orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueCode.Contract.AddOrganisationSigner(&_ClueCode.TransactOpts, orgId, signer)
}

// AddOrganisationSigner is a paid mutator transaction binding the contract method 0xc22240e2.
//
// Solidity: function addOrganisationSigner(uint256 orgId, bytes32 signer) returns()
func (_ClueCode *ClueCodeTransactorSession) AddOrganisationSigner(orgId *big.Int, signer [32]byte) (*types.Transaction, error) {
	return _ClueCode.Contract.AddOrganisationSigner(&_ClueCode.TransactOpts, orgId, signer)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (_ClueCode *ClueCodeTransactor) Approve(opts *bind.TransactOpts, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "approve", to, tokenId)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (_ClueCode *ClueCodeSession) Approve(to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.Approve(&_ClueCode.TransactOpts, to, tokenId)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address to, uint256 tokenId) returns()
func (_ClueCode *ClueCodeTransactorSession) Approve(to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.Approve(&_ClueCode.TransactOpts, to, tokenId)
}

// BeginDefaultAdminTransfer is a paid mutator transaction binding the contract method 0x634e93da.
//
// Solidity: function beginDefaultAdminTransfer(address newAdmin) returns()
func (_ClueCode *ClueCodeTransactor) BeginDefaultAdminTransfer(opts *bind.TransactOpts, newAdmin common.Address) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "beginDefaultAdminTransfer", newAdmin)
}

// BeginDefaultAdminTransfer is a paid mutator transaction binding the contract method 0x634e93da.
//
// Solidity: function beginDefaultAdminTransfer(address newAdmin) returns()
func (_ClueCode *ClueCodeSession) BeginDefaultAdminTransfer(newAdmin common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.BeginDefaultAdminTransfer(&_ClueCode.TransactOpts, newAdmin)
}

// BeginDefaultAdminTransfer is a paid mutator transaction binding the contract method 0x634e93da.
//
// Solidity: function beginDefaultAdminTransfer(address newAdmin) returns()
func (_ClueCode *ClueCodeTransactorSession) BeginDefaultAdminTransfer(newAdmin common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.BeginDefaultAdminTransfer(&_ClueCode.TransactOpts, newAdmin)
}

// CancelDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xd602b9fd.
//
// Solidity: function cancelDefaultAdminTransfer() returns()
func (_ClueCode *ClueCodeTransactor) CancelDefaultAdminTransfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "cancelDefaultAdminTransfer")
}

// CancelDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xd602b9fd.
//
// Solidity: function cancelDefaultAdminTransfer() returns()
func (_ClueCode *ClueCodeSession) CancelDefaultAdminTransfer() (*types.Transaction, error) {
	return _ClueCode.Contract.CancelDefaultAdminTransfer(&_ClueCode.TransactOpts)
}

// CancelDefaultAdminTransfer is a paid mutator transaction binding the contract method 0xd602b9fd.
//
// Solidity: function cancelDefaultAdminTransfer() returns()
func (_ClueCode *ClueCodeTransactorSession) CancelDefaultAdminTransfer() (*types.Transaction, error) {
	return _ClueCode.Contract.CancelDefaultAdminTransfer(&_ClueCode.TransactOpts)
}

// ChangeDefaultAdminDelay is a paid mutator transaction binding the contract method 0x649a5ec7.
//
// Solidity: function changeDefaultAdminDelay(uint48 newDelay) returns()
func (_ClueCode *ClueCodeTransactor) ChangeDefaultAdminDelay(opts *bind.TransactOpts, newDelay *big.Int) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "changeDefaultAdminDelay", newDelay)
}

// ChangeDefaultAdminDelay is a paid mutator transaction binding the contract method 0x649a5ec7.
//
// Solidity: function changeDefaultAdminDelay(uint48 newDelay) returns()
func (_ClueCode *ClueCodeSession) ChangeDefaultAdminDelay(newDelay *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.ChangeDefaultAdminDelay(&_ClueCode.TransactOpts, newDelay)
}

// ChangeDefaultAdminDelay is a paid mutator transaction binding the contract method 0x649a5ec7.
//
// Solidity: function changeDefaultAdminDelay(uint48 newDelay) returns()
func (_ClueCode *ClueCodeTransactorSession) ChangeDefaultAdminDelay(newDelay *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.ChangeDefaultAdminDelay(&_ClueCode.TransactOpts, newDelay)
}

// ClearMetadata is a paid mutator transaction binding the contract method 0x1cfaf219.
//
// Solidity: function clearMetadata(uint256 code) returns()
func (_ClueCode *ClueCodeTransactor) ClearMetadata(opts *bind.TransactOpts, code *big.Int) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "clearMetadata", code)
}

// ClearMetadata is a paid mutator transaction binding the contract method 0x1cfaf219.
//
// Solidity: function clearMetadata(uint256 code) returns()
func (_ClueCode *ClueCodeSession) ClearMetadata(code *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.ClearMetadata(&_ClueCode.TransactOpts, code)
}

// ClearMetadata is a paid mutator transaction binding the contract method 0x1cfaf219.
//
// Solidity: function clearMetadata(uint256 code) returns()
func (_ClueCode *ClueCodeTransactorSession) ClearMetadata(code *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.ClearMetadata(&_ClueCode.TransactOpts, code)
}

// CreateOrganisation is a paid mutator transaction binding the contract method 0x037deea1.
//
// Solidity: function createOrganisation(string name, string website, bytes32 signer) returns(uint256 orgId)
func (_ClueCode *ClueCodeTransactor) CreateOrganisation(opts *bind.TransactOpts, name string, website string, signer [32]byte) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "createOrganisation", name, website, signer)
}

// CreateOrganisation is a paid mutator transaction binding the contract method 0x037deea1.
//
// Solidity: function createOrganisation(string name, string website, bytes32 signer) returns(uint256 orgId)
func (_ClueCode *ClueCodeSession) CreateOrganisation(name string, website string, signer [32]byte) (*types.Transaction, error) {
	return _ClueCode.Contract.CreateOrganisation(&_ClueCode.TransactOpts, name, website, signer)
}

// CreateOrganisation is a paid mutator transaction binding the contract method 0x037deea1.
//
// Solidity: function createOrganisation(string name, string website, bytes32 signer) returns(uint256 orgId)
func (_ClueCode *ClueCodeTransactorSession) CreateOrganisation(name string, website string, signer [32]byte) (*types.Transaction, error) {
	return _ClueCode.Contract.CreateOrganisation(&_ClueCode.TransactOpts, name, website, signer)
}

// FreezeCode is a paid mutator transaction binding the contract method 0x2fd718ac.
//
// Solidity: function freezeCode(uint256 code) returns()
func (_ClueCode *ClueCodeTransactor) FreezeCode(opts *bind.TransactOpts, code *big.Int) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "freezeCode", code)
}

// FreezeCode is a paid mutator transaction binding the contract method 0x2fd718ac.
//
// Solidity: function freezeCode(uint256 code) returns()
func (_ClueCode *ClueCodeSession) FreezeCode(code *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.FreezeCode(&_ClueCode.TransactOpts, code)
}

// FreezeCode is a paid mutator transaction binding the contract method 0x2fd718ac.
//
// Solidity: function freezeCode(uint256 code) returns()
func (_ClueCode *ClueCodeTransactorSession) FreezeCode(code *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.FreezeCode(&_ClueCode.TransactOpts, code)
}

// FreezeMetadata is a paid mutator transaction binding the contract method 0xd111515d.
//
// Solidity: function freezeMetadata() returns()
func (_ClueCode *ClueCodeTransactor) FreezeMetadata(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "freezeMetadata")
}

// FreezeMetadata is a paid mutator transaction binding the contract method 0xd111515d.
//
// Solidity: function freezeMetadata() returns()
func (_ClueCode *ClueCodeSession) FreezeMetadata() (*types.Transaction, error) {
	return _ClueCode.Contract.FreezeMetadata(&_ClueCode.TransactOpts)
}

// FreezeMetadata is a paid mutator transaction binding the contract method 0xd111515d.
//
// Solidity: function freezeMetadata() returns()
func (_ClueCode *ClueCodeTransactorSession) FreezeMetadata() (*types.Transaction, error) {
	return _ClueCode.Contract.FreezeMetadata(&_ClueCode.TransactOpts)
}

// GrantConstrictRole is a paid mutator transaction binding the contract method 0xeb04aca2.
//
// Solidity: function grantConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueCode *ClueCodeTransactor) GrantConstrictRole(opts *bind.TransactOpts, interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "grantConstrictRole", interfaceId, account)
}

// GrantConstrictRole is a paid mutator transaction binding the contract method 0xeb04aca2.
//
// Solidity: function grantConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueCode *ClueCodeSession) GrantConstrictRole(interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.GrantConstrictRole(&_ClueCode.TransactOpts, interfaceId, account)
}

// GrantConstrictRole is a paid mutator transaction binding the contract method 0xeb04aca2.
//
// Solidity: function grantConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueCode *ClueCodeTransactorSession) GrantConstrictRole(interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.GrantConstrictRole(&_ClueCode.TransactOpts, interfaceId, account)
}

// GrantOrgRole is a paid mutator transaction binding the contract method 0x19eb78c2.
//
// Solidity: function grantOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueCode *ClueCodeTransactor) GrantOrgRole(opts *bind.TransactOpts, orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "grantOrgRole", orgId, role, account)
}

// GrantOrgRole is a paid mutator transaction binding the contract method 0x19eb78c2.
//
// Solidity: function grantOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueCode *ClueCodeSession) GrantOrgRole(orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.GrantOrgRole(&_ClueCode.TransactOpts, orgId, role, account)
}

// GrantOrgRole is a paid mutator transaction binding the contract method 0x19eb78c2.
//
// Solidity: function grantOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueCode *ClueCodeTransactorSession) GrantOrgRole(orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.GrantOrgRole(&_ClueCode.TransactOpts, orgId, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueCode *ClueCodeTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueCode *ClueCodeSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.GrantRole(&_ClueCode.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueCode *ClueCodeTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.GrantRole(&_ClueCode.TransactOpts, role, account)
}

// LockOrgRole is a paid mutator transaction binding the contract method 0x66656220.
//
// Solidity: function lockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueCode *ClueCodeTransactor) LockOrgRole(opts *bind.TransactOpts, orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "lockOrgRole", orgId, role)
}

// LockOrgRole is a paid mutator transaction binding the contract method 0x66656220.
//
// Solidity: function lockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueCode *ClueCodeSession) LockOrgRole(orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueCode.Contract.LockOrgRole(&_ClueCode.TransactOpts, orgId, role)
}

// LockOrgRole is a paid mutator transaction binding the contract method 0x66656220.
//
// Solidity: function lockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueCode *ClueCodeTransactorSession) LockOrgRole(orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueCode.Contract.LockOrgRole(&_ClueCode.TransactOpts, orgId, role)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address to, uint256 code) returns()
func (_ClueCode *ClueCodeTransactor) Mint(opts *bind.TransactOpts, to common.Address, code *big.Int) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "mint", to, code)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address to, uint256 code) returns()
func (_ClueCode *ClueCodeSession) Mint(to common.Address, code *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.Mint(&_ClueCode.TransactOpts, to, code)
}

// Mint is a paid mutator transaction binding the contract method 0x40c10f19.
//
// Solidity: function mint(address to, uint256 code) returns()
func (_ClueCode *ClueCodeTransactorSession) Mint(to common.Address, code *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.Mint(&_ClueCode.TransactOpts, to, code)
}

// MintBatch is a paid mutator transaction binding the contract method 0x75ceb341.
//
// Solidity: function mintBatch(address to, uint256[] codes) returns()
func (_ClueCode *ClueCodeTransactor) MintBatch(opts *bind.TransactOpts, to common.Address, codes []*big.Int) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "mintBatch", to, codes)
}

// MintBatch is a paid mutator transaction binding the contract method 0x75ceb341.
//
// Solidity: function mintBatch(address to, uint256[] codes) returns()
func (_ClueCode *ClueCodeSession) MintBatch(to common.Address, codes []*big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.MintBatch(&_ClueCode.TransactOpts, to, codes)
}

// MintBatch is a paid mutator transaction binding the contract method 0x75ceb341.
//
// Solidity: function mintBatch(address to, uint256[] codes) returns()
func (_ClueCode *ClueCodeTransactorSession) MintBatch(to common.Address, codes []*big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.MintBatch(&_ClueCode.TransactOpts, to, codes)
}

// MintWithMetadata is a paid mutator transaction binding the contract method 0x918ba32a.
//
// Solidity: function mintWithMetadata(address to, uint256 code, (string,string,string,string,(string,string)[]) md) returns()
func (_ClueCode *ClueCodeTransactor) MintWithMetadata(opts *bind.TransactOpts, to common.Address, code *big.Int, md IClueCodeCodeMetadata) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "mintWithMetadata", to, code, md)
}

// MintWithMetadata is a paid mutator transaction binding the contract method 0x918ba32a.
//
// Solidity: function mintWithMetadata(address to, uint256 code, (string,string,string,string,(string,string)[]) md) returns()
func (_ClueCode *ClueCodeSession) MintWithMetadata(to common.Address, code *big.Int, md IClueCodeCodeMetadata) (*types.Transaction, error) {
	return _ClueCode.Contract.MintWithMetadata(&_ClueCode.TransactOpts, to, code, md)
}

// MintWithMetadata is a paid mutator transaction binding the contract method 0x918ba32a.
//
// Solidity: function mintWithMetadata(address to, uint256 code, (string,string,string,string,(string,string)[]) md) returns()
func (_ClueCode *ClueCodeTransactorSession) MintWithMetadata(to common.Address, code *big.Int, md IClueCodeCodeMetadata) (*types.Transaction, error) {
	return _ClueCode.Contract.MintWithMetadata(&_ClueCode.TransactOpts, to, code, md)
}

// ReleaseVaultCode is a paid mutator transaction binding the contract method 0x7e2366a6.
//
// Solidity: function releaseVaultCode(uint32 code, address receiver) returns()
func (_ClueCode *ClueCodeTransactor) ReleaseVaultCode(opts *bind.TransactOpts, code uint32, receiver common.Address) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "releaseVaultCode", code, receiver)
}

// ReleaseVaultCode is a paid mutator transaction binding the contract method 0x7e2366a6.
//
// Solidity: function releaseVaultCode(uint32 code, address receiver) returns()
func (_ClueCode *ClueCodeSession) ReleaseVaultCode(code uint32, receiver common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.ReleaseVaultCode(&_ClueCode.TransactOpts, code, receiver)
}

// ReleaseVaultCode is a paid mutator transaction binding the contract method 0x7e2366a6.
//
// Solidity: function releaseVaultCode(uint32 code, address receiver) returns()
func (_ClueCode *ClueCodeTransactorSession) ReleaseVaultCode(code uint32, receiver common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.ReleaseVaultCode(&_ClueCode.TransactOpts, code, receiver)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_ClueCode *ClueCodeTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_ClueCode *ClueCodeSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.RenounceRole(&_ClueCode.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_ClueCode *ClueCodeTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.RenounceRole(&_ClueCode.TransactOpts, role, account)
}

// RevokeOrgRole is a paid mutator transaction binding the contract method 0x91d2232c.
//
// Solidity: function revokeOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueCode *ClueCodeTransactor) RevokeOrgRole(opts *bind.TransactOpts, orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "revokeOrgRole", orgId, role, account)
}

// RevokeOrgRole is a paid mutator transaction binding the contract method 0x91d2232c.
//
// Solidity: function revokeOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueCode *ClueCodeSession) RevokeOrgRole(orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.RevokeOrgRole(&_ClueCode.TransactOpts, orgId, role, account)
}

// RevokeOrgRole is a paid mutator transaction binding the contract method 0x91d2232c.
//
// Solidity: function revokeOrgRole(uint256 orgId, bytes32 role, address account) returns()
func (_ClueCode *ClueCodeTransactorSession) RevokeOrgRole(orgId *big.Int, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.RevokeOrgRole(&_ClueCode.TransactOpts, orgId, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueCode *ClueCodeTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueCode *ClueCodeSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.RevokeRole(&_ClueCode.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueCode *ClueCodeTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.RevokeRole(&_ClueCode.TransactOpts, role, account)
}

// RollbackDefaultAdminDelay is a paid mutator transaction binding the contract method 0x0aa6220b.
//
// Solidity: function rollbackDefaultAdminDelay() returns()
func (_ClueCode *ClueCodeTransactor) RollbackDefaultAdminDelay(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "rollbackDefaultAdminDelay")
}

// RollbackDefaultAdminDelay is a paid mutator transaction binding the contract method 0x0aa6220b.
//
// Solidity: function rollbackDefaultAdminDelay() returns()
func (_ClueCode *ClueCodeSession) RollbackDefaultAdminDelay() (*types.Transaction, error) {
	return _ClueCode.Contract.RollbackDefaultAdminDelay(&_ClueCode.TransactOpts)
}

// RollbackDefaultAdminDelay is a paid mutator transaction binding the contract method 0x0aa6220b.
//
// Solidity: function rollbackDefaultAdminDelay() returns()
func (_ClueCode *ClueCodeTransactorSession) RollbackDefaultAdminDelay() (*types.Transaction, error) {
	return _ClueCode.Contract.RollbackDefaultAdminDelay(&_ClueCode.TransactOpts)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x42842e0e.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (_ClueCode *ClueCodeTransactor) SafeTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "safeTransferFrom", from, to, tokenId)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x42842e0e.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (_ClueCode *ClueCodeSession) SafeTransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.SafeTransferFrom(&_ClueCode.TransactOpts, from, to, tokenId)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x42842e0e.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId) returns()
func (_ClueCode *ClueCodeTransactorSession) SafeTransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.SafeTransferFrom(&_ClueCode.TransactOpts, from, to, tokenId)
}

// SafeTransferFrom0 is a paid mutator transaction binding the contract method 0xb88d4fde.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes data) returns()
func (_ClueCode *ClueCodeTransactor) SafeTransferFrom0(opts *bind.TransactOpts, from common.Address, to common.Address, tokenId *big.Int, data []byte) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "safeTransferFrom0", from, to, tokenId, data)
}

// SafeTransferFrom0 is a paid mutator transaction binding the contract method 0xb88d4fde.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes data) returns()
func (_ClueCode *ClueCodeSession) SafeTransferFrom0(from common.Address, to common.Address, tokenId *big.Int, data []byte) (*types.Transaction, error) {
	return _ClueCode.Contract.SafeTransferFrom0(&_ClueCode.TransactOpts, from, to, tokenId, data)
}

// SafeTransferFrom0 is a paid mutator transaction binding the contract method 0xb88d4fde.
//
// Solidity: function safeTransferFrom(address from, address to, uint256 tokenId, bytes data) returns()
func (_ClueCode *ClueCodeTransactorSession) SafeTransferFrom0(from common.Address, to common.Address, tokenId *big.Int, data []byte) (*types.Transaction, error) {
	return _ClueCode.Contract.SafeTransferFrom0(&_ClueCode.TransactOpts, from, to, tokenId, data)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_ClueCode *ClueCodeTransactor) SetApprovalForAll(opts *bind.TransactOpts, operator common.Address, approved bool) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "setApprovalForAll", operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_ClueCode *ClueCodeSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _ClueCode.Contract.SetApprovalForAll(&_ClueCode.TransactOpts, operator, approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address operator, bool approved) returns()
func (_ClueCode *ClueCodeTransactorSession) SetApprovalForAll(operator common.Address, approved bool) (*types.Transaction, error) {
	return _ClueCode.Contract.SetApprovalForAll(&_ClueCode.TransactOpts, operator, approved)
}

// SetBaseURI is a paid mutator transaction binding the contract method 0x55f804b3.
//
// Solidity: function setBaseURI(string newBaseURI) returns()
func (_ClueCode *ClueCodeTransactor) SetBaseURI(opts *bind.TransactOpts, newBaseURI string) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "setBaseURI", newBaseURI)
}

// SetBaseURI is a paid mutator transaction binding the contract method 0x55f804b3.
//
// Solidity: function setBaseURI(string newBaseURI) returns()
func (_ClueCode *ClueCodeSession) SetBaseURI(newBaseURI string) (*types.Transaction, error) {
	return _ClueCode.Contract.SetBaseURI(&_ClueCode.TransactOpts, newBaseURI)
}

// SetBaseURI is a paid mutator transaction binding the contract method 0x55f804b3.
//
// Solidity: function setBaseURI(string newBaseURI) returns()
func (_ClueCode *ClueCodeTransactorSession) SetBaseURI(newBaseURI string) (*types.Transaction, error) {
	return _ClueCode.Contract.SetBaseURI(&_ClueCode.TransactOpts, newBaseURI)
}

// SetCodeStatus is a paid mutator transaction binding the contract method 0x9478eb06.
//
// Solidity: function setCodeStatus(uint32 code, uint8 newStatus) returns()
func (_ClueCode *ClueCodeTransactor) SetCodeStatus(opts *bind.TransactOpts, code uint32, newStatus uint8) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "setCodeStatus", code, newStatus)
}

// SetCodeStatus is a paid mutator transaction binding the contract method 0x9478eb06.
//
// Solidity: function setCodeStatus(uint32 code, uint8 newStatus) returns()
func (_ClueCode *ClueCodeSession) SetCodeStatus(code uint32, newStatus uint8) (*types.Transaction, error) {
	return _ClueCode.Contract.SetCodeStatus(&_ClueCode.TransactOpts, code, newStatus)
}

// SetCodeStatus is a paid mutator transaction binding the contract method 0x9478eb06.
//
// Solidity: function setCodeStatus(uint32 code, uint8 newStatus) returns()
func (_ClueCode *ClueCodeTransactorSession) SetCodeStatus(code uint32, newStatus uint8) (*types.Transaction, error) {
	return _ClueCode.Contract.SetCodeStatus(&_ClueCode.TransactOpts, code, newStatus)
}

// SetMetadata is a paid mutator transaction binding the contract method 0x6de17ce4.
//
// Solidity: function setMetadata(uint256 code, (string,string,string,string,(string,string)[]) md) returns()
func (_ClueCode *ClueCodeTransactor) SetMetadata(opts *bind.TransactOpts, code *big.Int, md IClueCodeCodeMetadata) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "setMetadata", code, md)
}

// SetMetadata is a paid mutator transaction binding the contract method 0x6de17ce4.
//
// Solidity: function setMetadata(uint256 code, (string,string,string,string,(string,string)[]) md) returns()
func (_ClueCode *ClueCodeSession) SetMetadata(code *big.Int, md IClueCodeCodeMetadata) (*types.Transaction, error) {
	return _ClueCode.Contract.SetMetadata(&_ClueCode.TransactOpts, code, md)
}

// SetMetadata is a paid mutator transaction binding the contract method 0x6de17ce4.
//
// Solidity: function setMetadata(uint256 code, (string,string,string,string,(string,string)[]) md) returns()
func (_ClueCode *ClueCodeTransactorSession) SetMetadata(code *big.Int, md IClueCodeCodeMetadata) (*types.Transaction, error) {
	return _ClueCode.Contract.SetMetadata(&_ClueCode.TransactOpts, code, md)
}

// SetMetadataBatch is a paid mutator transaction binding the contract method 0xdca99a28.
//
// Solidity: function setMetadataBatch(uint256[] codes, (string,string,string,string,(string,string)[])[] mds) returns()
func (_ClueCode *ClueCodeTransactor) SetMetadataBatch(opts *bind.TransactOpts, codes []*big.Int, mds []IClueCodeCodeMetadata) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "setMetadataBatch", codes, mds)
}

// SetMetadataBatch is a paid mutator transaction binding the contract method 0xdca99a28.
//
// Solidity: function setMetadataBatch(uint256[] codes, (string,string,string,string,(string,string)[])[] mds) returns()
func (_ClueCode *ClueCodeSession) SetMetadataBatch(codes []*big.Int, mds []IClueCodeCodeMetadata) (*types.Transaction, error) {
	return _ClueCode.Contract.SetMetadataBatch(&_ClueCode.TransactOpts, codes, mds)
}

// SetMetadataBatch is a paid mutator transaction binding the contract method 0xdca99a28.
//
// Solidity: function setMetadataBatch(uint256[] codes, (string,string,string,string,(string,string)[])[] mds) returns()
func (_ClueCode *ClueCodeTransactorSession) SetMetadataBatch(codes []*big.Int, mds []IClueCodeCodeMetadata) (*types.Transaction, error) {
	return _ClueCode.Contract.SetMetadataBatch(&_ClueCode.TransactOpts, codes, mds)
}

// SetOrgRoleAdmin is a paid mutator transaction binding the contract method 0x4212ed55.
//
// Solidity: function setOrgRoleAdmin(uint256 orgId, bytes32 role, bytes32 adminRole) returns()
func (_ClueCode *ClueCodeTransactor) SetOrgRoleAdmin(opts *bind.TransactOpts, orgId *big.Int, role [32]byte, adminRole [32]byte) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "setOrgRoleAdmin", orgId, role, adminRole)
}

// SetOrgRoleAdmin is a paid mutator transaction binding the contract method 0x4212ed55.
//
// Solidity: function setOrgRoleAdmin(uint256 orgId, bytes32 role, bytes32 adminRole) returns()
func (_ClueCode *ClueCodeSession) SetOrgRoleAdmin(orgId *big.Int, role [32]byte, adminRole [32]byte) (*types.Transaction, error) {
	return _ClueCode.Contract.SetOrgRoleAdmin(&_ClueCode.TransactOpts, orgId, role, adminRole)
}

// SetOrgRoleAdmin is a paid mutator transaction binding the contract method 0x4212ed55.
//
// Solidity: function setOrgRoleAdmin(uint256 orgId, bytes32 role, bytes32 adminRole) returns()
func (_ClueCode *ClueCodeTransactorSession) SetOrgRoleAdmin(orgId *big.Int, role [32]byte, adminRole [32]byte) (*types.Transaction, error) {
	return _ClueCode.Contract.SetOrgRoleAdmin(&_ClueCode.TransactOpts, orgId, role, adminRole)
}

// SetOrganisationVerificationFlag is a paid mutator transaction binding the contract method 0x48475928.
//
// Solidity: function setOrganisationVerificationFlag(uint256 orgId, uint32 flag) returns()
func (_ClueCode *ClueCodeTransactor) SetOrganisationVerificationFlag(opts *bind.TransactOpts, orgId *big.Int, flag uint32) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "setOrganisationVerificationFlag", orgId, flag)
}

// SetOrganisationVerificationFlag is a paid mutator transaction binding the contract method 0x48475928.
//
// Solidity: function setOrganisationVerificationFlag(uint256 orgId, uint32 flag) returns()
func (_ClueCode *ClueCodeSession) SetOrganisationVerificationFlag(orgId *big.Int, flag uint32) (*types.Transaction, error) {
	return _ClueCode.Contract.SetOrganisationVerificationFlag(&_ClueCode.TransactOpts, orgId, flag)
}

// SetOrganisationVerificationFlag is a paid mutator transaction binding the contract method 0x48475928.
//
// Solidity: function setOrganisationVerificationFlag(uint256 orgId, uint32 flag) returns()
func (_ClueCode *ClueCodeTransactorSession) SetOrganisationVerificationFlag(orgId *big.Int, flag uint32) (*types.Transaction, error) {
	return _ClueCode.Contract.SetOrganisationVerificationFlag(&_ClueCode.TransactOpts, orgId, flag)
}

// SetProviderCodeStatus is a paid mutator transaction binding the contract method 0x1ff8cecc.
//
// Solidity: function setProviderCodeStatus(uint32 code, uint8 newStatus) returns()
func (_ClueCode *ClueCodeTransactor) SetProviderCodeStatus(opts *bind.TransactOpts, code uint32, newStatus uint8) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "setProviderCodeStatus", code, newStatus)
}

// SetProviderCodeStatus is a paid mutator transaction binding the contract method 0x1ff8cecc.
//
// Solidity: function setProviderCodeStatus(uint32 code, uint8 newStatus) returns()
func (_ClueCode *ClueCodeSession) SetProviderCodeStatus(code uint32, newStatus uint8) (*types.Transaction, error) {
	return _ClueCode.Contract.SetProviderCodeStatus(&_ClueCode.TransactOpts, code, newStatus)
}

// SetProviderCodeStatus is a paid mutator transaction binding the contract method 0x1ff8cecc.
//
// Solidity: function setProviderCodeStatus(uint32 code, uint8 newStatus) returns()
func (_ClueCode *ClueCodeTransactorSession) SetProviderCodeStatus(code uint32, newStatus uint8) (*types.Transaction, error) {
	return _ClueCode.Contract.SetProviderCodeStatus(&_ClueCode.TransactOpts, code, newStatus)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (_ClueCode *ClueCodeTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "transferFrom", from, to, tokenId)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (_ClueCode *ClueCodeSession) TransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.TransferFrom(&_ClueCode.TransactOpts, from, to, tokenId)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 tokenId) returns()
func (_ClueCode *ClueCodeTransactorSession) TransferFrom(from common.Address, to common.Address, tokenId *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.TransferFrom(&_ClueCode.TransactOpts, from, to, tokenId)
}

// UnlockOrgRole is a paid mutator transaction binding the contract method 0x8406e8d2.
//
// Solidity: function unlockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueCode *ClueCodeTransactor) UnlockOrgRole(opts *bind.TransactOpts, orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "unlockOrgRole", orgId, role)
}

// UnlockOrgRole is a paid mutator transaction binding the contract method 0x8406e8d2.
//
// Solidity: function unlockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueCode *ClueCodeSession) UnlockOrgRole(orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueCode.Contract.UnlockOrgRole(&_ClueCode.TransactOpts, orgId, role)
}

// UnlockOrgRole is a paid mutator transaction binding the contract method 0x8406e8d2.
//
// Solidity: function unlockOrgRole(uint256 orgId, bytes32 role) returns()
func (_ClueCode *ClueCodeTransactorSession) UnlockOrgRole(orgId *big.Int, role [32]byte) (*types.Transaction, error) {
	return _ClueCode.Contract.UnlockOrgRole(&_ClueCode.TransactOpts, orgId, role)
}

// VaultCode is a paid mutator transaction binding the contract method 0x5bdf886e.
//
// Solidity: function vaultCode(uint32 code, uint256 orgId) returns()
func (_ClueCode *ClueCodeTransactor) VaultCode(opts *bind.TransactOpts, code uint32, orgId *big.Int) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "vaultCode", code, orgId)
}

// VaultCode is a paid mutator transaction binding the contract method 0x5bdf886e.
//
// Solidity: function vaultCode(uint32 code, uint256 orgId) returns()
func (_ClueCode *ClueCodeSession) VaultCode(code uint32, orgId *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.VaultCode(&_ClueCode.TransactOpts, code, orgId)
}

// VaultCode is a paid mutator transaction binding the contract method 0x5bdf886e.
//
// Solidity: function vaultCode(uint32 code, uint256 orgId) returns()
func (_ClueCode *ClueCodeTransactorSession) VaultCode(code uint32, orgId *big.Int) (*types.Transaction, error) {
	return _ClueCode.Contract.VaultCode(&_ClueCode.TransactOpts, code, orgId)
}

// ClueCodeApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the ClueCode contract.
type ClueCodeApprovalIterator struct {
	Event *ClueCodeApproval // Event containing the contract specifics and raw log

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
func (it *ClueCodeApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeApproval)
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
		it.Event = new(ClueCodeApproval)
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
func (it *ClueCodeApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeApproval represents a Approval event raised by the ClueCode contract.
type ClueCodeApproval struct {
	Owner    common.Address
	Approved common.Address
	TokenId  *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (_ClueCode *ClueCodeFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, approved []common.Address, tokenId []*big.Int) (*ClueCodeApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var approvedRule []interface{}
	for _, approvedItem := range approved {
		approvedRule = append(approvedRule, approvedItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "Approval", ownerRule, approvedRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeApprovalIterator{contract: _ClueCode.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (_ClueCode *ClueCodeFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *ClueCodeApproval, owner []common.Address, approved []common.Address, tokenId []*big.Int) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var approvedRule []interface{}
	for _, approvedItem := range approved {
		approvedRule = append(approvedRule, approvedItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "Approval", ownerRule, approvedRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeApproval)
				if err := _ClueCode.contract.UnpackLog(event, "Approval", log); err != nil {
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

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed approved, uint256 indexed tokenId)
func (_ClueCode *ClueCodeFilterer) ParseApproval(log types.Log) (*ClueCodeApproval, error) {
	event := new(ClueCodeApproval)
	if err := _ClueCode.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeApprovalForAllIterator is returned from FilterApprovalForAll and is used to iterate over the raw logs and unpacked data for ApprovalForAll events raised by the ClueCode contract.
type ClueCodeApprovalForAllIterator struct {
	Event *ClueCodeApprovalForAll // Event containing the contract specifics and raw log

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
func (it *ClueCodeApprovalForAllIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeApprovalForAll)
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
		it.Event = new(ClueCodeApprovalForAll)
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
func (it *ClueCodeApprovalForAllIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeApprovalForAllIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeApprovalForAll represents a ApprovalForAll event raised by the ClueCode contract.
type ClueCodeApprovalForAll struct {
	Owner    common.Address
	Operator common.Address
	Approved bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApprovalForAll is a free log retrieval operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed owner, address indexed operator, bool approved)
func (_ClueCode *ClueCodeFilterer) FilterApprovalForAll(opts *bind.FilterOpts, owner []common.Address, operator []common.Address) (*ClueCodeApprovalForAllIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "ApprovalForAll", ownerRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeApprovalForAllIterator{contract: _ClueCode.contract, event: "ApprovalForAll", logs: logs, sub: sub}, nil
}

// WatchApprovalForAll is a free log subscription operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed owner, address indexed operator, bool approved)
func (_ClueCode *ClueCodeFilterer) WatchApprovalForAll(opts *bind.WatchOpts, sink chan<- *ClueCodeApprovalForAll, owner []common.Address, operator []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "ApprovalForAll", ownerRule, operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeApprovalForAll)
				if err := _ClueCode.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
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

// ParseApprovalForAll is a log parse operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed owner, address indexed operator, bool approved)
func (_ClueCode *ClueCodeFilterer) ParseApprovalForAll(log types.Log) (*ClueCodeApprovalForAll, error) {
	event := new(ClueCodeApprovalForAll)
	if err := _ClueCode.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeBaseURIUpdatedIterator is returned from FilterBaseURIUpdated and is used to iterate over the raw logs and unpacked data for BaseURIUpdated events raised by the ClueCode contract.
type ClueCodeBaseURIUpdatedIterator struct {
	Event *ClueCodeBaseURIUpdated // Event containing the contract specifics and raw log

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
func (it *ClueCodeBaseURIUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeBaseURIUpdated)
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
		it.Event = new(ClueCodeBaseURIUpdated)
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
func (it *ClueCodeBaseURIUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeBaseURIUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeBaseURIUpdated represents a BaseURIUpdated event raised by the ClueCode contract.
type ClueCodeBaseURIUpdated struct {
	NewBaseURI string
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterBaseURIUpdated is a free log retrieval operation binding the contract event 0x6741b2fc379fad678116fe3d4d4b9a1a184ab53ba36b86ad0fa66340b1ab41ad.
//
// Solidity: event BaseURIUpdated(string newBaseURI)
func (_ClueCode *ClueCodeFilterer) FilterBaseURIUpdated(opts *bind.FilterOpts) (*ClueCodeBaseURIUpdatedIterator, error) {

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "BaseURIUpdated")
	if err != nil {
		return nil, err
	}
	return &ClueCodeBaseURIUpdatedIterator{contract: _ClueCode.contract, event: "BaseURIUpdated", logs: logs, sub: sub}, nil
}

// WatchBaseURIUpdated is a free log subscription operation binding the contract event 0x6741b2fc379fad678116fe3d4d4b9a1a184ab53ba36b86ad0fa66340b1ab41ad.
//
// Solidity: event BaseURIUpdated(string newBaseURI)
func (_ClueCode *ClueCodeFilterer) WatchBaseURIUpdated(opts *bind.WatchOpts, sink chan<- *ClueCodeBaseURIUpdated) (event.Subscription, error) {

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "BaseURIUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeBaseURIUpdated)
				if err := _ClueCode.contract.UnpackLog(event, "BaseURIUpdated", log); err != nil {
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

// ParseBaseURIUpdated is a log parse operation binding the contract event 0x6741b2fc379fad678116fe3d4d4b9a1a184ab53ba36b86ad0fa66340b1ab41ad.
//
// Solidity: event BaseURIUpdated(string newBaseURI)
func (_ClueCode *ClueCodeFilterer) ParseBaseURIUpdated(log types.Log) (*ClueCodeBaseURIUpdated, error) {
	event := new(ClueCodeBaseURIUpdated)
	if err := _ClueCode.contract.UnpackLog(event, "BaseURIUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeBatchMetadataUpdateIterator is returned from FilterBatchMetadataUpdate and is used to iterate over the raw logs and unpacked data for BatchMetadataUpdate events raised by the ClueCode contract.
type ClueCodeBatchMetadataUpdateIterator struct {
	Event *ClueCodeBatchMetadataUpdate // Event containing the contract specifics and raw log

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
func (it *ClueCodeBatchMetadataUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeBatchMetadataUpdate)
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
		it.Event = new(ClueCodeBatchMetadataUpdate)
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
func (it *ClueCodeBatchMetadataUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeBatchMetadataUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeBatchMetadataUpdate represents a BatchMetadataUpdate event raised by the ClueCode contract.
type ClueCodeBatchMetadataUpdate struct {
	FromTokenId *big.Int
	ToTokenId   *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterBatchMetadataUpdate is a free log retrieval operation binding the contract event 0x6bd5c950a8d8df17f772f5af37cb3655737899cbf903264b9795592da439661c.
//
// Solidity: event BatchMetadataUpdate(uint256 _fromTokenId, uint256 _toTokenId)
func (_ClueCode *ClueCodeFilterer) FilterBatchMetadataUpdate(opts *bind.FilterOpts) (*ClueCodeBatchMetadataUpdateIterator, error) {

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "BatchMetadataUpdate")
	if err != nil {
		return nil, err
	}
	return &ClueCodeBatchMetadataUpdateIterator{contract: _ClueCode.contract, event: "BatchMetadataUpdate", logs: logs, sub: sub}, nil
}

// WatchBatchMetadataUpdate is a free log subscription operation binding the contract event 0x6bd5c950a8d8df17f772f5af37cb3655737899cbf903264b9795592da439661c.
//
// Solidity: event BatchMetadataUpdate(uint256 _fromTokenId, uint256 _toTokenId)
func (_ClueCode *ClueCodeFilterer) WatchBatchMetadataUpdate(opts *bind.WatchOpts, sink chan<- *ClueCodeBatchMetadataUpdate) (event.Subscription, error) {

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "BatchMetadataUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeBatchMetadataUpdate)
				if err := _ClueCode.contract.UnpackLog(event, "BatchMetadataUpdate", log); err != nil {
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

// ParseBatchMetadataUpdate is a log parse operation binding the contract event 0x6bd5c950a8d8df17f772f5af37cb3655737899cbf903264b9795592da439661c.
//
// Solidity: event BatchMetadataUpdate(uint256 _fromTokenId, uint256 _toTokenId)
func (_ClueCode *ClueCodeFilterer) ParseBatchMetadataUpdate(log types.Log) (*ClueCodeBatchMetadataUpdate, error) {
	event := new(ClueCodeBatchMetadataUpdate)
	if err := _ClueCode.contract.UnpackLog(event, "BatchMetadataUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeCodeMetadataFrozenIterator is returned from FilterCodeMetadataFrozen and is used to iterate over the raw logs and unpacked data for CodeMetadataFrozen events raised by the ClueCode contract.
type ClueCodeCodeMetadataFrozenIterator struct {
	Event *ClueCodeCodeMetadataFrozen // Event containing the contract specifics and raw log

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
func (it *ClueCodeCodeMetadataFrozenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeCodeMetadataFrozen)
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
		it.Event = new(ClueCodeCodeMetadataFrozen)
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
func (it *ClueCodeCodeMetadataFrozenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeCodeMetadataFrozenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeCodeMetadataFrozen represents a CodeMetadataFrozen event raised by the ClueCode contract.
type ClueCodeCodeMetadataFrozen struct {
	Code *big.Int
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterCodeMetadataFrozen is a free log retrieval operation binding the contract event 0xfd3328f5b1f143592b09179d213175ff381c5530dde9fadb207ecf55aa984ace.
//
// Solidity: event CodeMetadataFrozen(uint256 indexed code)
func (_ClueCode *ClueCodeFilterer) FilterCodeMetadataFrozen(opts *bind.FilterOpts, code []*big.Int) (*ClueCodeCodeMetadataFrozenIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "CodeMetadataFrozen", codeRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeCodeMetadataFrozenIterator{contract: _ClueCode.contract, event: "CodeMetadataFrozen", logs: logs, sub: sub}, nil
}

// WatchCodeMetadataFrozen is a free log subscription operation binding the contract event 0xfd3328f5b1f143592b09179d213175ff381c5530dde9fadb207ecf55aa984ace.
//
// Solidity: event CodeMetadataFrozen(uint256 indexed code)
func (_ClueCode *ClueCodeFilterer) WatchCodeMetadataFrozen(opts *bind.WatchOpts, sink chan<- *ClueCodeCodeMetadataFrozen, code []*big.Int) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "CodeMetadataFrozen", codeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeCodeMetadataFrozen)
				if err := _ClueCode.contract.UnpackLog(event, "CodeMetadataFrozen", log); err != nil {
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

// ParseCodeMetadataFrozen is a log parse operation binding the contract event 0xfd3328f5b1f143592b09179d213175ff381c5530dde9fadb207ecf55aa984ace.
//
// Solidity: event CodeMetadataFrozen(uint256 indexed code)
func (_ClueCode *ClueCodeFilterer) ParseCodeMetadataFrozen(log types.Log) (*ClueCodeCodeMetadataFrozen, error) {
	event := new(ClueCodeCodeMetadataFrozen)
	if err := _ClueCode.contract.UnpackLog(event, "CodeMetadataFrozen", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeCodeReleasedIterator is returned from FilterCodeReleased and is used to iterate over the raw logs and unpacked data for CodeReleased events raised by the ClueCode contract.
type ClueCodeCodeReleasedIterator struct {
	Event *ClueCodeCodeReleased // Event containing the contract specifics and raw log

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
func (it *ClueCodeCodeReleasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeCodeReleased)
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
		it.Event = new(ClueCodeCodeReleased)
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
func (it *ClueCodeCodeReleasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeCodeReleasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeCodeReleased represents a CodeReleased event raised by the ClueCode contract.
type ClueCodeCodeReleased struct {
	Code     uint32
	OrgId    *big.Int
	Receiver common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCodeReleased is a free log retrieval operation binding the contract event 0xdcfd0c5a905809801119c6e6ac724b029d74cbe8b1265e5a5af5dab3feee17f7.
//
// Solidity: event CodeReleased(uint32 indexed code, uint256 indexed orgId, address indexed receiver)
func (_ClueCode *ClueCodeFilterer) FilterCodeReleased(opts *bind.FilterOpts, code []uint32, orgId []*big.Int, receiver []common.Address) (*ClueCodeCodeReleasedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "CodeReleased", codeRule, orgIdRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeCodeReleasedIterator{contract: _ClueCode.contract, event: "CodeReleased", logs: logs, sub: sub}, nil
}

// WatchCodeReleased is a free log subscription operation binding the contract event 0xdcfd0c5a905809801119c6e6ac724b029d74cbe8b1265e5a5af5dab3feee17f7.
//
// Solidity: event CodeReleased(uint32 indexed code, uint256 indexed orgId, address indexed receiver)
func (_ClueCode *ClueCodeFilterer) WatchCodeReleased(opts *bind.WatchOpts, sink chan<- *ClueCodeCodeReleased, code []uint32, orgId []*big.Int, receiver []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "CodeReleased", codeRule, orgIdRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeCodeReleased)
				if err := _ClueCode.contract.UnpackLog(event, "CodeReleased", log); err != nil {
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

// ParseCodeReleased is a log parse operation binding the contract event 0xdcfd0c5a905809801119c6e6ac724b029d74cbe8b1265e5a5af5dab3feee17f7.
//
// Solidity: event CodeReleased(uint32 indexed code, uint256 indexed orgId, address indexed receiver)
func (_ClueCode *ClueCodeFilterer) ParseCodeReleased(log types.Log) (*ClueCodeCodeReleased, error) {
	event := new(ClueCodeCodeReleased)
	if err := _ClueCode.contract.UnpackLog(event, "CodeReleased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeCodeStatusSetIterator is returned from FilterCodeStatusSet and is used to iterate over the raw logs and unpacked data for CodeStatusSet events raised by the ClueCode contract.
type ClueCodeCodeStatusSetIterator struct {
	Event *ClueCodeCodeStatusSet // Event containing the contract specifics and raw log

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
func (it *ClueCodeCodeStatusSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeCodeStatusSet)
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
		it.Event = new(ClueCodeCodeStatusSet)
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
func (it *ClueCodeCodeStatusSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeCodeStatusSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeCodeStatusSet represents a CodeStatusSet event raised by the ClueCode contract.
type ClueCodeCodeStatusSet struct {
	Code      uint32
	NewStatus uint8
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCodeStatusSet is a free log retrieval operation binding the contract event 0x0632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057a.
//
// Solidity: event CodeStatusSet(uint32 indexed code, uint8 newStatus)
func (_ClueCode *ClueCodeFilterer) FilterCodeStatusSet(opts *bind.FilterOpts, code []uint32) (*ClueCodeCodeStatusSetIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "CodeStatusSet", codeRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeCodeStatusSetIterator{contract: _ClueCode.contract, event: "CodeStatusSet", logs: logs, sub: sub}, nil
}

// WatchCodeStatusSet is a free log subscription operation binding the contract event 0x0632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057a.
//
// Solidity: event CodeStatusSet(uint32 indexed code, uint8 newStatus)
func (_ClueCode *ClueCodeFilterer) WatchCodeStatusSet(opts *bind.WatchOpts, sink chan<- *ClueCodeCodeStatusSet, code []uint32) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "CodeStatusSet", codeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeCodeStatusSet)
				if err := _ClueCode.contract.UnpackLog(event, "CodeStatusSet", log); err != nil {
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

// ParseCodeStatusSet is a log parse operation binding the contract event 0x0632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057a.
//
// Solidity: event CodeStatusSet(uint32 indexed code, uint8 newStatus)
func (_ClueCode *ClueCodeFilterer) ParseCodeStatusSet(log types.Log) (*ClueCodeCodeStatusSet, error) {
	event := new(ClueCodeCodeStatusSet)
	if err := _ClueCode.contract.UnpackLog(event, "CodeStatusSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeCodeVaultedIterator is returned from FilterCodeVaulted and is used to iterate over the raw logs and unpacked data for CodeVaulted events raised by the ClueCode contract.
type ClueCodeCodeVaultedIterator struct {
	Event *ClueCodeCodeVaulted // Event containing the contract specifics and raw log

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
func (it *ClueCodeCodeVaultedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeCodeVaulted)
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
		it.Event = new(ClueCodeCodeVaulted)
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
func (it *ClueCodeCodeVaultedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeCodeVaultedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeCodeVaulted represents a CodeVaulted event raised by the ClueCode contract.
type ClueCodeCodeVaulted struct {
	Code      uint32
	OrgId     *big.Int
	Initiator common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCodeVaulted is a free log retrieval operation binding the contract event 0xb5d30d04255256acbc34ff0ce813ae8166470090721bd03779a0581cfa626c37.
//
// Solidity: event CodeVaulted(uint32 indexed code, uint256 indexed orgId, address indexed initiator)
func (_ClueCode *ClueCodeFilterer) FilterCodeVaulted(opts *bind.FilterOpts, code []uint32, orgId []*big.Int, initiator []common.Address) (*ClueCodeCodeVaultedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var initiatorRule []interface{}
	for _, initiatorItem := range initiator {
		initiatorRule = append(initiatorRule, initiatorItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "CodeVaulted", codeRule, orgIdRule, initiatorRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeCodeVaultedIterator{contract: _ClueCode.contract, event: "CodeVaulted", logs: logs, sub: sub}, nil
}

// WatchCodeVaulted is a free log subscription operation binding the contract event 0xb5d30d04255256acbc34ff0ce813ae8166470090721bd03779a0581cfa626c37.
//
// Solidity: event CodeVaulted(uint32 indexed code, uint256 indexed orgId, address indexed initiator)
func (_ClueCode *ClueCodeFilterer) WatchCodeVaulted(opts *bind.WatchOpts, sink chan<- *ClueCodeCodeVaulted, code []uint32, orgId []*big.Int, initiator []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var initiatorRule []interface{}
	for _, initiatorItem := range initiator {
		initiatorRule = append(initiatorRule, initiatorItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "CodeVaulted", codeRule, orgIdRule, initiatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeCodeVaulted)
				if err := _ClueCode.contract.UnpackLog(event, "CodeVaulted", log); err != nil {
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

// ParseCodeVaulted is a log parse operation binding the contract event 0xb5d30d04255256acbc34ff0ce813ae8166470090721bd03779a0581cfa626c37.
//
// Solidity: event CodeVaulted(uint32 indexed code, uint256 indexed orgId, address indexed initiator)
func (_ClueCode *ClueCodeFilterer) ParseCodeVaulted(log types.Log) (*ClueCodeCodeVaulted, error) {
	event := new(ClueCodeCodeVaulted)
	if err := _ClueCode.contract.UnpackLog(event, "CodeVaulted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeConstrictGrantedIterator is returned from FilterConstrictGranted and is used to iterate over the raw logs and unpacked data for ConstrictGranted events raised by the ClueCode contract.
type ClueCodeConstrictGrantedIterator struct {
	Event *ClueCodeConstrictGranted // Event containing the contract specifics and raw log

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
func (it *ClueCodeConstrictGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeConstrictGranted)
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
		it.Event = new(ClueCodeConstrictGranted)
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
func (it *ClueCodeConstrictGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeConstrictGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeConstrictGranted represents a ConstrictGranted event raised by the ClueCode contract.
type ClueCodeConstrictGranted struct {
	InterfaceId [4]byte
	Account     common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterConstrictGranted is a free log retrieval operation binding the contract event 0x5f696a96225b3473fae034665456d136492127698c991a5f1172f17bedd4124d.
//
// Solidity: event ConstrictGranted(bytes4 indexed interfaceId, address indexed account)
func (_ClueCode *ClueCodeFilterer) FilterConstrictGranted(opts *bind.FilterOpts, interfaceId [][4]byte, account []common.Address) (*ClueCodeConstrictGrantedIterator, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "ConstrictGranted", interfaceIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeConstrictGrantedIterator{contract: _ClueCode.contract, event: "ConstrictGranted", logs: logs, sub: sub}, nil
}

// WatchConstrictGranted is a free log subscription operation binding the contract event 0x5f696a96225b3473fae034665456d136492127698c991a5f1172f17bedd4124d.
//
// Solidity: event ConstrictGranted(bytes4 indexed interfaceId, address indexed account)
func (_ClueCode *ClueCodeFilterer) WatchConstrictGranted(opts *bind.WatchOpts, sink chan<- *ClueCodeConstrictGranted, interfaceId [][4]byte, account []common.Address) (event.Subscription, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "ConstrictGranted", interfaceIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeConstrictGranted)
				if err := _ClueCode.contract.UnpackLog(event, "ConstrictGranted", log); err != nil {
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

// ParseConstrictGranted is a log parse operation binding the contract event 0x5f696a96225b3473fae034665456d136492127698c991a5f1172f17bedd4124d.
//
// Solidity: event ConstrictGranted(bytes4 indexed interfaceId, address indexed account)
func (_ClueCode *ClueCodeFilterer) ParseConstrictGranted(log types.Log) (*ClueCodeConstrictGranted, error) {
	event := new(ClueCodeConstrictGranted)
	if err := _ClueCode.contract.UnpackLog(event, "ConstrictGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeContractInterfaceRegisteredIterator is returned from FilterContractInterfaceRegistered and is used to iterate over the raw logs and unpacked data for ContractInterfaceRegistered events raised by the ClueCode contract.
type ClueCodeContractInterfaceRegisteredIterator struct {
	Event *ClueCodeContractInterfaceRegistered // Event containing the contract specifics and raw log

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
func (it *ClueCodeContractInterfaceRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeContractInterfaceRegistered)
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
		it.Event = new(ClueCodeContractInterfaceRegistered)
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
func (it *ClueCodeContractInterfaceRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeContractInterfaceRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeContractInterfaceRegistered represents a ContractInterfaceRegistered event raised by the ClueCode contract.
type ClueCodeContractInterfaceRegistered struct {
	InterfaceId [4]byte
	Name        string
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterContractInterfaceRegistered is a free log retrieval operation binding the contract event 0x74e70808afaa5c2676329d083dea7412982d9f92f570e6e2f7117d0e40685493.
//
// Solidity: event ContractInterfaceRegistered(bytes4 indexed interfaceId, string name)
func (_ClueCode *ClueCodeFilterer) FilterContractInterfaceRegistered(opts *bind.FilterOpts, interfaceId [][4]byte) (*ClueCodeContractInterfaceRegisteredIterator, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "ContractInterfaceRegistered", interfaceIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeContractInterfaceRegisteredIterator{contract: _ClueCode.contract, event: "ContractInterfaceRegistered", logs: logs, sub: sub}, nil
}

// WatchContractInterfaceRegistered is a free log subscription operation binding the contract event 0x74e70808afaa5c2676329d083dea7412982d9f92f570e6e2f7117d0e40685493.
//
// Solidity: event ContractInterfaceRegistered(bytes4 indexed interfaceId, string name)
func (_ClueCode *ClueCodeFilterer) WatchContractInterfaceRegistered(opts *bind.WatchOpts, sink chan<- *ClueCodeContractInterfaceRegistered, interfaceId [][4]byte) (event.Subscription, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "ContractInterfaceRegistered", interfaceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeContractInterfaceRegistered)
				if err := _ClueCode.contract.UnpackLog(event, "ContractInterfaceRegistered", log); err != nil {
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

// ParseContractInterfaceRegistered is a log parse operation binding the contract event 0x74e70808afaa5c2676329d083dea7412982d9f92f570e6e2f7117d0e40685493.
//
// Solidity: event ContractInterfaceRegistered(bytes4 indexed interfaceId, string name)
func (_ClueCode *ClueCodeFilterer) ParseContractInterfaceRegistered(log types.Log) (*ClueCodeContractInterfaceRegistered, error) {
	event := new(ClueCodeContractInterfaceRegistered)
	if err := _ClueCode.contract.UnpackLog(event, "ContractInterfaceRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeDefaultAdminDelayChangeCanceledIterator is returned from FilterDefaultAdminDelayChangeCanceled and is used to iterate over the raw logs and unpacked data for DefaultAdminDelayChangeCanceled events raised by the ClueCode contract.
type ClueCodeDefaultAdminDelayChangeCanceledIterator struct {
	Event *ClueCodeDefaultAdminDelayChangeCanceled // Event containing the contract specifics and raw log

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
func (it *ClueCodeDefaultAdminDelayChangeCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeDefaultAdminDelayChangeCanceled)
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
		it.Event = new(ClueCodeDefaultAdminDelayChangeCanceled)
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
func (it *ClueCodeDefaultAdminDelayChangeCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeDefaultAdminDelayChangeCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeDefaultAdminDelayChangeCanceled represents a DefaultAdminDelayChangeCanceled event raised by the ClueCode contract.
type ClueCodeDefaultAdminDelayChangeCanceled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminDelayChangeCanceled is a free log retrieval operation binding the contract event 0x2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5.
//
// Solidity: event DefaultAdminDelayChangeCanceled()
func (_ClueCode *ClueCodeFilterer) FilterDefaultAdminDelayChangeCanceled(opts *bind.FilterOpts) (*ClueCodeDefaultAdminDelayChangeCanceledIterator, error) {

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "DefaultAdminDelayChangeCanceled")
	if err != nil {
		return nil, err
	}
	return &ClueCodeDefaultAdminDelayChangeCanceledIterator{contract: _ClueCode.contract, event: "DefaultAdminDelayChangeCanceled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminDelayChangeCanceled is a free log subscription operation binding the contract event 0x2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5.
//
// Solidity: event DefaultAdminDelayChangeCanceled()
func (_ClueCode *ClueCodeFilterer) WatchDefaultAdminDelayChangeCanceled(opts *bind.WatchOpts, sink chan<- *ClueCodeDefaultAdminDelayChangeCanceled) (event.Subscription, error) {

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "DefaultAdminDelayChangeCanceled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeDefaultAdminDelayChangeCanceled)
				if err := _ClueCode.contract.UnpackLog(event, "DefaultAdminDelayChangeCanceled", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseDefaultAdminDelayChangeCanceled(log types.Log) (*ClueCodeDefaultAdminDelayChangeCanceled, error) {
	event := new(ClueCodeDefaultAdminDelayChangeCanceled)
	if err := _ClueCode.contract.UnpackLog(event, "DefaultAdminDelayChangeCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeDefaultAdminDelayChangeScheduledIterator is returned from FilterDefaultAdminDelayChangeScheduled and is used to iterate over the raw logs and unpacked data for DefaultAdminDelayChangeScheduled events raised by the ClueCode contract.
type ClueCodeDefaultAdminDelayChangeScheduledIterator struct {
	Event *ClueCodeDefaultAdminDelayChangeScheduled // Event containing the contract specifics and raw log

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
func (it *ClueCodeDefaultAdminDelayChangeScheduledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeDefaultAdminDelayChangeScheduled)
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
		it.Event = new(ClueCodeDefaultAdminDelayChangeScheduled)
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
func (it *ClueCodeDefaultAdminDelayChangeScheduledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeDefaultAdminDelayChangeScheduledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeDefaultAdminDelayChangeScheduled represents a DefaultAdminDelayChangeScheduled event raised by the ClueCode contract.
type ClueCodeDefaultAdminDelayChangeScheduled struct {
	NewDelay       *big.Int
	EffectSchedule *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminDelayChangeScheduled is a free log retrieval operation binding the contract event 0xf1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b.
//
// Solidity: event DefaultAdminDelayChangeScheduled(uint48 newDelay, uint48 effectSchedule)
func (_ClueCode *ClueCodeFilterer) FilterDefaultAdminDelayChangeScheduled(opts *bind.FilterOpts) (*ClueCodeDefaultAdminDelayChangeScheduledIterator, error) {

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "DefaultAdminDelayChangeScheduled")
	if err != nil {
		return nil, err
	}
	return &ClueCodeDefaultAdminDelayChangeScheduledIterator{contract: _ClueCode.contract, event: "DefaultAdminDelayChangeScheduled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminDelayChangeScheduled is a free log subscription operation binding the contract event 0xf1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b.
//
// Solidity: event DefaultAdminDelayChangeScheduled(uint48 newDelay, uint48 effectSchedule)
func (_ClueCode *ClueCodeFilterer) WatchDefaultAdminDelayChangeScheduled(opts *bind.WatchOpts, sink chan<- *ClueCodeDefaultAdminDelayChangeScheduled) (event.Subscription, error) {

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "DefaultAdminDelayChangeScheduled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeDefaultAdminDelayChangeScheduled)
				if err := _ClueCode.contract.UnpackLog(event, "DefaultAdminDelayChangeScheduled", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseDefaultAdminDelayChangeScheduled(log types.Log) (*ClueCodeDefaultAdminDelayChangeScheduled, error) {
	event := new(ClueCodeDefaultAdminDelayChangeScheduled)
	if err := _ClueCode.contract.UnpackLog(event, "DefaultAdminDelayChangeScheduled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeDefaultAdminTransferCanceledIterator is returned from FilterDefaultAdminTransferCanceled and is used to iterate over the raw logs and unpacked data for DefaultAdminTransferCanceled events raised by the ClueCode contract.
type ClueCodeDefaultAdminTransferCanceledIterator struct {
	Event *ClueCodeDefaultAdminTransferCanceled // Event containing the contract specifics and raw log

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
func (it *ClueCodeDefaultAdminTransferCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeDefaultAdminTransferCanceled)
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
		it.Event = new(ClueCodeDefaultAdminTransferCanceled)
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
func (it *ClueCodeDefaultAdminTransferCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeDefaultAdminTransferCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeDefaultAdminTransferCanceled represents a DefaultAdminTransferCanceled event raised by the ClueCode contract.
type ClueCodeDefaultAdminTransferCanceled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminTransferCanceled is a free log retrieval operation binding the contract event 0x8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109.
//
// Solidity: event DefaultAdminTransferCanceled()
func (_ClueCode *ClueCodeFilterer) FilterDefaultAdminTransferCanceled(opts *bind.FilterOpts) (*ClueCodeDefaultAdminTransferCanceledIterator, error) {

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "DefaultAdminTransferCanceled")
	if err != nil {
		return nil, err
	}
	return &ClueCodeDefaultAdminTransferCanceledIterator{contract: _ClueCode.contract, event: "DefaultAdminTransferCanceled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminTransferCanceled is a free log subscription operation binding the contract event 0x8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109.
//
// Solidity: event DefaultAdminTransferCanceled()
func (_ClueCode *ClueCodeFilterer) WatchDefaultAdminTransferCanceled(opts *bind.WatchOpts, sink chan<- *ClueCodeDefaultAdminTransferCanceled) (event.Subscription, error) {

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "DefaultAdminTransferCanceled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeDefaultAdminTransferCanceled)
				if err := _ClueCode.contract.UnpackLog(event, "DefaultAdminTransferCanceled", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseDefaultAdminTransferCanceled(log types.Log) (*ClueCodeDefaultAdminTransferCanceled, error) {
	event := new(ClueCodeDefaultAdminTransferCanceled)
	if err := _ClueCode.contract.UnpackLog(event, "DefaultAdminTransferCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeDefaultAdminTransferScheduledIterator is returned from FilterDefaultAdminTransferScheduled and is used to iterate over the raw logs and unpacked data for DefaultAdminTransferScheduled events raised by the ClueCode contract.
type ClueCodeDefaultAdminTransferScheduledIterator struct {
	Event *ClueCodeDefaultAdminTransferScheduled // Event containing the contract specifics and raw log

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
func (it *ClueCodeDefaultAdminTransferScheduledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeDefaultAdminTransferScheduled)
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
		it.Event = new(ClueCodeDefaultAdminTransferScheduled)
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
func (it *ClueCodeDefaultAdminTransferScheduledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeDefaultAdminTransferScheduledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeDefaultAdminTransferScheduled represents a DefaultAdminTransferScheduled event raised by the ClueCode contract.
type ClueCodeDefaultAdminTransferScheduled struct {
	NewAdmin       common.Address
	AcceptSchedule *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterDefaultAdminTransferScheduled is a free log retrieval operation binding the contract event 0x3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed6.
//
// Solidity: event DefaultAdminTransferScheduled(address indexed newAdmin, uint48 acceptSchedule)
func (_ClueCode *ClueCodeFilterer) FilterDefaultAdminTransferScheduled(opts *bind.FilterOpts, newAdmin []common.Address) (*ClueCodeDefaultAdminTransferScheduledIterator, error) {

	var newAdminRule []interface{}
	for _, newAdminItem := range newAdmin {
		newAdminRule = append(newAdminRule, newAdminItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "DefaultAdminTransferScheduled", newAdminRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeDefaultAdminTransferScheduledIterator{contract: _ClueCode.contract, event: "DefaultAdminTransferScheduled", logs: logs, sub: sub}, nil
}

// WatchDefaultAdminTransferScheduled is a free log subscription operation binding the contract event 0x3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed6.
//
// Solidity: event DefaultAdminTransferScheduled(address indexed newAdmin, uint48 acceptSchedule)
func (_ClueCode *ClueCodeFilterer) WatchDefaultAdminTransferScheduled(opts *bind.WatchOpts, sink chan<- *ClueCodeDefaultAdminTransferScheduled, newAdmin []common.Address) (event.Subscription, error) {

	var newAdminRule []interface{}
	for _, newAdminItem := range newAdmin {
		newAdminRule = append(newAdminRule, newAdminItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "DefaultAdminTransferScheduled", newAdminRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeDefaultAdminTransferScheduled)
				if err := _ClueCode.contract.UnpackLog(event, "DefaultAdminTransferScheduled", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseDefaultAdminTransferScheduled(log types.Log) (*ClueCodeDefaultAdminTransferScheduled, error) {
	event := new(ClueCodeDefaultAdminTransferScheduled)
	if err := _ClueCode.contract.UnpackLog(event, "DefaultAdminTransferScheduled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeMetadataFrozenIterator is returned from FilterMetadataFrozen and is used to iterate over the raw logs and unpacked data for MetadataFrozen events raised by the ClueCode contract.
type ClueCodeMetadataFrozenIterator struct {
	Event *ClueCodeMetadataFrozen // Event containing the contract specifics and raw log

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
func (it *ClueCodeMetadataFrozenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeMetadataFrozen)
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
		it.Event = new(ClueCodeMetadataFrozen)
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
func (it *ClueCodeMetadataFrozenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeMetadataFrozenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeMetadataFrozen represents a MetadataFrozen event raised by the ClueCode contract.
type ClueCodeMetadataFrozen struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterMetadataFrozen is a free log retrieval operation binding the contract event 0xeef043febddf4e1d1cf1f72ff1407b84e036e805aa0934418cb82095da8d7164.
//
// Solidity: event MetadataFrozen()
func (_ClueCode *ClueCodeFilterer) FilterMetadataFrozen(opts *bind.FilterOpts) (*ClueCodeMetadataFrozenIterator, error) {

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "MetadataFrozen")
	if err != nil {
		return nil, err
	}
	return &ClueCodeMetadataFrozenIterator{contract: _ClueCode.contract, event: "MetadataFrozen", logs: logs, sub: sub}, nil
}

// WatchMetadataFrozen is a free log subscription operation binding the contract event 0xeef043febddf4e1d1cf1f72ff1407b84e036e805aa0934418cb82095da8d7164.
//
// Solidity: event MetadataFrozen()
func (_ClueCode *ClueCodeFilterer) WatchMetadataFrozen(opts *bind.WatchOpts, sink chan<- *ClueCodeMetadataFrozen) (event.Subscription, error) {

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "MetadataFrozen")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeMetadataFrozen)
				if err := _ClueCode.contract.UnpackLog(event, "MetadataFrozen", log); err != nil {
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

// ParseMetadataFrozen is a log parse operation binding the contract event 0xeef043febddf4e1d1cf1f72ff1407b84e036e805aa0934418cb82095da8d7164.
//
// Solidity: event MetadataFrozen()
func (_ClueCode *ClueCodeFilterer) ParseMetadataFrozen(log types.Log) (*ClueCodeMetadataFrozen, error) {
	event := new(ClueCodeMetadataFrozen)
	if err := _ClueCode.contract.UnpackLog(event, "MetadataFrozen", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeMetadataSetIterator is returned from FilterMetadataSet and is used to iterate over the raw logs and unpacked data for MetadataSet events raised by the ClueCode contract.
type ClueCodeMetadataSetIterator struct {
	Event *ClueCodeMetadataSet // Event containing the contract specifics and raw log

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
func (it *ClueCodeMetadataSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeMetadataSet)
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
		it.Event = new(ClueCodeMetadataSet)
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
func (it *ClueCodeMetadataSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeMetadataSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeMetadataSet represents a MetadataSet event raised by the ClueCode contract.
type ClueCodeMetadataSet struct {
	Code *big.Int
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterMetadataSet is a free log retrieval operation binding the contract event 0x043282acb0221e6f17ff7e7e56f271a3c5550143829948a198bc6025fa1e7b88.
//
// Solidity: event MetadataSet(uint256 indexed code)
func (_ClueCode *ClueCodeFilterer) FilterMetadataSet(opts *bind.FilterOpts, code []*big.Int) (*ClueCodeMetadataSetIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "MetadataSet", codeRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeMetadataSetIterator{contract: _ClueCode.contract, event: "MetadataSet", logs: logs, sub: sub}, nil
}

// WatchMetadataSet is a free log subscription operation binding the contract event 0x043282acb0221e6f17ff7e7e56f271a3c5550143829948a198bc6025fa1e7b88.
//
// Solidity: event MetadataSet(uint256 indexed code)
func (_ClueCode *ClueCodeFilterer) WatchMetadataSet(opts *bind.WatchOpts, sink chan<- *ClueCodeMetadataSet, code []*big.Int) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "MetadataSet", codeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeMetadataSet)
				if err := _ClueCode.contract.UnpackLog(event, "MetadataSet", log); err != nil {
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

// ParseMetadataSet is a log parse operation binding the contract event 0x043282acb0221e6f17ff7e7e56f271a3c5550143829948a198bc6025fa1e7b88.
//
// Solidity: event MetadataSet(uint256 indexed code)
func (_ClueCode *ClueCodeFilterer) ParseMetadataSet(log types.Log) (*ClueCodeMetadataSet, error) {
	event := new(ClueCodeMetadataSet)
	if err := _ClueCode.contract.UnpackLog(event, "MetadataSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeMetadataUpdateIterator is returned from FilterMetadataUpdate and is used to iterate over the raw logs and unpacked data for MetadataUpdate events raised by the ClueCode contract.
type ClueCodeMetadataUpdateIterator struct {
	Event *ClueCodeMetadataUpdate // Event containing the contract specifics and raw log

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
func (it *ClueCodeMetadataUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeMetadataUpdate)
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
		it.Event = new(ClueCodeMetadataUpdate)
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
func (it *ClueCodeMetadataUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeMetadataUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeMetadataUpdate represents a MetadataUpdate event raised by the ClueCode contract.
type ClueCodeMetadataUpdate struct {
	TokenId *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterMetadataUpdate is a free log retrieval operation binding the contract event 0xf8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce7.
//
// Solidity: event MetadataUpdate(uint256 _tokenId)
func (_ClueCode *ClueCodeFilterer) FilterMetadataUpdate(opts *bind.FilterOpts) (*ClueCodeMetadataUpdateIterator, error) {

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "MetadataUpdate")
	if err != nil {
		return nil, err
	}
	return &ClueCodeMetadataUpdateIterator{contract: _ClueCode.contract, event: "MetadataUpdate", logs: logs, sub: sub}, nil
}

// WatchMetadataUpdate is a free log subscription operation binding the contract event 0xf8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce7.
//
// Solidity: event MetadataUpdate(uint256 _tokenId)
func (_ClueCode *ClueCodeFilterer) WatchMetadataUpdate(opts *bind.WatchOpts, sink chan<- *ClueCodeMetadataUpdate) (event.Subscription, error) {

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "MetadataUpdate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeMetadataUpdate)
				if err := _ClueCode.contract.UnpackLog(event, "MetadataUpdate", log); err != nil {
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

// ParseMetadataUpdate is a log parse operation binding the contract event 0xf8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce7.
//
// Solidity: event MetadataUpdate(uint256 _tokenId)
func (_ClueCode *ClueCodeFilterer) ParseMetadataUpdate(log types.Log) (*ClueCodeMetadataUpdate, error) {
	event := new(ClueCodeMetadataUpdate)
	if err := _ClueCode.contract.UnpackLog(event, "MetadataUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeOrgRoleAdminSetIterator is returned from FilterOrgRoleAdminSet and is used to iterate over the raw logs and unpacked data for OrgRoleAdminSet events raised by the ClueCode contract.
type ClueCodeOrgRoleAdminSetIterator struct {
	Event *ClueCodeOrgRoleAdminSet // Event containing the contract specifics and raw log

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
func (it *ClueCodeOrgRoleAdminSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeOrgRoleAdminSet)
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
		it.Event = new(ClueCodeOrgRoleAdminSet)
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
func (it *ClueCodeOrgRoleAdminSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeOrgRoleAdminSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeOrgRoleAdminSet represents a OrgRoleAdminSet event raised by the ClueCode contract.
type ClueCodeOrgRoleAdminSet struct {
	OrgId     *big.Int
	Role      [32]byte
	AdminRole [32]byte
	Sender    common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterOrgRoleAdminSet is a free log retrieval operation binding the contract event 0x43742a101bac9bccb292ef33a868fd0e7744471bd7bc8a5729c40ebfd66810ff.
//
// Solidity: event OrgRoleAdminSet(uint256 indexed orgId, bytes32 indexed role, bytes32 indexed adminRole, address sender)
func (_ClueCode *ClueCodeFilterer) FilterOrgRoleAdminSet(opts *bind.FilterOpts, orgId []*big.Int, role [][32]byte, adminRole [][32]byte) (*ClueCodeOrgRoleAdminSetIterator, error) {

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

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "OrgRoleAdminSet", orgIdRule, roleRule, adminRoleRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeOrgRoleAdminSetIterator{contract: _ClueCode.contract, event: "OrgRoleAdminSet", logs: logs, sub: sub}, nil
}

// WatchOrgRoleAdminSet is a free log subscription operation binding the contract event 0x43742a101bac9bccb292ef33a868fd0e7744471bd7bc8a5729c40ebfd66810ff.
//
// Solidity: event OrgRoleAdminSet(uint256 indexed orgId, bytes32 indexed role, bytes32 indexed adminRole, address sender)
func (_ClueCode *ClueCodeFilterer) WatchOrgRoleAdminSet(opts *bind.WatchOpts, sink chan<- *ClueCodeOrgRoleAdminSet, orgId []*big.Int, role [][32]byte, adminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "OrgRoleAdminSet", orgIdRule, roleRule, adminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeOrgRoleAdminSet)
				if err := _ClueCode.contract.UnpackLog(event, "OrgRoleAdminSet", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseOrgRoleAdminSet(log types.Log) (*ClueCodeOrgRoleAdminSet, error) {
	event := new(ClueCodeOrgRoleAdminSet)
	if err := _ClueCode.contract.UnpackLog(event, "OrgRoleAdminSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeOrgRoleGrantedIterator is returned from FilterOrgRoleGranted and is used to iterate over the raw logs and unpacked data for OrgRoleGranted events raised by the ClueCode contract.
type ClueCodeOrgRoleGrantedIterator struct {
	Event *ClueCodeOrgRoleGranted // Event containing the contract specifics and raw log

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
func (it *ClueCodeOrgRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeOrgRoleGranted)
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
		it.Event = new(ClueCodeOrgRoleGranted)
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
func (it *ClueCodeOrgRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeOrgRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeOrgRoleGranted represents a OrgRoleGranted event raised by the ClueCode contract.
type ClueCodeOrgRoleGranted struct {
	OrgId   *big.Int
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOrgRoleGranted is a free log retrieval operation binding the contract event 0x85380349b6a7787969a141ed1c18a0e7ab27da2a0ba531f10c41f02b8823ab09.
//
// Solidity: event OrgRoleGranted(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender)
func (_ClueCode *ClueCodeFilterer) FilterOrgRoleGranted(opts *bind.FilterOpts, orgId []*big.Int, role [][32]byte, account []common.Address) (*ClueCodeOrgRoleGrantedIterator, error) {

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

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "OrgRoleGranted", orgIdRule, roleRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeOrgRoleGrantedIterator{contract: _ClueCode.contract, event: "OrgRoleGranted", logs: logs, sub: sub}, nil
}

// WatchOrgRoleGranted is a free log subscription operation binding the contract event 0x85380349b6a7787969a141ed1c18a0e7ab27da2a0ba531f10c41f02b8823ab09.
//
// Solidity: event OrgRoleGranted(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender)
func (_ClueCode *ClueCodeFilterer) WatchOrgRoleGranted(opts *bind.WatchOpts, sink chan<- *ClueCodeOrgRoleGranted, orgId []*big.Int, role [][32]byte, account []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "OrgRoleGranted", orgIdRule, roleRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeOrgRoleGranted)
				if err := _ClueCode.contract.UnpackLog(event, "OrgRoleGranted", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseOrgRoleGranted(log types.Log) (*ClueCodeOrgRoleGranted, error) {
	event := new(ClueCodeOrgRoleGranted)
	if err := _ClueCode.contract.UnpackLog(event, "OrgRoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeOrgRoleLockedIterator is returned from FilterOrgRoleLocked and is used to iterate over the raw logs and unpacked data for OrgRoleLocked events raised by the ClueCode contract.
type ClueCodeOrgRoleLockedIterator struct {
	Event *ClueCodeOrgRoleLocked // Event containing the contract specifics and raw log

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
func (it *ClueCodeOrgRoleLockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeOrgRoleLocked)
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
		it.Event = new(ClueCodeOrgRoleLocked)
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
func (it *ClueCodeOrgRoleLockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeOrgRoleLockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeOrgRoleLocked represents a OrgRoleLocked event raised by the ClueCode contract.
type ClueCodeOrgRoleLocked struct {
	OrgId  *big.Int
	Role   [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrgRoleLocked is a free log retrieval operation binding the contract event 0x32022fa3904ee6d4641532bbf3e041ffe32346f5c071417eaf04ae2c18bcfe24.
//
// Solidity: event OrgRoleLocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender)
func (_ClueCode *ClueCodeFilterer) FilterOrgRoleLocked(opts *bind.FilterOpts, orgId []*big.Int, role [][32]byte, sender []common.Address) (*ClueCodeOrgRoleLockedIterator, error) {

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

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "OrgRoleLocked", orgIdRule, roleRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeOrgRoleLockedIterator{contract: _ClueCode.contract, event: "OrgRoleLocked", logs: logs, sub: sub}, nil
}

// WatchOrgRoleLocked is a free log subscription operation binding the contract event 0x32022fa3904ee6d4641532bbf3e041ffe32346f5c071417eaf04ae2c18bcfe24.
//
// Solidity: event OrgRoleLocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender)
func (_ClueCode *ClueCodeFilterer) WatchOrgRoleLocked(opts *bind.WatchOpts, sink chan<- *ClueCodeOrgRoleLocked, orgId []*big.Int, role [][32]byte, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "OrgRoleLocked", orgIdRule, roleRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeOrgRoleLocked)
				if err := _ClueCode.contract.UnpackLog(event, "OrgRoleLocked", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseOrgRoleLocked(log types.Log) (*ClueCodeOrgRoleLocked, error) {
	event := new(ClueCodeOrgRoleLocked)
	if err := _ClueCode.contract.UnpackLog(event, "OrgRoleLocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeOrgRoleRevokedIterator is returned from FilterOrgRoleRevoked and is used to iterate over the raw logs and unpacked data for OrgRoleRevoked events raised by the ClueCode contract.
type ClueCodeOrgRoleRevokedIterator struct {
	Event *ClueCodeOrgRoleRevoked // Event containing the contract specifics and raw log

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
func (it *ClueCodeOrgRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeOrgRoleRevoked)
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
		it.Event = new(ClueCodeOrgRoleRevoked)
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
func (it *ClueCodeOrgRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeOrgRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeOrgRoleRevoked represents a OrgRoleRevoked event raised by the ClueCode contract.
type ClueCodeOrgRoleRevoked struct {
	OrgId   *big.Int
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOrgRoleRevoked is a free log retrieval operation binding the contract event 0x5ec7f1c04aca4288b6c9dc916fa87ed1f6a2ac2e31bcdd0ba0eca7486abda434.
//
// Solidity: event OrgRoleRevoked(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender)
func (_ClueCode *ClueCodeFilterer) FilterOrgRoleRevoked(opts *bind.FilterOpts, orgId []*big.Int, role [][32]byte, account []common.Address) (*ClueCodeOrgRoleRevokedIterator, error) {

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

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "OrgRoleRevoked", orgIdRule, roleRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeOrgRoleRevokedIterator{contract: _ClueCode.contract, event: "OrgRoleRevoked", logs: logs, sub: sub}, nil
}

// WatchOrgRoleRevoked is a free log subscription operation binding the contract event 0x5ec7f1c04aca4288b6c9dc916fa87ed1f6a2ac2e31bcdd0ba0eca7486abda434.
//
// Solidity: event OrgRoleRevoked(uint256 indexed orgId, bytes32 indexed role, address indexed account, address sender)
func (_ClueCode *ClueCodeFilterer) WatchOrgRoleRevoked(opts *bind.WatchOpts, sink chan<- *ClueCodeOrgRoleRevoked, orgId []*big.Int, role [][32]byte, account []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "OrgRoleRevoked", orgIdRule, roleRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeOrgRoleRevoked)
				if err := _ClueCode.contract.UnpackLog(event, "OrgRoleRevoked", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseOrgRoleRevoked(log types.Log) (*ClueCodeOrgRoleRevoked, error) {
	event := new(ClueCodeOrgRoleRevoked)
	if err := _ClueCode.contract.UnpackLog(event, "OrgRoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeOrgRoleUnlockedIterator is returned from FilterOrgRoleUnlocked and is used to iterate over the raw logs and unpacked data for OrgRoleUnlocked events raised by the ClueCode contract.
type ClueCodeOrgRoleUnlockedIterator struct {
	Event *ClueCodeOrgRoleUnlocked // Event containing the contract specifics and raw log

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
func (it *ClueCodeOrgRoleUnlockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeOrgRoleUnlocked)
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
		it.Event = new(ClueCodeOrgRoleUnlocked)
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
func (it *ClueCodeOrgRoleUnlockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeOrgRoleUnlockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeOrgRoleUnlocked represents a OrgRoleUnlocked event raised by the ClueCode contract.
type ClueCodeOrgRoleUnlocked struct {
	OrgId  *big.Int
	Role   [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrgRoleUnlocked is a free log retrieval operation binding the contract event 0xdb34eae716ee0fb72cbe7812fd3cf5f76fa03cd998d58ac3237c1e483171ae5b.
//
// Solidity: event OrgRoleUnlocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender)
func (_ClueCode *ClueCodeFilterer) FilterOrgRoleUnlocked(opts *bind.FilterOpts, orgId []*big.Int, role [][32]byte, sender []common.Address) (*ClueCodeOrgRoleUnlockedIterator, error) {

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

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "OrgRoleUnlocked", orgIdRule, roleRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeOrgRoleUnlockedIterator{contract: _ClueCode.contract, event: "OrgRoleUnlocked", logs: logs, sub: sub}, nil
}

// WatchOrgRoleUnlocked is a free log subscription operation binding the contract event 0xdb34eae716ee0fb72cbe7812fd3cf5f76fa03cd998d58ac3237c1e483171ae5b.
//
// Solidity: event OrgRoleUnlocked(uint256 indexed orgId, bytes32 indexed role, address indexed sender)
func (_ClueCode *ClueCodeFilterer) WatchOrgRoleUnlocked(opts *bind.WatchOpts, sink chan<- *ClueCodeOrgRoleUnlocked, orgId []*big.Int, role [][32]byte, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "OrgRoleUnlocked", orgIdRule, roleRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeOrgRoleUnlocked)
				if err := _ClueCode.contract.UnpackLog(event, "OrgRoleUnlocked", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseOrgRoleUnlocked(log types.Log) (*ClueCodeOrgRoleUnlocked, error) {
	event := new(ClueCodeOrgRoleUnlocked)
	if err := _ClueCode.contract.UnpackLog(event, "OrgRoleUnlocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeOrganisationCreatedIterator is returned from FilterOrganisationCreated and is used to iterate over the raw logs and unpacked data for OrganisationCreated events raised by the ClueCode contract.
type ClueCodeOrganisationCreatedIterator struct {
	Event *ClueCodeOrganisationCreated // Event containing the contract specifics and raw log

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
func (it *ClueCodeOrganisationCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeOrganisationCreated)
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
		it.Event = new(ClueCodeOrganisationCreated)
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
func (it *ClueCodeOrganisationCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeOrganisationCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeOrganisationCreated represents a OrganisationCreated event raised by the ClueCode contract.
type ClueCodeOrganisationCreated struct {
	OrgId   *big.Int
	Creator common.Address
	Name    string
	Website string
	Signer  [32]byte
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOrganisationCreated is a free log retrieval operation binding the contract event 0x348135f88aa8ce4c1407d6793b8f20ed93e7fe49d79fb5d8874cf8b7ce4c6b78.
//
// Solidity: event OrganisationCreated(uint256 indexed orgId, address indexed creator, string name, string website, bytes32 signer)
func (_ClueCode *ClueCodeFilterer) FilterOrganisationCreated(opts *bind.FilterOpts, orgId []*big.Int, creator []common.Address) (*ClueCodeOrganisationCreatedIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "OrganisationCreated", orgIdRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeOrganisationCreatedIterator{contract: _ClueCode.contract, event: "OrganisationCreated", logs: logs, sub: sub}, nil
}

// WatchOrganisationCreated is a free log subscription operation binding the contract event 0x348135f88aa8ce4c1407d6793b8f20ed93e7fe49d79fb5d8874cf8b7ce4c6b78.
//
// Solidity: event OrganisationCreated(uint256 indexed orgId, address indexed creator, string name, string website, bytes32 signer)
func (_ClueCode *ClueCodeFilterer) WatchOrganisationCreated(opts *bind.WatchOpts, sink chan<- *ClueCodeOrganisationCreated, orgId []*big.Int, creator []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "OrganisationCreated", orgIdRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeOrganisationCreated)
				if err := _ClueCode.contract.UnpackLog(event, "OrganisationCreated", log); err != nil {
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

// ParseOrganisationCreated is a log parse operation binding the contract event 0x348135f88aa8ce4c1407d6793b8f20ed93e7fe49d79fb5d8874cf8b7ce4c6b78.
//
// Solidity: event OrganisationCreated(uint256 indexed orgId, address indexed creator, string name, string website, bytes32 signer)
func (_ClueCode *ClueCodeFilterer) ParseOrganisationCreated(log types.Log) (*ClueCodeOrganisationCreated, error) {
	event := new(ClueCodeOrganisationCreated)
	if err := _ClueCode.contract.UnpackLog(event, "OrganisationCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeOrganisationSignerAddedIterator is returned from FilterOrganisationSignerAdded and is used to iterate over the raw logs and unpacked data for OrganisationSignerAdded events raised by the ClueCode contract.
type ClueCodeOrganisationSignerAddedIterator struct {
	Event *ClueCodeOrganisationSignerAdded // Event containing the contract specifics and raw log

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
func (it *ClueCodeOrganisationSignerAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeOrganisationSignerAdded)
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
		it.Event = new(ClueCodeOrganisationSignerAdded)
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
func (it *ClueCodeOrganisationSignerAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeOrganisationSignerAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeOrganisationSignerAdded represents a OrganisationSignerAdded event raised by the ClueCode contract.
type ClueCodeOrganisationSignerAdded struct {
	OrgId  *big.Int
	Signer [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrganisationSignerAdded is a free log retrieval operation binding the contract event 0x6a609b983356435edbf5f72ff3239970c0b88d9299c32464d5a36e78dad6aefa.
//
// Solidity: event OrganisationSignerAdded(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueCode *ClueCodeFilterer) FilterOrganisationSignerAdded(opts *bind.FilterOpts, orgId []*big.Int, signer [][32]byte, sender []common.Address) (*ClueCodeOrganisationSignerAddedIterator, error) {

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

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "OrganisationSignerAdded", orgIdRule, signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeOrganisationSignerAddedIterator{contract: _ClueCode.contract, event: "OrganisationSignerAdded", logs: logs, sub: sub}, nil
}

// WatchOrganisationSignerAdded is a free log subscription operation binding the contract event 0x6a609b983356435edbf5f72ff3239970c0b88d9299c32464d5a36e78dad6aefa.
//
// Solidity: event OrganisationSignerAdded(uint256 indexed orgId, bytes32 indexed signer, address indexed sender)
func (_ClueCode *ClueCodeFilterer) WatchOrganisationSignerAdded(opts *bind.WatchOpts, sink chan<- *ClueCodeOrganisationSignerAdded, orgId []*big.Int, signer [][32]byte, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "OrganisationSignerAdded", orgIdRule, signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeOrganisationSignerAdded)
				if err := _ClueCode.contract.UnpackLog(event, "OrganisationSignerAdded", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseOrganisationSignerAdded(log types.Log) (*ClueCodeOrganisationSignerAdded, error) {
	event := new(ClueCodeOrganisationSignerAdded)
	if err := _ClueCode.contract.UnpackLog(event, "OrganisationSignerAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeOrganisationVerificationFlagSetIterator is returned from FilterOrganisationVerificationFlagSet and is used to iterate over the raw logs and unpacked data for OrganisationVerificationFlagSet events raised by the ClueCode contract.
type ClueCodeOrganisationVerificationFlagSetIterator struct {
	Event *ClueCodeOrganisationVerificationFlagSet // Event containing the contract specifics and raw log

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
func (it *ClueCodeOrganisationVerificationFlagSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeOrganisationVerificationFlagSet)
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
		it.Event = new(ClueCodeOrganisationVerificationFlagSet)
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
func (it *ClueCodeOrganisationVerificationFlagSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeOrganisationVerificationFlagSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeOrganisationVerificationFlagSet represents a OrganisationVerificationFlagSet event raised by the ClueCode contract.
type ClueCodeOrganisationVerificationFlagSet struct {
	OrgId  *big.Int
	Flag   uint32
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOrganisationVerificationFlagSet is a free log retrieval operation binding the contract event 0xf01c788a310d04c6e2454cc1004082cda75fe6fb8cecf3fbc35a9a5d6714d0ca.
//
// Solidity: event OrganisationVerificationFlagSet(uint256 indexed orgId, uint32 flag, address indexed sender)
func (_ClueCode *ClueCodeFilterer) FilterOrganisationVerificationFlagSet(opts *bind.FilterOpts, orgId []*big.Int, sender []common.Address) (*ClueCodeOrganisationVerificationFlagSetIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "OrganisationVerificationFlagSet", orgIdRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeOrganisationVerificationFlagSetIterator{contract: _ClueCode.contract, event: "OrganisationVerificationFlagSet", logs: logs, sub: sub}, nil
}

// WatchOrganisationVerificationFlagSet is a free log subscription operation binding the contract event 0xf01c788a310d04c6e2454cc1004082cda75fe6fb8cecf3fbc35a9a5d6714d0ca.
//
// Solidity: event OrganisationVerificationFlagSet(uint256 indexed orgId, uint32 flag, address indexed sender)
func (_ClueCode *ClueCodeFilterer) WatchOrganisationVerificationFlagSet(opts *bind.WatchOpts, sink chan<- *ClueCodeOrganisationVerificationFlagSet, orgId []*big.Int, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "OrganisationVerificationFlagSet", orgIdRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeOrganisationVerificationFlagSet)
				if err := _ClueCode.contract.UnpackLog(event, "OrganisationVerificationFlagSet", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseOrganisationVerificationFlagSet(log types.Log) (*ClueCodeOrganisationVerificationFlagSet, error) {
	event := new(ClueCodeOrganisationVerificationFlagSet)
	if err := _ClueCode.contract.UnpackLog(event, "OrganisationVerificationFlagSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the ClueCode contract.
type ClueCodeRoleAdminChangedIterator struct {
	Event *ClueCodeRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *ClueCodeRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeRoleAdminChanged)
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
		it.Event = new(ClueCodeRoleAdminChanged)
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
func (it *ClueCodeRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeRoleAdminChanged represents a RoleAdminChanged event raised by the ClueCode contract.
type ClueCodeRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueCode *ClueCodeFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*ClueCodeRoleAdminChangedIterator, error) {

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

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeRoleAdminChangedIterator{contract: _ClueCode.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueCode *ClueCodeFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *ClueCodeRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeRoleAdminChanged)
				if err := _ClueCode.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseRoleAdminChanged(log types.Log) (*ClueCodeRoleAdminChanged, error) {
	event := new(ClueCodeRoleAdminChanged)
	if err := _ClueCode.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the ClueCode contract.
type ClueCodeRoleGrantedIterator struct {
	Event *ClueCodeRoleGranted // Event containing the contract specifics and raw log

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
func (it *ClueCodeRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeRoleGranted)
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
		it.Event = new(ClueCodeRoleGranted)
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
func (it *ClueCodeRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeRoleGranted represents a RoleGranted event raised by the ClueCode contract.
type ClueCodeRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueCode *ClueCodeFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*ClueCodeRoleGrantedIterator, error) {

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

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeRoleGrantedIterator{contract: _ClueCode.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueCode *ClueCodeFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *ClueCodeRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeRoleGranted)
				if err := _ClueCode.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseRoleGranted(log types.Log) (*ClueCodeRoleGranted, error) {
	event := new(ClueCodeRoleGranted)
	if err := _ClueCode.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the ClueCode contract.
type ClueCodeRoleRevokedIterator struct {
	Event *ClueCodeRoleRevoked // Event containing the contract specifics and raw log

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
func (it *ClueCodeRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeRoleRevoked)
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
		it.Event = new(ClueCodeRoleRevoked)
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
func (it *ClueCodeRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeRoleRevoked represents a RoleRevoked event raised by the ClueCode contract.
type ClueCodeRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueCode *ClueCodeFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*ClueCodeRoleRevokedIterator, error) {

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

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeRoleRevokedIterator{contract: _ClueCode.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueCode *ClueCodeFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *ClueCodeRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeRoleRevoked)
				if err := _ClueCode.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_ClueCode *ClueCodeFilterer) ParseRoleRevoked(log types.Log) (*ClueCodeRoleRevoked, error) {
	event := new(ClueCodeRoleRevoked)
	if err := _ClueCode.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueCodeTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the ClueCode contract.
type ClueCodeTransferIterator struct {
	Event *ClueCodeTransfer // Event containing the contract specifics and raw log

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
func (it *ClueCodeTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeTransfer)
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
		it.Event = new(ClueCodeTransfer)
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
func (it *ClueCodeTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeTransfer represents a Transfer event raised by the ClueCode contract.
type ClueCodeTransfer struct {
	From    common.Address
	To      common.Address
	TokenId *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (_ClueCode *ClueCodeFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address, tokenId []*big.Int) (*ClueCodeTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "Transfer", fromRule, toRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeTransferIterator{contract: _ClueCode.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (_ClueCode *ClueCodeFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *ClueCodeTransfer, from []common.Address, to []common.Address, tokenId []*big.Int) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var tokenIdRule []interface{}
	for _, tokenIdItem := range tokenId {
		tokenIdRule = append(tokenIdRule, tokenIdItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "Transfer", fromRule, toRule, tokenIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeTransfer)
				if err := _ClueCode.contract.UnpackLog(event, "Transfer", log); err != nil {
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

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 indexed tokenId)
func (_ClueCode *ClueCodeFilterer) ParseTransfer(log types.Log) (*ClueCodeTransfer, error) {
	event := new(ClueCodeTransfer)
	if err := _ClueCode.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
