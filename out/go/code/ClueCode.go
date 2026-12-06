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

// ClueCodeMetaData contains all meta data concerning the ClueCode contract.
var ClueCodeMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIClueEntities\",\"name\":\"entities_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"admin\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"adminDelay\",\"type\":\"uint48\"},{\"internalType\":\"address\",\"name\":\"minter\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"initialURI\",\"type\":\"string\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"name\":\"AccessControlEnforcedDefaultAdminDelay\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AccessControlEnforcedDefaultAdminRules\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"defaultAdmin\",\"type\":\"address\"}],\"name\":\"AccessControlInvalidDefaultAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CannotSetOpenViaStatus\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"CodeAlreadyMinted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"existingOrgId\",\"type\":\"uint256\"}],\"name\":\"CodeAlreadyVaulted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"CodeMetadataIsFrozen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"CodeNotMinted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotStateless\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotVaulted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConstrictEmptyName\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"ConstrictInterfaceAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"ConstrictInterfaceNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictInterfaceNotSupported\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"ConstrictInvalidInterfaceId\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictMissingRole\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictRoleNotGranted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConstrictZeroAddress\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC721IncorrectOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ERC721InsufficientApproval\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC721InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"ERC721InvalidOperator\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC721InvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC721InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC721InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ERC721NonexistentToken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"next\",\"type\":\"uint8\"}],\"name\":\"InvalidCodeStatusTransition\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"InvalidERC721Sender\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidEntitiesAddress\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"InvalidProviderCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MetadataIsFrozen\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"adminRole\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"MissingOrgRole\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotCodeOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"OrganisationNotActive\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"approved\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"newBaseURI\",\"type\":\"string\"}],\"name\":\"BaseURIUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_fromTokenId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_toTokenId\",\"type\":\"uint256\"}],\"name\":\"BatchMetadataUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"CodeMetadataFrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"CodeReleased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"CodeStatusSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"initiator\",\"type\":\"address\"}],\"name\":\"CodeVaulted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"ContractInterfaceRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"DefaultAdminDelayChangeCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"effectSchedule\",\"type\":\"uint48\"}],\"name\":\"DefaultAdminDelayChangeScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"DefaultAdminTransferCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint48\",\"name\":\"acceptSchedule\",\"type\":\"uint48\"}],\"name\":\"DefaultAdminTransferScheduled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"MetadataFrozen\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"MetadataSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_tokenId\",\"type\":\"uint256\"}],\"name\":\"MetadataUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SUPPLY\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"METADATA_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MINTER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allVaultCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"},{\"internalType\":\"uint32\",\"name\":\"total\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"baseURI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"beginDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cancelDefaultAdminTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"canonical\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"}],\"name\":\"changeDefaultAdminDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"clearMetadata\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"clueEntities\",\"outputs\":[{\"internalType\":\"contractIClueEntities\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"codeFrozen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeOrg\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeStatus\",\"outputs\":[{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdminDelay\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultAdminDelayIncreaseWait\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"freezeCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"freezeMetadata\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"getApproved\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"gradeOf\",\"outputs\":[{\"internalType\":\"enumIClueCode.Grade\",\"name\":\"g\",\"type\":\"uint8\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantConstrictRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"hasMetadata\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"isMinted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"isValidCode\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"metadata\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"metadataFrozen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"metadataOf\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"image\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"externalUrl\",\"type\":\"string\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"traitType\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"internalType\":\"structIClueCode.Trait[]\",\"name\":\"traits\",\"type\":\"tuple[]\"}],\"internalType\":\"structIClueCode.CodeMetadata\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"codes\",\"type\":\"uint256[]\"}],\"name\":\"mintBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"image\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"externalUrl\",\"type\":\"string\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"traitType\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"internalType\":\"structIClueCode.Trait[]\",\"name\":\"traits\",\"type\":\"tuple[]\"}],\"internalType\":\"structIClueCode.CodeMetadata\",\"name\":\"md\",\"type\":\"tuple\"}],\"name\":\"mintWithMetadata\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onERC721Received\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"organisationVaultCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"ownerOf\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingDefaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"},{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingDefaultAdminDelay\",\"outputs\":[{\"internalType\":\"uint48\",\"name\":\"newDelay\",\"type\":\"uint48\"},{\"internalType\":\"uint48\",\"name\":\"schedule\",\"type\":\"uint48\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"releaseVaultCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeConstrictRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollbackDefaultAdminDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"newBaseURI\",\"type\":\"string\"}],\"name\":\"setBaseURI\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"setCodeStatus\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"image\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"externalUrl\",\"type\":\"string\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"traitType\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"internalType\":\"structIClueCode.Trait[]\",\"name\":\"traits\",\"type\":\"tuple[]\"}],\"internalType\":\"structIClueCode.CodeMetadata\",\"name\":\"md\",\"type\":\"tuple\"}],\"name\":\"setMetadata\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"codes\",\"type\":\"uint256[]\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"description\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"image\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"externalUrl\",\"type\":\"string\"},{\"components\":[{\"internalType\":\"string\",\"name\":\"traitType\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"value\",\"type\":\"string\"}],\"internalType\":\"structIClueCode.Trait[]\",\"name\":\"traits\",\"type\":\"tuple[]\"}],\"internalType\":\"structIClueCode.CodeMetadata[]\",\"name\":\"mds\",\"type\":\"tuple[]\"}],\"name\":\"setMetadataBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"id\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"code\",\"type\":\"uint256\"}],\"name\":\"tokenURI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalMinted\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"vaultCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x604060a08152346200071a5762005d5990813803806200001f816200073f565b93843982019160a0818403126200071a578051906001600160a01b03821682036200071a57620000526020820162000765565b918382015165ffffffffffff811681036200071a57620000756060840162000765565b608084015190936001600160401b0382116200071a570186601f820112156200071a5780516001600160401b038111620004c957620000be601f8201601f19166020016200073f565b97818952602082840101116200071a57620000e0916020808a0191016200077a565b620000ea6200071f565b6012815271436c75652050726f766964657220436f646560701b6020820152620001136200071f565b600381526243504360e81b6020820152815190916001600160401b038211620004c95760005490600182811c921680156200070f575b6020831014620004a85781601f849311620006af575b50602090601f8311600114620006335760009262000627575b50508160011b916000199060031b1c1916176000555b8051906001600160401b038211620004c95760015490600182811c921680156200061c575b6020831014620004a85781601f849311620005bb575b50602090601f83116001146200053d5760009262000531575b50508160011b916000199060031b1c1916176001555b6001600160a01b0384169081156200051957600780546001600160d01b031660d09290921b6001600160d01b0319169190911790556008546001600160a01b03811662000508576001600160a01b0319161760085562000258836200079f565b506001600b556001600160a01b03811615620004f7576080526200027b6200071f565b600d815260208101906c49436c7565526567697374727960981b825263f0cd76fb60e01b9182600052600960205260ff866000205416620004df57917f74e70808afaa5c2676329d083dea7412982d9f92f570e6e2f7117d0e406854936200031d8762000337979694620003309685600052600960205282600020600160ff19825416179055825193849260208452518092816020860152858501906200077a565b601f01601f19168101030190a262000820565b50620008c3565b5081516001600160401b038111620004c957601454600181811c91168015620004be575b6020821014620004a857601f81116200043e575b50602092601f8211600114620003d35792819293600092620003c7575b50508160011b916000199060031b1c1916176014555b5161539790816200096282396080518181816126e101528181613aee01526141910152f35b0151905038806200038c565b601f19821693601460005260206000209160005b8681106200042557508360019596106200040b575b505050811b01601455620003a2565b015160001960f88460031b161c19169055388080620003fc565b91926020600181928685015181550194019201620003e7565b60146000527fce6d7b5282bd9a3661ae061feed1dbda4e52ab073b1f9285be6e155d9c38d4ec601f830160051c810191602084106200049d575b601f0160051c01905b8181106200049057506200036f565b6000815560010162000481565b909150819062000478565b634e487b7160e01b600052602260045260246000fd5b90607f16906200035b565b634e487b7160e01b600052604160045260246000fd5b855163fb6b2a0d60e01b815260048101849052602490fd5b83516301844d4560e51b8152600490fd5b8551631fe1e13d60e11b8152600490fd5b8551636116401160e11b815260006004820152602490fd5b015190503880620001e2565b60016000908152935060008051602062005d3983398151915291905b601f19841685106200059f576001945083601f1981161062000585575b505050811b01600155620001f8565b015160001960f88460031b161c1916905538808062000576565b8181015183556020948501946001909301929091019062000559565b600160005290915060008051602062005d39833981519152601f840160051c81016020851062000614575b90849392915b601f830160051c8201811062000604575050620001c9565b60008155859450600101620005ec565b5080620005e6565b91607f1691620001b3565b01519050388062000178565b6000808052935060008051602062005d1983398151915291905b601f198416851062000693576001945083601f1981161062000679575b505050811b016000556200018e565b015160001960f88460031b161c191690553880806200066a565b818101518355602094850194600190930192909101906200064d565b6000805290915060008051602062005d19833981519152601f840160051c81016020851062000707575b90849392915b601f830160051c82018110620006f75750506200015f565b60008155859450600101620006df565b5080620006d9565b91607f169162000149565b600080fd5b60408051919082016001600160401b03811183821017620004c957604052565b6040519190601f01601f191682016001600160401b03811183821017620004c957604052565b51906001600160a01b03821682036200071a57565b60005b8381106200078e5750506000910152565b81810151838201526020016200077d565b6001600160a01b031660008181527f54cdd369e4e8a8515e52ca72ec816c2101831ad1f18bf44102ed171459c9b4f8602052604081205490919060ff166200081c5781805260066020526040822081835260205260408220600160ff19825416179055339160008051602062005cf98339815191528180a4600190565b5090565b6001600160a01b031660008181527f3195c024b2ddd6d9b8f6c836aa52f67fe69376c8903d009b80229b3ce4425f5160205260408120549091907f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a69060ff16620008be5780835260066020526040832082845260205260408320600160ff1982541617905560008051602062005cf9833981519152339380a4600190565b505090565b6001600160a01b031660008181527f767ec93f3018d5f6f9ad61a90116e6e164567b9a2d018a8d39fdbafd97069ec460205260408120549091907f6bd6b5318a46e5fff572d5e4258a20774aab40cc35ac7680654b9081fcc82f809060ff16620008be5780835260066020526040832082845260205260408320600160ff1982541617905560008051602062005cf9833981519152339380a460019056fe6080604052600436101561001257600080fd5b60003560e01c806301ffc9a714610412578063022d63fb1461040d57806306fdde0314610408578063081812fc1461040357806308eebbaa146103fe578063095ea7b3146103f95780630aa6220b146103f45780630ef7cc8e146103ef578063150b7a02146103ea5780631a3eb71e146103e55780631ac9a7d2146103e05780631cfaf219146103db57806323b872dd146103d6578063248a9ca3146103d15780632f2ff15d146103cc5780632fd718ac146103c757806332cb6b0c146103c257806333c41a90146103bd57806336568abe146103b857806338841782146103b357806340c10f19146103ae57806342842e0e146103a957806355f804b3146103a45780635bdf886e1461039f5780635fdbccc91461039a578063634e93da146103955780636352211e1461039057806363d039751461038b578063649a5ec7146103865780636c0360eb146103815780636de17ce41461037c57806370a0823114610377578063758753be1461037257806375ceb3411461036d57806384ef8ffc146103635780638a49dc59146103685780638da5cb5b14610363578063918ba32a1461035e57806391d14854146103595780639478eb061461035457806395d89b411461034f57806397e06ffe1461034a578063a1eda53c14610345578063a217fddf14610340578063a22cb4651461033b578063a2309ff814610336578063b88d4fde14610331578063c15b34171461032c578063c7c02bf514610327578063c87b56dd14610322578063cc8463c81461031d578063cefc142914610318578063cf6eefb714610313578063d111515d1461030e578063d3a8363814610309578063d539139314610304578063d547741f146102ff578063d602b9fd146102fa578063dca99a28146102f5578063e3684e39146102f0578063e7402d2a146102eb578063e985e9c5146102e6578063eb04aca2146102e15763fb3cc6c2146102dc57600080fd5b612a8e565b612983565b612937565b6128f4565b6128b8565b6127f9565b612794565b61274b565b612710565b6126cb565b61267d565b612642565b612594565b612569565b61254a565b612519565b6124e6565b61247f565b6123e3565b61233a565b612314565b6122b0565b612139565b6120ac565b612014565b611fd0565b611f76565b611f1c565b611f45565b611eac565b611e41565b611de4565b611da1565b611d07565b611a66565b6119b9565b611964565b611887565b6116ab565b611410565b611238565b611210565b6111df565b6111a4565b6110d5565b6110b7565b611099565b61100c565b610fb1565b610f82565b610f6b565b610e62565b610e33565b610ddd565b610d2e565b610bd3565b610a5b565b610958565b6106e0565b610668565b6105ac565b610532565b61042e565b6001600160e01b031981160361042957565b600080fd5b346104295760203660031901126104295761048a60043561044e81610417565b63ffffffff60e01b16632483248360e11b8114908115610516575b8115610505575b811561048e575b5060405190151581529081906020820190565b0390f35b6318a4c3c360e11b8114915081156104a8575b5038610477565b637965db0b60e01b8114915081156104c2575b50386104a1565b6380ac58cd60e01b8114915081156104f4575b81156104e3575b50386104bb565b6301ffc9a760e01b149050386104dc565b635b5e139f60e01b811491506104d5565b630ab0c85b60e11b81149150610470565b631a0f5b7960e01b81149150610469565b600091031261042957565b34610429576000366003190112610429576020604051620697808152f35b60005b8381106105635750506000910152565b8181015183820152602001610553565b9060209161058c81518092818552858086019101610550565b601f01601f1916010190565b9060206105a9928181520190610573565b90565b3461042957600080600319360112610665576040518180546105cd81611b72565b908184526020926001916001811690816000146106435750600114610609575b61048a856105fd81890382611c41565b60405191829182610598565b8080949650528483205b828410610630575050508161048a936105fd9282010193386105ed565b8054858501870152928501928101610613565b60ff191686860152505050151560051b82010191506105fd8161048a386105ed565b80fd5b346104295760203660031901126104295760043561068581613584565b506000526004602052602060018060a01b0360406000205416604051908152f35b90815180825260208080930193019160005b8281106106c6575050505090565b835163ffffffff16855293810193928101926001016106b8565b346104295760208060031936011261042957600435600052600d8152806040806000209080519182948161072a61071e889454809760209181520190565b91600052602060002090565b946000955b816007880110610888575461048a96610790959493929084828210610872575b828210610859575b828210610841575b82821061081c575b8282106107f7575b8282106107d2575b8282106107ad575b501061079f575b5090500385611c41565b519282849384528301906106a6565b60e01c815201859038610786565b846107c96001939663ffffffff8760c01c1663ffffffff169052565b0193018461077f565b846107ee6001939663ffffffff8760a01c1663ffffffff169052565b01930184610777565b846108136001939663ffffffff8760801c1663ffffffff169052565b0193018461076f565b846108386001939663ffffffff8760601c1663ffffffff169052565b01930184610767565b63ffffffff848a1c168552909301926001018461075f565b83811c63ffffffff168552909360019101930184610757565b63ffffffff84168552909301926001018461074f565b9495935091506001610100600892610937875461092c63ffffffff6108b48582851663ffffffff169052565b63ffffffff838e1c821616858e01525b63ffffffff838d1c821616858d01526108ea60608285828901921c1663ffffffff169052565b61090160808285828901921c1663ffffffff169052565b61091860a08285828901921c1663ffffffff169052565b60c09083828701921c1663ffffffff169052565b60e090811c90830152565b019401920193928591879361072f565b6001600160a01b0381160361042957565b346104295760403660031901126104295760043561097581610947565b6024359061098282613584565b33151580610a48575b80610a1e575b610a0257610a00926109e19181906001600160a01b0385811691167f8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925600080a46000526004602052604060002090565b80546001600160a01b0319166001600160a01b03909216919091179055565b005b60405163a9fbf51f60e01b8152336004820152602490fd5b0390fd5b5060018060a01b038116600052600560205260ff610a403360406000206130f1565b541615610991565b506001600160a01b03811633141561098b565b346104295760008060031936011261066557610a756135bf565b6008548060d01c80610a95575b600880546001600160a01b031690558280f35b421115610ab75765ffffffffffff610ab09160a01c16614c71565b3880610a82565b507f2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec58180a1610ab0565b90602090818352610afd815160a08486015260c0850190610573565b9180820151916080610b4b610b38610b24601f1997604097898b83030160408c0152610573565b6040850151888a83030160608b0152610573565b60608401518789830301848a0152610573565b9101519460a085828403019101528451928382528282019083808660051b8501019701956000935b868510610b8557505050505050505090565b90919293949596978680610bc1838686600196030189528c519083610bb183518b84528b840190610573565b9201519084818403910152610573565b9a019501950193969594929190610b73565b34610429576020806003193601126104295760806004356040908151610bf881611bc2565b60609381858093528287820152828582015282808201520152610c1a81612ab1565b50600052601683528060002092815192610c3384611bc2565b610c3c85611c62565b84526004600195610c4f60018201611c62565b84870152600292610c6260028301611c62565b86880152610c7260038301611c62565b9087015201908154916001600160401b038311610cfc57845193610c9b818560051b0186611c41565b83855260009182528082208186015b858410610cc5576080890187905287518061048a8b82610ae1565b84838b928a51610cd481611bdd565b610cdd86611c62565b8152610cea858701611c62565b83820152815201920193019290610caa565b611bac565b9181601f84011215610429578235916001600160401b038311610429576020838186019501011161042957565b3461042957608036600319011261042957610d4a600435610947565b610d55602435610947565b6064356001600160401b03811161042957610d74903690600401610d01565b5050303314801590610dc4575b8015610db6575b610d9e57604051630a85bd0160e11b8152602090f35b60405163ac35c5c360e01b8152336004820152602490fd5b506012546044351415610d88565b50610dd8610dd460115460ff1690565b1590565b610d81565b34610429576020366003190112610429576020610dfb6004356136f9565b610e0481610e24565b6040519015158152f35b634e487b7160e01b600052602160045260246000fd5b60041115610e2e57565b610e0e565b34610429576020366003190112610429576020610e51600435612ab1565b60405190610e5e81610e24565b8152f35b3461042957602036600319011261042957600435610e7e61360a565b610e8781613764565b7ff8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce7610f396000928084526016602052610ef2600460408620610ec881612b41565b610ed460018201612b41565b610ee060028201612b41565b610eec60038201612b41565b01612b8a565b80845260176020526040808520805460ff1916905551918291807f043282acb0221e6f17ff7e7e56f271a3c5550143829948a198bc6025fa1e7b888780a282526020820190565b0390a180f35b606090600319011261042957600435610f5781610947565b90602435610f6481610947565b9060443590565b3461042957610a00610f7c36610f3f565b91612be6565b346104295760203660031901126104295760043560005260066020526020600160406000200154604051908152f35b3461042957604036600319011261042957600435602435610fd181610947565b8115610ffa5781610a00926000526006602052610ff56001604060002001546136e0565b615157565b604051631fe1e13d60e11b8152600490fd5b346104295760203660031901126104295760043561102861360a565b61103181612ab1565b5061103b81612d75565b15611081576000818152601860205260408120805460ff19166001179055907ffd3328f5b1f143592b09179d213175ff381c5530dde9fadb207ecf55aa984ace8280a280f35b6024906040519063385f1afb60e11b82526004820152fd5b34610429576000366003190112610429576020604051620163778152f35b34610429576020366003190112610429576020610e04600435612d75565b34610429576040366003190112610429576004356024356110f581610947565b81158061118d575b61110b575b610a0091613871565b611113613565565b92906001600160a01b03161580159061117d575b801561116b575b61114b576007805465ffffffffffff60a01b191690559150611102565b6040516319ca5ebb60e01b815265ffffffffffff84166004820152602490fd5b504265ffffffffffff8416101561112e565b5065ffffffffffff831615611127565b506008546001600160a01b038281169116146110fd565b346104295760003660031901126104295760206040517f6bd6b5318a46e5fff572d5e4258a20774aab40cc35ac7680654b9081fcc82f808152f35b3461042957604036600319011261042957610a006004356111ff81610947565b611207613689565b602435906138a0565b3461042957610a0061122136610f3f565b906040519261122f84611c0b565b60008452613159565b3461042957602080600319360112610429576001600160401b036004358181116104295761126a903690600401610d01565b9161127361360a565b60ff601554166113f0578211610cfc5761129782611292601454611b72565b612da5565b600092601f831160011461134c57506112e982807f6741b2fc379fad678116fe3d4d4b9a1a184ab53ba36b86ad0fa66340b1ab41ad95600091611341575b508160011b916000199060031b1c19161790565b6014555b6112fc60405192839283612ef2565b0390a17f6bd5c950a8d8df17f772f5af37cb3655737899cbf903264b9795592da439661c6040518061133c81906201637760206040840193600181520152565b0390a1005b9050830135386112d5565b6014600052601f198316937fce6d7b5282bd9a3661ae061feed1dbda4e52ab073b1f9285be6e155d9c38d4ec9181905b8682106113d8575050837f6741b2fc379fad678116fe3d4d4b9a1a184ab53ba36b86ad0fa66340b1ab41ad95106113be575b5050600182811b016014556112ed565b820135600019600385901b60f8161c1916905538806113ae565b8060018495829495880135815501940192019061137c565b60405163b087bbf360e01b8152600490fd5b63ffffffff81160361042957565b346104295760408060031936011261042957600490813561143081611402565b60243561143b613924565b6114453382613ad0565b61144e82612f1a565b5480611680575082516331a9108f60e11b815263ffffffff83168582019081526020908290819083010381305afa90811561160557600091611651575b50336001600160a01b0390911603611626576114b06114a983612f30565b5460ff1690565b6114b981610e24565b8061160a57506000805160206153228339815191528161158e926114dc85612f1a565b556114fa846114f583600052600d602052604060002090565b613075565b61150384613036565b600e546115208563ffffffff16600052600f602052604060002090565b5561153a61152d85612f30565b805460ff19166001179055565b63ffffffff84169182918651903390847fb5d30d04255256acbc34ff0ce813ae8166470090721bd03779a0581cfa626c37600080a460018152602090a2611589600160ff196011541617601155565b601255565b303b15610429579051632142170760e11b815291600091839182916115b8913090339085016130b0565b038183305af18015611605576115ec575b6115d860ff1960115416601155565b6115e26000601255565b610a006001600b55565b806115f96115ff92611bf8565b80610527565b386115c9565b612f5b565b8351637c3bc50760e11b8152908190610a1a9085838901612f67565b5090516312068bd960e01b815263ffffffff9091169181019182523360208301529081906040010390fd5b611673915060203d602011611679575b61166b8183611c41565b810190612f46565b3861148b565b503d611661565b8351630d751d7960e31b815263ffffffff841681870190815260208101929092529081906040010390fd5b346104295760003660031901126104295760408051600e548082529091908260208101600e6000527fbb7b4a454dc3493923482f07822329ed19e8244eff582cc204f8554c3620c3fd926000905b8060078301106118385761174f945491818110611821575b818110611807575b8181106117ee575b8181106117d3575b8181106117b8575b81811061179d575b818110611782575b10611774575b500383611c41565b63ffffffff82511661176a82519383859485528401906106a6565b9060208301520390f35b60e01c815260200138611747565b60c083901c63ffffffff168452926001906020019301611741565b60a083901c63ffffffff168452926001906020019301611739565b608083901c63ffffffff168452926001906020019301611731565b606083901c63ffffffff168452926001906020019301611729565b82871c63ffffffff168452926001906020019301611721565b602083811c63ffffffff1685529093600191019301611719565b63ffffffff83168452926001906020019301611711565b916008919350610100600191611879875461092c63ffffffff6118628582851663ffffffff169052565b6108c460208285828901921c1663ffffffff169052565b0194019201859293916116f9565b34610429576020366003190112610429576004356118a481610947565b6118ac6135bf565b7f3377dc44241e779dd06afab5b788a35ca5f3b778836e2990bdb26a2a4b2e5ed660206118e96118db42614dce565b6118e361352c565b90613c1c565b6118f1613565565b600780546001600160d01b0319166001600160a01b0390971696871760a085901b65ffffffffffff60a01b1617905565ffffffffffff9150811661193a575b60405191168152a2005b7f8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a9605109600080a1611930565b34610429576020366003190112610429576020611982600435613584565b6040516001600160a01b039091168152f35b6040906003190112610429576004356119ac81610417565b906024356105a981610947565b34610429576119c736611994565b6119cf6135bf565b63ffffffff60e01b821690600092828452600a60205260ff6119f483604087206130f1565b541615611a4a5750818352600a602052611a1181604085206130f1565b805460ff191690556001600160a01b0316907f4713dc2526db861401ffcfcc9666e6761241d332c0d7510f6b47edf41f775d2d8380a380f35b610a1a60405192839263125deb9b60e31b845260048401613118565b346104295760203660031901126104295765ffffffffffff6004358181169182820361042957611a946135bf565b611a9d42614dce565b9281611aa761352c565b1680821115611b23575092611aef917ff1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b9462069780808210600014611b1c57505b1690613c1c565b90611afa8282614c96565b6040805165ffffffffffff92831681529290911660208301528190810161133c565b9050611ae8565b03908111611b57577ff1038c18cf84a56e432fdbfaf746924b7ea511dfe03a6506a0ceba4888788d9b92611aef9190613c1c565b612afd565b634e487b7160e01b600052600060045260246000fd5b90600182811c92168015611ba2575b6020831014611b8c57565b634e487b7160e01b600052602260045260246000fd5b91607f1691611b81565b634e487b7160e01b600052604160045260246000fd5b60a081019081106001600160401b03821117610cfc57604052565b604081019081106001600160401b03821117610cfc57604052565b6001600160401b038111610cfc57604052565b602081019081106001600160401b03821117610cfc57604052565b606081019081106001600160401b03821117610cfc57604052565b90601f801991011681019081106001600160401b03821117610cfc57604052565b90604051918260008254611c7581611b72565b90818452602094600191600181169081600014611ce55750600114611ca6575b505050611ca492500383611c41565b565b600090815285812095935091905b818310611ccd575050611ca49350820101388080611c95565b85548884018501529485019487945091830191611cb4565b92505050611ca494925060ff191682840152151560051b820101388080611c95565b34610429576000806003193601126106655760405181601454611d2981611b72565b908184526020926001916001811690816000146106435750600114611d585761048a856105fd81890382611c41565b929450601483528483205b828410611d80575050508161048a936105fd9282010193386105ed565b8054858501870152928501928101611d63565b908160a09103126104295790565b34610429576040366003190112610429576024356001600160401b03811161042957611dd4610a00913690600401611d93565b611ddc61360a565b600435613ebe565b3461042957602036600319011261042957600435611e0181610947565b6001600160a01b03168015611e285760005260036020526020604060002054604051908152f35b6040516322718ad960e21b815260006004820152602490fd5b346104295760203660031901126104295763ffffffff600435611e6381611402565b16600052600c6020526020604060002054604051908152f35b9181601f84011215610429578235916001600160401b038311610429576020808501948460051b01011161042957565b3461042957604036600319011261042957600435611ec981610947565b6024356001600160401b03811161042957611ee8903690600401611e7c565b9190611ef2613689565b60005b838110611efe57005b80611f16611f0f6001938786613108565b35856138a0565b01611ef5565b34610429576000366003190112610429576008546040516001600160a01b039091168152602090f35b34610429576020366003190112610429576004356000526018602052602060ff604060002054166040519015158152f35b3461042957606036600319011261042957600435611f9381610947565b604435906024356001600160401b03831161042957611fcb81611fbd610a00953690600401611d93565b93611fc6613689565b6138a0565b613ebe565b3461042957604036600319011261042957602060ff612008602435611ff481610947565b6004356000526006845260406000206130f1565b54166040519015158152f35b346104295760403660031901126104295760043561203181611402565b60243560048110156104295763f0cd76fb60e01b6000819052600a6020529160ff61207c337f4455bb2949136e9bf613743e31a75dd719479189dc1cc280856e2b7c4fbd0a206130f1565b54161561208d57610a009250614068565b60405163635440b160e11b815260048101849052336024820152604490fd5b34610429576000806003193601126106655760405181600190600154916120d283611b72565b9182855260209360018116908160001461064357506001146120fe5761048a856105fd81890382611c41565b929450600183528483205b828410612126575050508161048a936105fd9282010193386105ed565b8054858501870152928501928101612109565b346104295760203660031901126104295760043561215681611402565b61215e613924565b61216781612f1a565b5490811561229057612179338361413b565b6121856114a982612f30565b61218e81610e24565b600181036122735750600091826121a483612f1a565b556121af8282614281565b6121b882614306565b6121ce6121c483612f30565b805460ff19169055565b60008051602061532283398151915263ffffffff831691604051903390847fdcfd0c5a905809801119c6e6ac724b029d74cbe8b1265e5a5af5dab3feee17f78880a460008152602090a281303b1561066557604051632142170760e11b81529182908190612241903330600485016130b0565b038183305af1801561160557612260575b5061225d6001600b55565b80f35b806115f961226d92611bf8565b38612252565b604051637d6bc46b60e11b8152918291610a1a916004840161313c565b60405163418c05d760e11b815263ffffffff919091166004820152602490fd5b3461042957600080600319360112610665576008548060d01c918215158061230a575b15612301575060a01c65ffffffffffff165b6040805165ffffffffffff928316815292909116602083015290f35b915050806122e5565b50428310156122d3565b3461042957600036600319011261042957602060405160008152f35b8015150361042957565b346104295760403660031901126104295760043561235781610947565b60243561236381612330565b6001600160a01b0382169182156123ca5761238b9033600052600560205260406000206130f1565b9015159060ff1981541660ff83161790556040519081527f17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c3160203392a3005b604051630b61174360e31b815260048101849052602490fd5b34610429576000366003190112610429576020601354604051908152f35b6040519060c082018281106001600160401b03821117610cfc57604052565b60405190611ca482611bdd565b6001600160401b038111610cfc57601f01601f191660200190565b9291926124548261242d565b916124626040519384611c41565b829481845281830111610429578281602093846000960137010152565b346104295760803660031901126104295760043561249c81610947565b6024356124a881610947565b606435916001600160401b0383116104295736602384011215610429576124dc610a00933690602481600401359101612448565b9160443591613159565b346104295760203660031901126104295761048a6125056004356132ca565b604051918291602083526020830190610573565b34610429576020366003190112610429576004356000526017602052602060ff604060002054166040519015158152f35b346104295760203660031901126104295761048a612505600435613422565b3461042957600036600319011261042957602061258461352c565b65ffffffffffff60405191168152f35b34610429576000366003190112610429576125ad613565565b506001600160a01b03908116330361262a5765ffffffffffff6125ce613565565b90911680158015612620575b61260857506125ef6125f59260085416614d5b565b50614d2a565b50600780546001600160d01b0319169055005b602490604051906319ca5ebb60e01b82526004820152fd5b50428110156125da565b604051636116401160e11b8152336004820152602490fd5b3461042957600036600319011261042957604065ffffffffffff612664613565565b83516001600160a01b0390921682529091166020820152f35b34610429576000806003193601126106655761269761360a565b600160ff1960155416176015557feef043febddf4e1d1cf1f72ff1407b84e036e805aa0934418cb82095da8d71648180a180f35b34610429576000366003190112610429576040517f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03168152602090f35b346104295760003660031901126104295760206040517f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a68152f35b346104295760403660031901126104295760043560243561276b81610947565b8115610ffa5781610a0092600052600660205261278f6001604060002001546136e0565b614d90565b3461042957600080600319360112610665576127ae6135bf565b65ffffffffffff6127bd613565565b90508160d01b60075416600755166127d25780f35b7f8886ebfc4259abdbc16601dd8fb5678e54878f47b3c34836cfc51154a96051098180a180f35b34610429576040366003190112610429576001600160401b036004358181116104295761282a903690600401611e7c565b9160243590811161042957612843903690600401611e7c565b9261284c61360a565b8381036128a35760005b81811061285f57005b61286a818386613108565b35908581101561289e578060051b840135609e19853603018112156104295760019261289891860190613ebe565b01612856565b612fbc565b6040516001621398b960e31b03198152600490fd5b346104295760203660031901126104295761048a6125056004356128db81612ab1565b5061493b565b919060208301926128f182610e24565b52565b346104295760203660031901126104295763ffffffff60043561291681611402565b166000526010602052602060ff6040600020541660405190610e5e81610e24565b3461042957604036600319011261042957602060ff61200860043561295b81610947565b6024359061296882610947565b6001600160a01b0316600090815260058552604090206130f1565b346104295761299136611994565b9061299a6135bf565b6001600160a01b038216918215612a7c576129ce610dd46114a98463ffffffff60e01b166000526009602052604060002090565b612a5a576129df610dd48383614ff6565b612a3d5761152d612a0c91612a078463ffffffff60e01b16600052600a602052604060002090565b6130f1565b6001600160e01b0319167f5f696a96225b3473fae034665456d136492127698c991a5f1172f17bedd4124d600080a3005b6040516369d68c7360e01b8152918291610a1a9160048401613118565b604051631c3b5ba360e31b81526001600160e01b031983166004820152602490fd5b604051630de75ebb60e41b8152600490fd5b3461042957600036600319011261042957602060ff601554166040519015158152f35b90612abb826136f9565b91612ac583610e24565b8215612ace5750565b602490604051906353abab0f60e01b82526004820152fd5b818110612af1575050565b60008155600101612ae6565b634e487b7160e01b600052601160045260246000fd5b600281901b91906001600160fe1b03811603611b5757565b90600682029180830460061490151715611b5757565b612b4b8154611b72565b9081612b55575050565b81601f60009311600114612b67575055565b908083918252612b86601f60208420940160051c840160018501612ae6565b5555565b8054906000815581612b9a575050565b6001906001600160ff1b0383168303611b575760005260206000209160011b8201915b828110612bc957505050565b80612bd5600292612b41565b612be0838201612b41565b01612bbd565b90916001600160a01b03808416928315612d5c5782600094818652600260205260409684888820541696879133151580612cbd575b5090612c6c7fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef9284612c9e575b612c51816130d7565b600181540190556109e1876000526002602052604060002090565b80a41692838303612c7d5750505050565b6064945051926364283d7b60e01b8452600484015260248301526044820152fd5b612ca787614c4d565b612cb0856130d7565b8054600019019055612c48565b91939450915080612d18575b15612cd957859291879138612c1b565b878688612cf9579051637e27328960e01b81526004810191909152602490fd5b905163177e802f60e01b81523360048201526024810191909152604490fd5b503387148015612d3e575b80612cc9575085825260046020523385898420541614612cc9565b50868252600560205260ff612d55338a85206130f1565b5416612d23565b604051633250574960e11b815260006004820152602490fd5b6000908152600260205260409020546001600160a01b0316151590565b60405190612d9f82611c0b565b60008252565b90601f8211612db2575050565b611ca49160146000526020600020906020601f840160051c83019310612de0575b601f0160051c0190612ae6565b9091508190612dd3565b9190601f8111612df957505050565b611ca4926000526020600020906020601f840160051c83019310612de057601f0160051c0190612ae6565b9092916001600160401b038111610cfc57612e4981612e438454611b72565b84612dea565b6000601f8211600114612e8a578190612e7b939495600092612e7f575b50508160011b916000199060031b1c19161790565b9055565b013590503880612e66565b601f19821694612e9f84600052602060002090565b91805b878110612eda575083600195969710612ec0575b505050811b019055565b0135600019600384901b60f8161c19169055388080612eb6565b90926020600181928686013581550194019101612ea2565b90918060409360208452816020850152848401376000828201840152601f01601f1916010190565b63ffffffff16600052600c602052604060002090565b63ffffffff166000526010602052604060002090565b9081602091031261042957516105a981610947565b6040513d6000823e3d90fd5b604090600192949363ffffffff6060830196168252612f8581610e24565b60208201520152565b60409194939263ffffffff6060830196168252612faa81610e24565b6020820152612fb883610e24565b0152565b634e487b7160e01b600052603260045260246000fd5b90600e5482101561289e57600e600052600382901c7fbb7b4a454dc3493923482f07822329ed19e8244eff582cc204f8554c3620c3fd019160021b601c1690565b919091805483101561289e57600052601c60206000208360031c019260021b1690565b600e5490600160401b821015610cfc57613059826001611ca49401600e55612fd2565b90919063ffffffff8084549260031b9316831b921b1916179055565b80549190600160401b831015610cfc5782613059916001611ca495018155613013565b906130a281610e24565b60ff80198354169116179055565b6001600160a01b0391821681529116602082015263ffffffff909116604082015260600190565b6001600160a01b0316600090815260036020526040902090565b9060018060a01b0316600052602052604060002090565b919081101561289e5760051b0190565b6001600160e01b031990911681526001600160a01b03909116602082015260400190565b6020909392919363ffffffff6040820195168152612fb883610e24565b91929092613168818585612be6565b833b613175575b50505050565b61319a916020916040519384928392630a85bd0160e11b9788855233600486016143e0565b038160006001600160a01b0388165af16000918161322e575b506131f257826131c1614411565b80519190826131eb57604051633250574960e11b81526001600160a01b0383166004820152602490fd5b9050602001fd5b6001600160e01b0319160361320b57503880808061316f565b604051633250574960e11b81526001600160a01b03919091166004820152602490fd5b61325191925060203d602011613258575b6132498183611c41565b8101906143cb565b90386131b3565b503d61323f565b906132698261242d565b6132766040519182611c41565b8281528092613287601f199161242d565b0190602036910137565b91908203918211611b5757565b90815181101561289e570160200190565b9060028201809211611b5757565b91908201809211611b5757565b906132d482612ab1565b916132de83610e24565b60019280840361338e57506132f860ff60025b1691614441565b9261330e6133058361325f565b92855190613291565b60005b8181106133795750819293946000925b61332d575b5050505090565b805183101561337457838361335461334683968561329e565b516001600160f81b03191690565b61336c61336183876132bd565b9160001a918961329e565b530192613321565b613326565b80603061338785938761329e565b5301613311565b8061339a600292610e24565b036133ab576132f860ff60036132f1565b6132f860ff60056132f1565b906133ca60209282815194859201610550565b0190565b90611ca4603d60405180947f646174613a6170706c69636174696f6e2f6a736f6e3b6261736536342c00000060208301526134128151809260208686019101610550565b810103601d810185520183611c41565b61342b81613584565b50600081815260206017815260ff6040832054161580613519575b61346557505061346061345b6105a99261493b565b614b66565b6133ce565b9091613470906132ca565b90604051928391816014549061348582611b72565b916001908181169081156134f857506001146134bb575b505050506134ad906105a9936133b7565b03601f198101835282611c41565b9091929350601482528382205b8383106134e257505050820101826134ad6105a93861349c565b80548884018601528795509184019181016134c8565b60ff191687860152505050801515028301019050826134ad6105a93861349c565b50613525601454611b72565b1515613446565b6008548060d01c801515908161355b575b50156135515760a01c65ffffffffffff1690565b5060075460d01c90565b905042113861353d565b6007546001600160a01b0381169160a09190911c65ffffffffffff1690565b6000818152600260205260409020546001600160a01b03169081156135a7575090565b60249060405190637e27328960e01b82526004820152fd5b60008052600660205260ff6135e2336000805160206153428339815191526130f1565b5416156135eb57565b60405163e2517d3f60e01b815233600482015260006024820152604490fd5b7f6bd6b5318a46e5fff572d5e4258a20774aab40cc35ac7680654b9081fcc82f806000819052600660205260ff613661337f767ec93f3018d5f6f9ad61a90116e6e164567b9a2d018a8d39fdbafd97069ec46130f1565b54161561366b5750565b6044906040519063e2517d3f60e01b82523360048301526024820152fd5b7f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a66000819052600660205260ff613661337f3195c024b2ddd6d9b8f6c836aa52f67fe69376c8903d009b80229b3ce4425f516130f1565b80600052600660205260ff6136613360406000206130f1565b600181101580613759575b61375357606481101580613747575b613741576127108110159081613733575b5061372e57600090565b600390565b6201869f9150111538613724565b50600290565b506103e7811115613713565b50600190565b506063811115613704565b61376d81612ab1565b5061377781612d75565b156110815760ff601554166113f05780600052601860205260ff6040600020541661379f5750565b60249060405190630c823b0160e31b82526004820152fd5b6000828152600260205260409020546001600160a01b039081169291906137fb9084613839575b82169182613824575b6109e1846000526002602052604060002090565b827fddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef600080a490565b61382d816130d7565b600181540190556137e7565b61384d846000526004602052604060002090565b80546001600160a01b0319169055613864856130d7565b80546000190190556137de565b90336001600160a01b0382160361388e5761388b91614d90565b50565b60405163334bd91960e11b8152600490fd5b6138a982612ab1565b506000828152600260205260409020546001600160a01b039290831661390c5782821615612d5c576138da916137b7565b166138f357611ca46138ee60135460010190565b601355565b6040516339e3563760e11b815260006004820152602490fd5b602490604051906331e6b83f60e01b82526004820152fd5b6002600b5414613935576002600b55565b604051633ee5aeb560e01b8152600490fd5b51906001600160401b038216820361042957565b81601f820112156104295780516139718161242d565b9261397f6040519485611c41565b81845260208284010111610429576105a99160208085019101610550565b5190600382101561042957565b5190611ca482611402565b6020818303126104295780516001600160401b039182821161042957019160c083820312610429576139e5612401565b926139ef81613947565b845260208101518381116104295782613a0991830161395b565b6020850152613a1a6040820161399d565b6040850152606081015192831161042957613a3c60a092613a5194830161395b565b606085015260808101516080850152016139aa565b60a082015290565b60031115610e2e57565b908152604081019291906003821015610e2e5760200152565b9081602091031261042957516105a981612330565b9081527fe96936c5a4ccb559e93af90724d9deaac580b12f4b2c2a3e3f7e64e7abf7393060208201526001600160a01b03909116604082015260600190565b604051631e31f22d60e21b8152600481018290526001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001690600081602481855afa801561160557604091600091613bf9575b500160018151613b3881613a59565b613b4181613a59565b03613bd057506020604051809263852e86ab60e01b82528180613b68888860048401613a91565b03915afa90811561160557600091613ba1575b5015613b85575050565b610a1a60405192839263387751e760e11b845260048401613a91565b613bc3915060203d602011613bc9575b613bbb8183611c41565b810190613a7c565b38613b7b565b503d613bb1565b90505190613bdd82613a59565b610a1a604051928392630cb72fc560e01b845260048401613a63565b613c1691503d806000833e613c0e8183611c41565b8101906139b5565b38613b29565b91909165ffffffffffff80809416911601918211611b5757565b903590601e198136030182121561042957018035906001600160401b0382116104295760200191813603831361042957565b903590601e198136030182121561042957018035906001600160401b03821161042957602001918160051b3603831361042957565b919081101561289e5760051b81013590603e1981360301821215610429570190565b805482101561289e5760005260206000209060011b0190600090565b91909182516001600160401b038111610cfc57613cfc81612e438454611b72565b602080601f8311600114613d3a57508190612e7b939495600092613d2f5750508160011b916000199060031b1c19161790565b015190503880612e66565b90601f19831695613d5085600052602060002090565b926000905b888210613d8c57505083600195969710613d7357505050811b019055565b015160001960f88460031b161c19169055388080612eb6565b80600185968294968601518155019501930190613d55565b91908254600160401b811015610cfc57613dc690600194600182018155613cbf565b919091613eb9578051938451906001600160401b038211610cfc57613df582613def8654611b72565b86612dea565b60208091601f8411600114613e3e57505091613e3282602093600195611ca49899600092613d2f5750508160011b916000199060031b1c19161790565b84555b01519101613cdb565b96601f92919219841697613e5787600052602060002090565b936000915b8a8310613ea2575050509260019492859260209583611ca49a9b10613e89575b505050811b018455613e35565b015160001960f88460031b161c19169055388080613e7c565b838501518655948501949381019391810191613e5c565b611b5c565b90613ec882613764565b613f12613edf836000526016602052604060002090565b613ef3613eec8480613c36565b9083612e24565b6004602091613f056020860186613c36565b6001959160018401612e24565b613f2c613f226040870187613c36565b9060028401612e24565b613f46613f3c6060870187613c36565b9060038401612e24565b0190613f5182612b8a565b6000835b613fd5575b5050505050613fd081613f9b61152d7ff8e1a15aba9398e019f0b49df1a4fde98ee17ae345cb5f6b5e2c27f5033e8ce7946000526017602052604060002090565b604051918183927f043282acb0221e6f17ff7e7e56f271a3c5550143829948a198bc6025fa1e7b88600080a282526020820190565b0390a1565b60808501613fe38187613c68565b9050821015614062578493929184916140599061404f8961404661403361402a8761401661402261401c83838b8a613c68565b90613c9d565b80613c36565b989096613c68565b89810190613c36565b91909261403e612420565b953691612448565b84523691612448565b8582015285613da4565b01909192613f55565b50613f5a565b61407182610e24565b811561411b5761408081612f1a565b5415612290576140926114a982612f30565b61409f610dd48483614e00565b6140fd5782906140ae82610e24565b6140b781610e24565b146140f95763ffffffff816140e3846140de60008051602061532283398151915295612f30565b613098565b6140f46040519283921694826128e1565b0390a2565b5050565b604051637c3bc50760e11b8152928392610a1a929060048501612f8e565b604051637b27775160e01b815263ffffffff919091166004820152602490fd5b60405163852e86ab60e01b8152600481018290527f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc60248201526001600160a01b038381166044830152602090829060649082907f0000000000000000000000000000000000000000000000000000000000000000165afa9081156116055760009161421d575b50156141cc575050565b60405163387751e760e11b815260048101919091527f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc60248201526001600160a01b03919091166044820152606490fd5b614236915060203d602011613bc957613bbb8183611c41565b386141c2565b8054801561426b5760001901906142686142568383613013565b63ffffffff82549160031b1b19169055565b55565b634e487b7160e01b600052603160045260246000fd5b600052600d602052604060002080549060005b8281106142a15750505050565b6142ab8183613013565b63ffffffff9154908260039281891692841b1c16146142ce575050600101614294565b90945091926000198101908111611b5757611ca494614301936142f46130599387613013565b9054911b1c169184613013565b61423c565b63ffffffff90818116600052600f60205260406000205480156143c6576000199281840190828211611b5757600e54858101908111611b5757808303614382575b50505050600e5490811561426b57600092614268920161436961425682612fd2565b600e5563ffffffff16600052600f602052604060002090565b6143bc92613059926143966143a693612fd2565b90549060031b1c16928391612fd2565b63ffffffff16600052600f602052604060002090565b5538808080614347565b505050565b9081602091031261042957516105a981610417565b6001600160a01b0391821681529116602082015260408101919091526080606082018190526105a992910190610573565b3d1561443c573d906144228261242d565b916144306040519384611c41565b82523d6000602084013e565b606090565b6000908072184f03e93ff9f4daa797ed6e38ed64bf6a1f0160401b8082101561456c575b506d04ee2d6d415b85acef81000000008083101561455d575b50662386f26fc100008083101561454e575b506305f5e1008083101561453f575b5061271080831015614530575b506064821015614520575b600a80921015614516575b6001908160216144d46001870161325f565b95860101905b6144e5575050505090565b600019019083906f181899199a1a9b1b9c1cb0b131b232b360811b8282061a835304918215613374579190826144da565b91600101916144c2565b91906064600291049101916144b7565b600491939204910191386144ac565b6008919392049101913861449f565b60109193920491019138614490565b6020919392049101913861447e565b604093508104915038614465565b90611ca46033604051809472021b63ab290283937bb34b232b91021b7b2329606d1b60208301526145b48151809260208686019101610550565b8101036013810185520183611c41565b604051906145d182611c26565b602582526437b1b7b61760d91b6040837f412050726f766964657220436f6465206f662074686520436c75652050726f7460208201520152565b603b611ca491939293604051948591683d913730b6b2911d1160b91b6020840152614640815180926020602987019101610550565b8201701116113232b9b1b934b83a34b7b7111d1160791b6029820152614670825180936020603a85019101610550565b01601160f91b603a82015203601b810185520183611c41565b602b611ca49193929360405194816146ab879351809260208087019101610550565b820169161134b6b0b3b2911d1160b11b60208201526146d4825180936020602a85019101610550565b01601160f91b602a82015203600b810185520183611c41565b6029611ca491939293604051948161470f879351809260208087019101610550565b82016716113ab936111d1160c11b6020820152614736825180936020602885019101610550565b01601160f91b6028820152036009810185520183611c41565b6040519061475c82611bdd565b60018252602160f91b6020830152565b6040519061477982611bdd565b60018252604160f81b6020830152565b6040519061479682611bdd565b60018252605360f81b6020830152565b604e90611ca492949360405195826147c8889451809260208088019101610550565b830177161130ba3a3934b13aba32b9911d3d9133b930b232911d1160411b60208201526147ff825180936020603885019101610550565b016a1116113234b3b4ba39911d60a91b6038820152614828825180936020604385019101610550565b016a2c22747261697473223a5b60a81b604382015203602e810185520183611c41565b90611ca4602160405184614869829651809260208086019101610550565b8101600b60fa1b6020820152036001810185520183611c41565b602790611ca492949360405195826148a5889451809260208088019101610550565b8301612d9160f11b60208201526148c6825180936020602285019101610550565b016211161160e91b60228201526148e7825180936020602585019101610550565b0161225d60f01b6025820152036007810185520183611c41565b90611ca460236040518461491f829651809260208086019101610550565b8101625d7d7d60e81b6020820152036003810185520183611c41565b9061494582612ab1565b6004614a0c614967614956866132ca565b956000526016602052604060002090565b926149728454611b72565b15614afb5761498861498385611c62565b614e8d565b956149b46001976001870161499d8154611b72565b15614aef576149836149ae91611c62565b9061460b565b91600286016149c38154611b72565b614ad1575b50600386016149d78154611b72565b614ab3575b506149e681610e24565b60018103614a7d5750614a066149fa614789565b91979596975b51614441565b916147a6565b920180546000915b818310614a2857505050506105a990614901565b909192614a62819695614a3b8685613cbf565b5086614a6d575b614a5c61498385614a5561498385611c62565b9301611c62565b91614883565b949593019190614a14565b90614a779061484b565b90614a42565b80614a89600292610e24565b03614aa357614a06614a9961476c565b9197959697614a00565b614a06614aae61474f565b614a99565b92614ac4614983614aca9395611c62565b906146ed565b91386149dc565b92614ae2614983614ae89395611c62565b90614689565b91386149c8565b506149ae6149836145c4565b6149886149838761457a565b60405190614b1482611c26565b604082527f6768696a6b6c6d6e6f707172737475767778797a303132333435363738392b2f6040837f4142434445464748494a4b4c4d4e4f505152535455565758595a61626364656660208201520152565b805115614c4457614b75614b07565b614b99614b94614b8f614b8885516132af565b6003900490565b612b13565b61325f565b91602083019181825183016020810191825193600084525b828210614bf25750505052516003900660018114614bdf57600214614bd4575090565b603d90600019015390565b50603d9081600019820153600119015390565b9091956004906003809401938451600190603f9082828260121c16880101518553828282600c1c16880101518386015382828260061c1688010151600286015316850101519082015301959190614bb1565b506105a9612d92565b614c61906000526004602052604060002090565b80546001600160a01b0319169055565b600780546001600160d01b031660d09290921b6001600160d01b031916919091179055565b906008548060d01c80614cdd575b5050600880546001600160a01b031660a09390931b65ffffffffffff60a01b169290921760d09190911b6001600160d01b031916179055565b421115614cff5765ffffffffffff614cf89160a01c16614c71565b3880614ca4565b507f2b1fa2edafe6f7b9e97c1a9e0c3660e645beb2dcaa2d45bdbf9beaf5472e1ec5600080a1614cf8565b6008546001600160a01b039190828116610ffa576001600160a01b031916918116919091176008556105a9906150d3565b6008546105a991906001600160a01b0380831690821614614d7d575b506151d2565b6001600160a01b03191660085538614d77565b906105a991801580614db7575b1561524f57600880546001600160a01b031916905561524f565b506008546001600160a01b03838116911614614d9d565b65ffffffffffff90818111614de1571690565b604490604051906306dfcc6560e41b8252603060048301526024820152fd5b614e0982610e24565b614e1281610e24565b818114614e7757614e2281610e24565b60018114614e515780614e36600292610e24565b14614e415750600090565b80614e4d600392610e24565b1490565b50614e5b81610e24565b60028114908115614e6a575090565b60039150614e4d81610e24565b5050600190565b6000198114611b575760010190565b90614e9b614b948351612b2b565b600092835b8151851015614fef57614eb6613346868461329e565b946001600160f81b03198616601160f91b8114908115614fe1575b5015614f105781605c614eef614ee8600195614e7e565b928761329e565b53614f07614efc82614e7e565b9760001a918661329e565b535b0193614ea0565b8560f81c9560208710600014614fd057605c614f35614f2e85614e7e565b948761329e565b536075614f44614f2e85614e7e565b53614f5d614f5184614e7e565b9360309182918861329e565b53614f6a614f2e85614e7e565b5360fc1c6010968782101561289e576f181899199a1a9b1b9c1cb0b131b232b360811b93600f9190614fa886614f9f83614e7e565b951a918961329e565b53169687101561289e57614fca600193614fc183614e7e565b981a918661329e565b53614f09565b9550600191614fca614efc82614e7e565b601760fa1b14905038614ed1565b8252509150565b906040519160208084018160006301ffc9a760e01b968784528760248201526024815261502281611c26565b51617530938685fa943d60005190876150c8575b50866150be575b508561505b575b5050508261505157505090565b6105a992506152c2565b83955090600091839460405185810192835263ffffffff60e01b60248201526024815261508781611c26565b5192fa60005190913d836150b3575b5050816150a9575b501591388080615044565b905015153861509e565b101591503880615096565b151595503861503d565b841115965038615036565b6000808052600660205260ff6150f7836000805160206153428339815191526130f1565b541661515257808052600660205261511282604083206130f1565b805460ff1916600117905533916001600160a01b0316907f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d8180a4600190565b905090565b600090808252600660205260ff61517184604085206130f1565b54166151cc57808252600660205261518c83604084206130f1565b805460ff1916600117905533926001600160a01b0316917f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d9080a4600190565b50905090565b6000808052600660205260ff6151f6836000805160206153428339815191526130f1565b54161561515257808052600660205261521282604083206130f1565b805460ff1916905533916001600160a01b0316907ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b8180a4600190565b600090808252600660205260ff61526984604085206130f1565b5416156151cc57808252600660205261528583604084206130f1565b805460ff1916905533926001600160a01b0316917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9080a4600190565b600090602092604051848101916301ffc9a760e01b835263ffffffff60e01b166024820152602481526152f481611c26565b5191617530fa6000513d82615315575b508161530e575090565b9050151590565b6020111591503861530456fe0632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057a54cdd369e4e8a8515e52ca72ec816c2101831ad1f18bf44102ed171459c9b4f8a2646970667358221220f4e18be64328dc655761258180d806da8feb290a93921dc0fb2351abdf48be3c64736f6c634300081800332f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e563b10e2d527612073b26eecdfd717e6a320cf44b4afac2b0732d9fcbe2b7fa0cf6",
}

// ClueCodeABI is the input ABI used to generate the binding from.
// Deprecated: Use ClueCodeMetaData.ABI instead.
var ClueCodeABI = ClueCodeMetaData.ABI

// ClueCodeBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ClueCodeMetaData.Bin instead.
var ClueCodeBin = ClueCodeMetaData.Bin

// DeployClueCode deploys a new Ethereum contract, binding an instance of ClueCode to it.
func DeployClueCode(auth *bind.TransactOpts, backend bind.ContractBackend, entities_ common.Address, admin common.Address, adminDelay *big.Int, minter common.Address, initialURI string) (common.Address, *types.Transaction, *ClueCode, error) {
	parsed, err := ClueCodeMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ClueCodeBin), backend, entities_, admin, adminDelay, minter, initialURI)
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

// AllVaultCodes is a free data retrieval call binding the contract method 0x5fdbccc9.
//
// Solidity: function allVaultCodes() view returns(uint32[] codes, uint32 total)
func (_ClueCode *ClueCodeCaller) AllVaultCodes(opts *bind.CallOpts) (struct {
	Codes []uint32
	Total uint32
}, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "allVaultCodes")

	outstruct := new(struct {
		Codes []uint32
		Total uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Codes = *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)
	outstruct.Total = *abi.ConvertType(out[1], new(uint32)).(*uint32)

	return *outstruct, err

}

// AllVaultCodes is a free data retrieval call binding the contract method 0x5fdbccc9.
//
// Solidity: function allVaultCodes() view returns(uint32[] codes, uint32 total)
func (_ClueCode *ClueCodeSession) AllVaultCodes() (struct {
	Codes []uint32
	Total uint32
}, error) {
	return _ClueCode.Contract.AllVaultCodes(&_ClueCode.CallOpts)
}

// AllVaultCodes is a free data retrieval call binding the contract method 0x5fdbccc9.
//
// Solidity: function allVaultCodes() view returns(uint32[] codes, uint32 total)
func (_ClueCode *ClueCodeCallerSession) AllVaultCodes() (struct {
	Codes []uint32
	Total uint32
}, error) {
	return _ClueCode.Contract.AllVaultCodes(&_ClueCode.CallOpts)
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

// ClueEntities is a free data retrieval call binding the contract method 0xd3a83638.
//
// Solidity: function clueEntities() view returns(address)
func (_ClueCode *ClueCodeCaller) ClueEntities(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "clueEntities")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ClueEntities is a free data retrieval call binding the contract method 0xd3a83638.
//
// Solidity: function clueEntities() view returns(address)
func (_ClueCode *ClueCodeSession) ClueEntities() (common.Address, error) {
	return _ClueCode.Contract.ClueEntities(&_ClueCode.CallOpts)
}

// ClueEntities is a free data retrieval call binding the contract method 0xd3a83638.
//
// Solidity: function clueEntities() view returns(address)
func (_ClueCode *ClueCodeCallerSession) ClueEntities() (common.Address, error) {
	return _ClueCode.Contract.ClueEntities(&_ClueCode.CallOpts)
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
// Solidity: function onERC721Received(address , address , uint256 tokenId, bytes ) view returns(bytes4)
func (_ClueCode *ClueCodeCaller) OnERC721Received(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, tokenId *big.Int, arg3 []byte) ([4]byte, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "onERC721Received", arg0, arg1, tokenId, arg3)

	if err != nil {
		return *new([4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)

	return out0, err

}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 tokenId, bytes ) view returns(bytes4)
func (_ClueCode *ClueCodeSession) OnERC721Received(arg0 common.Address, arg1 common.Address, tokenId *big.Int, arg3 []byte) ([4]byte, error) {
	return _ClueCode.Contract.OnERC721Received(&_ClueCode.CallOpts, arg0, arg1, tokenId, arg3)
}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 tokenId, bytes ) view returns(bytes4)
func (_ClueCode *ClueCodeCallerSession) OnERC721Received(arg0 common.Address, arg1 common.Address, tokenId *big.Int, arg3 []byte) ([4]byte, error) {
	return _ClueCode.Contract.OnERC721Received(&_ClueCode.CallOpts, arg0, arg1, tokenId, arg3)
}

// OrganisationVaultCodes is a free data retrieval call binding the contract method 0x08eebbaa.
//
// Solidity: function organisationVaultCodes(uint256 orgId) view returns(uint32[])
func (_ClueCode *ClueCodeCaller) OrganisationVaultCodes(opts *bind.CallOpts, orgId *big.Int) ([]uint32, error) {
	var out []interface{}
	err := _ClueCode.contract.Call(opts, &out, "organisationVaultCodes", orgId)

	if err != nil {
		return *new([]uint32), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)

	return out0, err

}

// OrganisationVaultCodes is a free data retrieval call binding the contract method 0x08eebbaa.
//
// Solidity: function organisationVaultCodes(uint256 orgId) view returns(uint32[])
func (_ClueCode *ClueCodeSession) OrganisationVaultCodes(orgId *big.Int) ([]uint32, error) {
	return _ClueCode.Contract.OrganisationVaultCodes(&_ClueCode.CallOpts, orgId)
}

// OrganisationVaultCodes is a free data retrieval call binding the contract method 0x08eebbaa.
//
// Solidity: function organisationVaultCodes(uint256 orgId) view returns(uint32[])
func (_ClueCode *ClueCodeCallerSession) OrganisationVaultCodes(orgId *big.Int) ([]uint32, error) {
	return _ClueCode.Contract.OrganisationVaultCodes(&_ClueCode.CallOpts, orgId)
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

// ReleaseVaultCode is a paid mutator transaction binding the contract method 0x97e06ffe.
//
// Solidity: function releaseVaultCode(uint32 code) returns()
func (_ClueCode *ClueCodeTransactor) ReleaseVaultCode(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "releaseVaultCode", code)
}

// ReleaseVaultCode is a paid mutator transaction binding the contract method 0x97e06ffe.
//
// Solidity: function releaseVaultCode(uint32 code) returns()
func (_ClueCode *ClueCodeSession) ReleaseVaultCode(code uint32) (*types.Transaction, error) {
	return _ClueCode.Contract.ReleaseVaultCode(&_ClueCode.TransactOpts, code)
}

// ReleaseVaultCode is a paid mutator transaction binding the contract method 0x97e06ffe.
//
// Solidity: function releaseVaultCode(uint32 code) returns()
func (_ClueCode *ClueCodeTransactorSession) ReleaseVaultCode(code uint32) (*types.Transaction, error) {
	return _ClueCode.Contract.ReleaseVaultCode(&_ClueCode.TransactOpts, code)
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

// RevokeConstrictRole is a paid mutator transaction binding the contract method 0x63d03975.
//
// Solidity: function revokeConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueCode *ClueCodeTransactor) RevokeConstrictRole(opts *bind.TransactOpts, interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.contract.Transact(opts, "revokeConstrictRole", interfaceId, account)
}

// RevokeConstrictRole is a paid mutator transaction binding the contract method 0x63d03975.
//
// Solidity: function revokeConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueCode *ClueCodeSession) RevokeConstrictRole(interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.RevokeConstrictRole(&_ClueCode.TransactOpts, interfaceId, account)
}

// RevokeConstrictRole is a paid mutator transaction binding the contract method 0x63d03975.
//
// Solidity: function revokeConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueCode *ClueCodeTransactorSession) RevokeConstrictRole(interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueCode.Contract.RevokeConstrictRole(&_ClueCode.TransactOpts, interfaceId, account)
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

// ClueCodeConstrictRevokedIterator is returned from FilterConstrictRevoked and is used to iterate over the raw logs and unpacked data for ConstrictRevoked events raised by the ClueCode contract.
type ClueCodeConstrictRevokedIterator struct {
	Event *ClueCodeConstrictRevoked // Event containing the contract specifics and raw log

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
func (it *ClueCodeConstrictRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueCodeConstrictRevoked)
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
		it.Event = new(ClueCodeConstrictRevoked)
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
func (it *ClueCodeConstrictRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueCodeConstrictRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueCodeConstrictRevoked represents a ConstrictRevoked event raised by the ClueCode contract.
type ClueCodeConstrictRevoked struct {
	InterfaceId [4]byte
	Account     common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterConstrictRevoked is a free log retrieval operation binding the contract event 0x4713dc2526db861401ffcfcc9666e6761241d332c0d7510f6b47edf41f775d2d.
//
// Solidity: event ConstrictRevoked(bytes4 indexed interfaceId, address indexed account)
func (_ClueCode *ClueCodeFilterer) FilterConstrictRevoked(opts *bind.FilterOpts, interfaceId [][4]byte, account []common.Address) (*ClueCodeConstrictRevokedIterator, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueCode.contract.FilterLogs(opts, "ConstrictRevoked", interfaceIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &ClueCodeConstrictRevokedIterator{contract: _ClueCode.contract, event: "ConstrictRevoked", logs: logs, sub: sub}, nil
}

// WatchConstrictRevoked is a free log subscription operation binding the contract event 0x4713dc2526db861401ffcfcc9666e6761241d332c0d7510f6b47edf41f775d2d.
//
// Solidity: event ConstrictRevoked(bytes4 indexed interfaceId, address indexed account)
func (_ClueCode *ClueCodeFilterer) WatchConstrictRevoked(opts *bind.WatchOpts, sink chan<- *ClueCodeConstrictRevoked, interfaceId [][4]byte, account []common.Address) (event.Subscription, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueCode.contract.WatchLogs(opts, "ConstrictRevoked", interfaceIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueCodeConstrictRevoked)
				if err := _ClueCode.contract.UnpackLog(event, "ConstrictRevoked", log); err != nil {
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

// ParseConstrictRevoked is a log parse operation binding the contract event 0x4713dc2526db861401ffcfcc9666e6761241d332c0d7510f6b47edf41f775d2d.
//
// Solidity: event ConstrictRevoked(bytes4 indexed interfaceId, address indexed account)
func (_ClueCode *ClueCodeFilterer) ParseConstrictRevoked(log types.Log) (*ClueCodeConstrictRevoked, error) {
	event := new(ClueCodeConstrictRevoked)
	if err := _ClueCode.contract.UnpackLog(event, "ConstrictRevoked", log); err != nil {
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
