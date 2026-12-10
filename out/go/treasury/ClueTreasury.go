// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package treasury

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

// ClueConstantsNetwork is an auto generated low-level Go binding around an user-defined struct.
type ClueConstantsNetwork struct {
	Blockchain string
	ShortName  string
}

// IClueTreasuryData is an auto generated low-level Go binding around an user-defined struct.
type IClueTreasuryData struct {
	Checksum    [32]byte
	BlockNumber uint64
	Network     string
}

// IClueTreasuryExecutor is an auto generated low-level Go binding around an user-defined struct.
type IClueTreasuryExecutor struct {
	Name       string
	Account    common.Address
	Ed25519Key [32]byte
}

// ClueTreasuryMetaData contains all meta data concerning the ClueTreasury contract.
var ClueTreasuryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"initialAdmin\",\"type\":\"address\"},{\"internalType\":\"contractIClueCode\",\"name\":\"clueCode_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"BatchTooLarge\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CannotRemoveLastTreasuryAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"CodeAlreadyVaulted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotArchivable\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"CodeNotOwnedByOrganisation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotRoute\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotStateless\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotStatic\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotVault\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotVaulted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"DuplicateCodeInBatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyCodeList\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"ExecutorIndexOutOfBounds\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ExecutorKeyInUse\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ExecutorNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidClueCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidCodeChecksum\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"InvalidERC721Sender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"InvalidExecutorAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"InvalidExecutorKey\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidExecutorName\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidNetwork\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOrganisationAddress\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"}],\"name\":\"NetworkAlreadyAdded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"}],\"name\":\"NetworkNotApproved\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"NotCodeOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"NotOrganisationController\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOwningOrganisation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OrganisationIdOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"}],\"name\":\"RouteNetworkAlreadyLinked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"RouteNotUnlinkable\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"}],\"name\":\"StaticAlreadyLinked\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"StaticChecksumLengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"StaticNetworkLengthMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"}],\"name\":\"StaticNotLinked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"max\",\"type\":\"uint32\"}],\"name\":\"TooManyLinkedStatics\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"enumIClueTreasury.CodeType\",\"name\":\"codeType\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"CodeRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"CodeReleased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"CodeStatusSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"CodeVaulted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ExecutorApproved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ExecutorRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"shortName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"NetworkAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"code\",\"type\":\"uint32[]\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RegisterStaticCodesLinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RouteCodeRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"code\",\"type\":\"uint32[]\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"StaticCodesLinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"StaticCodesRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"code\",\"type\":\"uint32[]\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"StaticCodesUnlinked\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DELEGATOR_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"EXECUTOR_MANAGER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_LINKED_STATICS_GRADE_A\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_LINKED_STATICS_GRADE_S\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SERIAL_ALLOCATION_GRADE_A\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SERIAL_ALLOCATION_GRADE_B\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SERIAL_ALLOCATION_GRADE_S\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MINTER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"REGISTRY_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"activateCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"shortName\",\"type\":\"string\"}],\"name\":\"addNetwork\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allVaultCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"},{\"internalType\":\"uint32\",\"name\":\"total\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"executor_\",\"type\":\"tuple\"}],\"name\":\"approveExecutor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"}],\"name\":\"approvedNetwork\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"archiveCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"clueCode\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeData\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"checksum\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"blockNumber\",\"type\":\"uint64\"},{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"}],\"internalType\":\"structIClueTreasury.Data\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeOrg\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeStatus\",\"outputs\":[{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeType\",\"outputs\":[{\"internalType\":\"enumIClueTreasury.CodeType\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"executorAt\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"name\":\"executorByKey\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"executorCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"executorOf\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getRoleMember\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleMemberCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"isExecutor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"}],\"name\":\"isNetwork\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32[]\",\"name\":\"staticCodes\",\"type\":\"uint32[]\"}],\"name\":\"linkStaticCodes\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"}],\"name\":\"mintBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"}],\"name\":\"networkOf\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"shortName\",\"type\":\"string\"}],\"internalType\":\"structClueConstants.Network\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onERC721Received\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"organisationAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"organisationCount\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"}],\"name\":\"organisationId\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"organisationVaultCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"routeChecksum\",\"type\":\"bytes32\"},{\"internalType\":\"uint32[]\",\"name\":\"staticCodes\",\"type\":\"uint32[]\"},{\"internalType\":\"string[]\",\"name\":\"staticNetworks\",\"type\":\"string[]\"},{\"internalType\":\"bytes32[]\",\"name\":\"staticChecksums\",\"type\":\"bytes32[]\"}],\"name\":\"registerRouteCode\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"checksum\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"}],\"name\":\"registerStaticCode\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"},{\"internalType\":\"string[]\",\"name\":\"networks\",\"type\":\"string[]\"},{\"internalType\":\"bytes32[]\",\"name\":\"checksums\",\"type\":\"bytes32[]\"}],\"name\":\"registerStaticCodes\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"callerConfirmation\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeExecutor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"routeStaticCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"routeStaticCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"}],\"name\":\"staticRoute\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"id\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32[]\",\"name\":\"staticCodes\",\"type\":\"uint32[]\"}],\"name\":\"unlinkStaticCodes\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"}],\"name\":\"vaultCodeAndRegister\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"withdrawCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x60a03462000533576200580890601f38839003908101601f19168201906001600160401b03821183831017620005385780839160409586948552833981010312620005335780516001600160a01b038082169190828203620005335760208094015190811680820362000533576001620000786200054e565b620000826200054e565b6008815267457468657265756d60c01b888201528152620000c2620000a66200054e565b916003928381526208aa8960eb1b8a82015289820152620005ed565b62000111620000d06200054e565b620000da6200054e565b600781526642696e616e636560c81b8a8201528152620000f96200054e565b8381526221272160e91b8a82015289820152620005ed565b620001606200011f6200054e565b620001296200054e565b60078152662837b63cb3b7b760c91b8a8201528152620001486200054e565b838152621413d360ea1b8a82015289820152620005ed565b620001b06200016e6200054e565b620001786200054e565b6008815267417262697472756d60c01b8a8201528152620001986200054e565b8381526220a92160e91b8a82015289820152620005ed565b62000200620001be6200054e565b620001c86200054e565b60088152674f7074696d69736d60c01b8a8201528152620001e86200054e565b600281526104f560f41b8a82015289820152620005ed565b6200024e6200020e6200054e565b620002186200054e565b60048152634261736560e01b8a8201528152620002346200054e565b60048152634241534560e01b8a82015289820152620005ed565b620002a16200025c6200054e565b620002666200054e565b60098152684176616c616e63686560b81b8a8201528152620002876200054e565b6004815263082ac82b60e31b8a82015289820152620005ed565b620002ef620002af6200054e565b620002b96200054e565b6006815265536f6c616e6160d01b8a8201528152620002d76200054e565b8381526214d3d360ea1b8a82015289820152620005ed565b6200033b620002fd6200054e565b620003076200054e565b60048152632a3937b760e11b8a8201528152620003236200054e565b838152620a8a4b60eb1b8a82015289820152620005ed565b6200038a620003496200054e565b620003536200054e565b60078152662134ba31b7b4b760c91b8a8201528152620003726200054e565b8381526242544360e81b8a82015289820152620005ed565b55156200052257908491608052600080516020620057c88339815191526200045a6000928284526001875260018585200192835493600080516020620057e8833981519152809155807fbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff9583878980a480600080516020620057a8833981519152958688528660018a8a20019183835493558980a46200042a8362000947565b62000506575b6200043b83620009c8565b620004ea575b506200044d8262000a5a565b620004ce575b5062000ae7565b620004b0575b8251614b67908162000c01823960805181818161085c0152818161123801528181611fa3015281816123fd0152818161288d0152818161291b01528181613f6a0152818161443801526145920152f35b620004c2946002918352522062000b73565b50388082818062000460565b845260028752620004e28686862062000b73565b503862000453565b855260028852620004fe8787872062000b73565b503862000441565b858052600289526200051b8888882062000b73565b5062000430565b8451633d219c1d60e01b8152600490fd5b600080fd5b634e487b7160e01b600052604160045260246000fd5b60408051919082016001600160401b038111838210176200053857604052565b90600182811c92168015620005a0575b60208310146200058a57565b634e487b7160e01b600052602260045260246000fd5b91607f16916200057e565b919082519283825260005b848110620005d8575050826000602080949584010152601f8019910116010190565b602081830181015184830182015201620005b6565b80515115801562000939575b6200092757805180516020809201209160009280845283835260019062000626826040872001546200056e565b620008fb578452838352604084208251805190926001600160401b03929091838111620008e7579082916200065c82546200056e565b95601f9687811162000895575b5088908783116001146200082e578a91908362000822575b5050600019600383901b1c191690831b1781555b01928585019687519081519485116200080e57620006b486546200056e565b838111620007c6575b508792851160011462000743579380600080516020620057888339815191529997946200072c979482946200071e9b989462000737575b50501b916000199060031b1c19161790555b519251604051948594606086526060860190620005ab565b9184830390850152620005ab565b3360408301520390a1565b015192503880620006f4565b9190601f949394198416868452888420935b818110620007b05750926200071e9895928592600080516020620057888339815191529b99966200072c99961062000796575b505050811b01905562000706565b015160001960f88460031b161c1916905538808062000788565b8284015185559386019392890192890162000755565b8682528882208480880160051c8201928b891062000804575b0160051c019085905b828110620007f8575050620006bd565b838155018590620007e8565b92508192620007df565b634e487b7160e01b81526041600452602490fd5b01519050388062000681565b838b52898b209190601f1984168c5b8c8282106200087e575050908487959493921062000864575b505050811b01815562000695565b015160001960f88460031b161c1916905538808062000856565b83850151865589989095019493840193016200083d565b9091928094508a52888a208780850160051c8201928b8610620008dd575b90879695949392910160051c01905b818110620008d1575062000669565b8b8155869501620008c2565b92508192620008b3565b634e487b7160e01b88526041600452602488fd5b50505190620009236040519283926313cd92f160e11b845260048401526024830190620005ab565b0390fd5b6040516386eab41b60e01b8152600490fd5b5060208101515115620005f9565b6001600160a01b031660008181527fa6eef7e35abe7026729641147f7915573c7e97b47efa546f5f6e3230263bcb49602052604081205490919060ff16620009c45781805260016020526040822081835260205260408220600160ff198254161790553391600080516020620057688339815191528180a4600190565b5090565b6001600160a01b031660008181527f966290b26546d73b7cca91b16c62dd100e17d324de7c33c9f6281bfb2c4eaf106020526040812054909190600080516020620057e88339815191529060ff1662000a555780835260016020526040832082845260205260408320600160ff1982541617905560008051602062005768833981519152339380a4600190565b505090565b6001600160a01b031660008181527f64e21244e91af723e1b962171ed4828dcecc0d7b89872e516a5db8266da800006020526040812054909190600080516020620057c88339815191529060ff1662000a555780835260016020526040832082845260205260408320600160ff1982541617905560008051602062005768833981519152339380a4600190565b6001600160a01b031660008181527e25aaf7519c296722c64380f60289d9fc58c9ca0dc46e92e3da83dbdb0b5ecd6020526040812054909190600080516020620057a88339815191529060ff1662000a555780835260016020526040832082845260205260408320600160ff1982541617905560008051602062005768833981519152339380a4600190565b9190600183016000908282528060205260408220541560001462000bfa578454946801000000000000000086101562000be6576001860180825586101562000bd257836040949596828552602085200155549382526020522055600190565b634e487b7160e01b83526032600452602483fd5b634e487b7160e01b83526041600452602483fd5b5092505056fe6080604052600436101561001257600080fd5b60003560e01c806301ffc9a714610372578063042155b11461036d57806312ebfeaf1461036857806312fefeb814610363578063150b7a021461035e57806319ec6f9a146102c857806322e18c9b14610359578063248a9ca3146103545780632f2ff15d1461034f578063316d015b1461034a578063317ac40b1461034557806336568abe14610340578063385b8a531461033b578063393a82ef146103365780633d1f3671146103315780633dde499a1461032c57806342f1e8791461032757806343968aa0146103225780634fe5d4301461031d5780635fdbccc91461031857806370c6394214610313578063758753be1461030e578063848676a2146103095780638ab9efb5146103045780638ec1f4ca146102ff5780638f3df2f8146102fa5780639010d07c146102f557806391d14854146102f057806397b8a3a7146102eb5780639fdf639f146102e6578063a086d36d146102e1578063a217fddf146102dc578063b04ec463146102d7578063c104636d146102d2578063c48b95ce146102cd578063c93d24a0146102c8578063ca15c873146102c3578063cbe574ca146102be578063d35e29d7146102b9578063d5101251146102b4578063d52c842f146102af578063d5391393146102aa578063d547741f146102a5578063d99930f2146102a0578063dd6d722f1461029b578063debfda3014610296578063df8117d814610291578063e5a46e451461028c578063e733054f14610287578063e7402d2a14610282578063e75551cc1461027d578063f1179d1714610278578063f33ae79d146102735763fd3482481461026e57600080fd5b612b29565b612ab6565b612a97565b612a18565b6129d3565b6128bc565b612877565b61278f565b61274b565b61272f565b612673565b61262f565b6125f4565b6125cd565b612470565b6123bc565b612381565b612355565b61090b565b611eef565b611e3a565b611d09565b611ced565b611ca7565b611c25565b611bea565b611ba6565b611b5f565b611949565b61192b565b6118e4565b611838565b6117f4565b6117d5565b611583565b61154c565b611509565b611472565b611453565b6113d3565b6110d7565b61109c565b61104f565b610d9b565b610d5e565b610ce9565b610cba565b6109a4565b610811565b6106ae565b610665565b610426565b346104215760203660031901126104215760043563ffffffff60e01b8116809103610421576103c790631779c47960e21b8114908115610410575b81156103cb575b5060405190151581529081906020820190565b0390f35b635a05180f60e01b8114915081156103e5575b50386103b4565b637965db0b60e01b8114915081156103ff575b50386103de565b6301ffc9a760e01b149050386103f8565b63d1c942dd60e01b811491506103ad565b600080fd5b346104215760031960203682011261042157600480356001600160401b0381116104215760608183019382360301126104215761046233613a96565b61046e60248201612bbf565b6001600160a01b03928184169283156106325761048b8680612bc9565b9050156106225760440135938415610606576104c16104b4866000526012602052604060002090565b546001600160a01b031690565b9081168481151591826105fb575b50506105cc575050610578610588946105728361050c7f097cdf439f8d831d04bd688858dc2c317cb26f23ab334f6bf728e754b8473cd695612c34565b600181015461052b906001600160a01b03165b6001600160a01b031690565b61058d575061053981612d02565b60135461054582612c4e565b555b6105598361055483612c34565b612dfa565b61056d876000526012602052604060002090565b612c7f565b80612bc9565b6040513396909283929083612efe565b0390a4005b6002015487810361059f575b50610547565b6105b66105c6916000526012602052604060002090565b80546001600160a01b0319169055565b38610599565b6040805163056f760960e31b81529283018681526001600160a01b0390921660208301528291010390fd5b0390fd5b1415905084386104cf565b60405163c3a8295f60e01b815280830186815281906020010390fd5b506040516311c3b22360e01b8152fd5b5060405163932b553760e01b81526001600160a01b0390921690820190815281906020010390fd5b600091031261042157565b3461042157600036600319011261042157602060405160288152f35b9181601f84011215610421578235916001600160401b038311610421576020838186019501011161042157565b34610421576040366003190112610421576001600160401b03600435818111610421576106df903690600401610681565b91906024359182116104215761071f6106ff610728933690600401610681565b91909261070b33613b1f565b6040519561071887612f26565b3691612f9d565b84523691612f9d565b6020820190808252825151159081156107f6575b506107e4578151602081519101206107696001610763836000526000602052604060002090565b0161392e565b6107c557916107ac816107a77fcd26cf13f682bfb1c1349c1ef6d91a1c560b0f1e471add6d423ffe58ac786a3f956000526000602052604060002090565b613c5f565b5190516107c0604051928392339184613d48565b0390a1005b82516040516313cd92f160e11b81529081906105f79060048301613c4e565b6040516386eab41b60e01b8152600490fd5b905051153861073c565b6001600160a01b0381160361042157565b346104215760803660031901126104215761082d600435610800565b610838602435610800565b6064356001600160401b03811161042157610857903690600401610681565b5050337f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316148015906108d0575b80156108c2575b6108aa57604051630a85bd0160e11b8152602090f35b60405163ac35c5c360e01b8152336004820152602490fd5b506016546044351415610894565b5060ff601554161561088d565b602060031982011261042157600435906001600160401b0382116104215761090791600401610681565b9091565b3461042157602061092461091e366108dd565b90613938565b6040519015158152f35b63ffffffff81160361042157565b9181601f84011215610421578235916001600160401b038311610421576020808501948460051b01011161042157565b906040600319830112610421576004356109858161092e565b91602435906001600160401b038211610421576109079160040161093c565b34610421576109b23661096c565b6109ba613d82565b8015610ca85760328111610c87576109d3818084613da5565b6109db613e2a565b6109f76109ea86959395612fe3565b546001600160401b031690565b6001600160401b03858116949116849003610c6b57610a1f610a1887612ff9565b5460ff1690565b610a28816118d5565b6002809103610c4d57610a3d610a188861300f565b610a46816129bc565b600281141580610c39575b610c1b5750610a5f87613025565b60005b838110610ada576103c7888a89897f47a1870e87a77f0461a97259141847727026ad82b205f65ee519247fb8b845918a8a610ab360405192839263ffffffff60018060a01b038316991696846130be565b0390a4610ac06001600355565b604051918291826001600160401b03909116815260200190565b610aed610ae88286896130a4565b6130b4565b87610b09610afd6109ea84612fe3565b6001600160401b031690565b03610bfc576001610b1c610a1883612ff9565b610b25816118d5565b03610bdd57610b36610a188261300f565b610b3f816129bc565b848103610bc05750610b5d610b538261303b565b5463ffffffff1690565b63ffffffff808c16911603610b995790610b93610b8683610b818d60019688613e8d565b61303b565b805463ffffffff19169055565b01610a62565b604051630fb1568360e31b815263ffffffff9182166004820152908a166024820152604490fd5b604051637d6bc46b60e11b81529182916105f79160048401613087565b60405162dbab4160e01b815263ffffffff919091166004820152602490fd5b6040516312a262b560e31b81529081906105f7908b9060048401613067565b604051637f2bb86f60e01b81529081906105f7908a60048401613087565b50610c43816129bc565b6004811415610a51565b604051634a5bf41560e01b815263ffffffff88166004820152602490fd5b6040516312a262b560e31b8152806105f7878960048401613067565b60405163bb1cb70b60e01b8152600481019190915260326024820152604490fd5b60405163ad6d482f60e01b8152600490fd5b346104215760203660031901126104215760043560005260016020526020600160406000200154604051908152f35b3461042157604036600319011261042157602435600435610d0982610800565b6000918183526001602052610d2660016040852001543390613c35565b610d308183614856565b610d38578280f35b908252600260205260408220610d57916001600160a01b03169061492e565b5038808280f35b34610421576020366003190112610421576020600435610d7d8161092e565b63ffffffff8091166000526010825260406000205416604051908152f35b3461042157610da93661096c565b91610db2613d82565b8215610ca8576032831161102f57610dcb838084613da5565b610dd3613e2a565b9092610de16109ea84612fe3565b6001600160401b0385811693911683900361100f57610e02610a1885612ff9565b90610e0c826118d5565b6002809203610ff157610e21610a188661300f565b610e2a816129bc565b60028103610fd35750610e3c85613025565b91610e4888845461313f565b92610e5287613f47565b9363ffffffff948581168211610fb557505060005b898110610eb357505050957fdf6b8fce35ee3f8d7816d4718109e08dbd851af8913c66ced2e6441b4fccb6e991610ab36103c79860405193849360018060a01b038316991696846130be565b610ec1610ae8828c896130a4565b87610ed1610afd6109ea84612fe3565b03610f96576001610ee4610a1883612ff9565b610eed816118d5565b03610bdd57610efe610a188261300f565b610f07816129bc565b848103610bc05750610f1b610b538261303b565b868116610f70575090610f6a89610f5584610f4b610f4489610f3e600199613051565b01613202565b888561402a565b610b8181886132c0565b9063ffffffff1663ffffffff19825416179055565b01610e67565b6040516347e3af6760e01b815263ffffffff928316600482015291166024820152604490fd5b6040516312a262b560e31b81529081906105f7908c9060048401613067565b60405163bda1d91160e01b81529182916105f7918b6004850161314c565b604051637d6bc46b60e11b81529081906105f7908860048401613087565b604051634a5bf41560e01b815263ffffffff86166004820152602490fd5b50506040516312a262b560e31b81529283926105f7925060048401613067565b60405163bb1cb70b60e01b81526004810184905260326024820152604490fd5b346104215760403660031901126104215760243561106c81610800565b336001600160a01b0382160361108a57611088906004356140c2565b005b60405163334bd91960e11b8152600490fd5b346104215760003660031901126104215760206040517f9932ac90c712958ddf268e2164fb3d9392ce2e7e670a8ecda984ca525e159ca88152f35b346104215760203660031901126104215760048035906110f68261092e565b6110fe613d82565b61110a6109ea83612fe3565b6001600160401b0381168015611335576111266104b4836132e3565b604051632474521560e21b81526001600160a01b039391906020818061114e338a8301612bfb565b03818886165afa9081156112b857600091611306575b50156112da57508490611179610a188361300f565b611182816129bc565b600181036112bd5750906111f6916111ad61119c83612fe3565b805467ffffffffffffffff19169055565b6111c36111b983612ff9565b805460ff19169055565b6111d46111cf83613051565b613382565b6111e56111e083613025565b613399565b6111f1610b868361303b565b61416a565b6111ff84614228565b339063ffffffff85167ffa56434d860ca230f5b10990865d9857eaf93fb598fbdf5cd266334355a63e43600080a4611236836142ed565b7f00000000000000000000000000000000000000000000000000000000000000001691823b15610421576112869260009283604051809681958294632142170760e11b84523390309085016133c3565b03925af180156112b85761129f575b6110886001600355565b806112ac6112b292612f41565b8061065a565b38611295565b61332d565b604051630a48f29960e41b81529081906105f79085838a01613087565b60408051639b5f6cd160e01b81526001600160a01b039092168287019081523360208201528291010390fd5b611328915060203d60201161132e575b6113208183612f6f565b810190613315565b38611164565b503d611316565b505060405163418c05d760e11b815263ffffffff90921690820190815281906020010390fd5b919082519283825260005b848110611387575050826000602080949584010152601f8019910116010190565b602081830181015184830182015201611366565b60208152606060406113b88451836020860152608085019061135b565b60208501516001600160a01b03168483015293015191015290565b34610421576020366003190112610421576004356113ef6133ea565b5060135481101561143b57600080516020614af283398151915201546001600160a01b031660009081526011602052604090206103c79061142f9061340a565b6040519182918261139b565b60249060405190637c7dd30960e11b82526004820152fd5b346104215760003660031901126104215760206040516308f0d1808152f35b346104215760003660031901126104215760206040517fc2979137d1774e40fe2638d355bf7a7b092be4c67f242aad1655e1e27f9df9cc8152f35b6020906003190112610421576004356001600160401b03811681036104215790565b90815180825260208080930193019160005b8281106114ef575050505090565b835163ffffffff16855293810193928101926001016114e1565b34610421576001600160401b0361151f366114ad565b1660005260086020526103c76115386040600020613449565b6040519182916020835260208301906114cf565b34610421576001600160401b03611562366114ad565b166000526006602052602060018060a01b0360406000205416604051908152f35b346104215760003660031901126104215760408051600a548082529091908260208101600a6000527fc65a7bb8d6351c1cf70c95a316cc6a92839c986682d98bc35f958f4883f9d2a8926000905b806007830110611712576116279454918181106116fb575b8181106116e1575b8181106116c6575b8181106116ab575b818110611690575b818110611675575b81811061165a575b1061164c575b500383612f6f565b63ffffffff82511661164282519383859485528401906114cf565b9060208301520390f35b60e01c81526020013861161f565b60c083901c63ffffffff168452926001906020019301611619565b60a083901c63ffffffff168452926001906020019301611611565b608083901c63ffffffff168452926001906020019301611609565b606083901c63ffffffff168452926001906020019301611601565b82871c63ffffffff168452926001906020905b0193016115f9565b602083811c63ffffffff16855290936001910193016115f1565b63ffffffff831684529260019060200193016115e9565b9160089193506101006001916117c787546117bc63ffffffff61173c8582851663ffffffff169052565b61175360208285828901921c1663ffffffff169052565b63ffffffff838d1c821616858d01525b61177a60608285828901921c1663ffffffff169052565b61179160808285828901921c1663ffffffff169052565b6117a860a08285828901921c1663ffffffff169052565b60c09083828701921c1663ffffffff169052565b60e090811c90830152565b0194019201859293916115d1565b34610421576000366003190112610421576020604051631dcd65008152f35b346104215760203660031901126104215763ffffffff6004356118168161092e565b16600052600760205260206001600160401b0360406000205416604051908152f35b34610421576020366003190112610421576103c760043561185881610800565b6118606133ea565b5060018060a01b038091166000526011602052600260406000206040519261188784612f54565b60405161189f81611898818661316c565b0382612f6f565b84526001820154166020840152015460408201526040519182918261139b565b634e487b7160e01b600052602160045260246000fd5b600311156118df57565b6118bf565b346104215760203660031901126104215763ffffffff6004356119068161092e565b16600052600d60205260ff6040600020541660405160038210156118df576020918152f35b34610421576000366003190112610421576020601354604051908152f35b346104215760603660031901126104215760046001600160401b0381358181116104215761197a903690840161093c565b919060243582811161042157611993903690860161093c565b939094604435848111610421576119ad903690830161093c565b966119b6613d82565b8315611b4e5760328411611b2857868403611b1757878403611b06576119dd848087613da5565b6119e5613e2a565b9890978743169160005b878110611a4957506103c78a8a8a7feabf21237cbb173cac0ad1153c7ef1a57500090ff05218be07c13465d164beea8f8c611a3c60405192839260018060a01b03821697891696846130be565b0390a3610ac06001600355565b611a548183886130a4565b358015611af557611a66828588613573565b611a77611a738284613938565b1590565b611ad95791611ace8e611ac4611ad3948f968f611a9e610ae88b611aa59360019d9c6130a4565b948561440c565b611aad612f90565b9586526001600160401b038c166020870152610718565b6040840152613051565b61365a565b016119ef565b604051630bfda35f60e11b81529182916105f791838d01612efe565b604051634193c61160e01b81528890fd5b60405163ef0ec6d560e01b81528390fd5b604051634afaff6960e01b81528390fd5b50506040805163bb1cb70b60e01b81529182019283526032602084015290918291010390fd5b60405163ad6d482f60e01b81528390fd5b346104215760403660031901126104215760043560005260026020526020611b8d6024356040600020612cea565b905460405160039290921b1c6001600160a01b03168152f35b3461042157604036600319011261042157602060ff611bde602435611bca81610800565b600435600052600184526040600020612c68565b54166040519015158152f35b346104215760003660031901126104215760206040517f1948e62cb88693562db3600e12aba035ba28da4a0626473ef28234bb890540738152f35b346104215760a036600319011261042157600435611c428161092e565b6001600160401b0360443581811161042157611c6290369060040161093c565b9260643583811161042157611c7b90369060040161093c565b90608435948511610421576103c795611c9b610ac096369060040161093c565b9590946024359061373f565b3461042157602036600319011261042157600435611cc481610800565b60018060a01b0316600052600560205260206001600160401b0360406000205416604051908152f35b3461042157600036600319011261042157602060405160008152f35b3461042157606036600319011261042157600435611d268161092e565b602435906001600160401b0360443581811161042157611d4a903690600401610681565b929093611d55613d82565b8015611e2857611d68611a738587613938565b611e0c5793611dbb6103c795611dad611d7f613e2a565b949097611d8c898861440c565b611d94612f90565b9384526001600160401b03438916166020850152610718565b6040820152611ace84613051565b60408051600181526001600160a01b0392909216602083018190529385169263ffffffff16917fff1f289f0e7892e81da535db1123fc2ae9bce8ce4b5398a36d1690eabcb75dbd9181908101610ab3565b604051630bfda35f60e11b8152806105f7868860048401612efe565b604051634193c61160e01b8152600490fd5b3461042157611e48366108dd565b611e6d604092835192611e5a84612f26565b6060845260606020809501523691612f9d565b818151910120600052600081526103c7600183611edc8160002094611ebf835196611e9788612f26565b8451611ea781611898818561316c565b8852611eb88551809781930161316c565b0385612f6f565b80860193845282519687968288525191870152606086019061135b565b915190601f19858403019085015261135b565b3461042157604080600319360112610421576004803591611f0f8361092e565b60243591611f1c83610800565b611f24613d82565b6000936001600160a01b0384811680158015612343575b612333578451632474521560e21b815260209790888180611f5e338a8301612bfb565b0381865afa9081156112b8578291612316575b50156122eb57611f836109ea85612fe3565b926001600160401b03938481166122cf575086516331a9108f60e11b81527f000000000000000000000000000000000000000000000000000000000000000082169980828c8180611fe18c828f0163ffffffff909116815260200190565b03915afa9384156112b857936122a0575b505033911603612283576001600160a01b038616600090815260056020526040902061201d906109ea565b95828716156121ca575b509061213b916120558761203a86612fe3565b906001600160401b03166001600160401b0319825416179055565b61207b84612076896001600160401b03166000526008602052604060002090565b6132c0565b612098876001600160401b03166000526008602052604060002090565b546120bb856120a68a6132fc565b9063ffffffff16600052602052604060002090565b556120c584613281565b600a546120e28563ffffffff16600052600b602052604060002090565b55855133815263ffffffff85169288169083907f34e6d4294292dde99b5d82a49afada72c70b81868740f9ed618be4c1884676ef90602090a461212483614324565b612136600160ff196015541617601555565b601655565b843b156104215761216794600092838551809881958294632142170760e11b84523090339085016133c3565b03925af19283156112b8576103c7936121b7575b5061218b60ff1960155416601555565b6121956000601655565b61219f6001600355565b51918291826001600160401b03909116815260200190565b806112ac6121c492612f41565b3861217b565b95506121dd84546001600160401b031690565b828082161461227357906121f461213b9392613916565b612214816001600160401b03166001600160401b03196004541617600455565b61224281986122398361203a8360018060a01b03166000526005602052604060002090565b61056d836132e3565b81833392167fe22eb106577a7c663529e87e0512f31e3ba58336f9f504c5376d05489bcd4d6f600080a49091612027565b855163b9ee89bf60e01b81528590fd5b50506105f783519283926312068bd960e01b8452339184016138f6565b6122c0929350803d106122c8575b6122b88183612f6f565b8101906138e1565b903880611ff2565b503d6122ae565b87516324bb471160e01b81529081906105f79088838b01613067565b8551639b5f6cd160e01b81526001600160a01b03881681870190815233602082015281906040010390fd5b61232d9150893d8b1161132e576113208183612f6f565b38611f71565b8451633f5962c360e21b81528490fd5b50612350611a738761477b565b611f3b565b346104215760203660031901126104215760043560005260026020526020604060002054604051908152f35b346104215760203660031901126104215763ffffffff6004356123a38161092e565b16600052600f6020526020604060002054604051908152f35b34610421576000604036600319011261246d576004356123db81610800565b81602435916123e98361092e565b6123f233613b87565b6001600160a01b03907f0000000000000000000000000000000000000000000000000000000000000000821690813b15612469578360449263ffffffff60405197889687956340c10f1960e01b87521660048601521660248401525af180156112b85761245d575080f35b61246690612f41565b80f35b8380fd5b80fd5b346104215760203660031901126104215760043561248d81610800565b61249633613a96565b61249f81612c34565b60018101546001600160a01b0391908216156125ac576105b660026124d09201546000526012602052604060002090565b6124e26124dc83612c4e565b54613968565b6124ed601354613968565b808203612546575b50506124ff61398d565b600061250a83612c4e565b5561251c61251783612c34565b6139d4565b3391167f7575ca93f396e55f3340b3093036ba963f2bddbd35a745f5a4ffed7d4b976f19600080a3005b61259e61256d6125586125a493612cca565b905460039190911b1c6001600160a01b031690565b926125998461257b83612cca565b90919060018060a01b038084549260031b9316831b921b1916179055565b61312c565b91612c4e565b5538806124f5565b6040516302cf3fb360e51b81526001600160a01b0384166004820152602490fd5b346104215760003660031901126104215760206001600160401b0360045416604051908152f35b346104215760003660031901126104215760206040517f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a68152f35b346104215760403660031901126104215761108860243560043561265282610800565b80600052600160205261266e6001604060002001543390613c35565b6140c2565b34610421576020366003190112610421576004356126908161092e565b61269933613bde565b63ffffffff811660005260076020526001600160401b036126c660406000206001600160401b0390541690565b161561270f576126d8610a188261300f565b906126e2826129bc565b600282036126f3576110889061435e565b6105f7604051928392637d6bc46b60e11b845260048401613087565b60405163418c05d760e11b815263ffffffff919091166004820152602490fd5b34610421576000366003190112610421576020604051600f8152f35b3461042157602036600319011261042157602060043561276a81610800565b60018060a01b0380911660005260118252600160406000200154161515604051908152f35b34610421576020366003190112610421576004356127ac8161092e565b6127b86109ea82612fe3565b6001600160401b038116156128595761051f6104b46127d6926132e3565b330361283a576127e8610a188261300f565b906127f2826129bc565b600282141580612826575b61280a5761108890614398565b6105f760405192839263febaa4cb60e01b845260048401613087565b50612830826129bc565b60038214156127fd565b60405163fe9b069560e01b81529081906105f7903390600484016138f6565b60405163418c05d760e11b815263ffffffff83166004820152602490fd5b34610421576000366003190112610421576040517f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03168152602090f35b34610421576040366003190112610421576004356128d981610800565b6024356001600160401b038111610421576128f890369060040161093c565b919061290333613b87565b61290c83613a03565b9260005b81811061298e5750507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316929050823b156104215761297192600092836040518096819582946375ceb34160e01b845260048401613a49565b03925af180156112b85761298157005b806112ac61108892612f41565b806129ab6129a2610ae860019486886130a4565b63ffffffff1690565b6129b58288613a35565b5201612910565b600511156118df57565b9060058210156118df5752565b346104215760203660031901126104215763ffffffff6004356129f58161092e565b16600052600c602052602060ff60406000205416612a1660405180926129c6565bf35b3461042157602036600319011261042157612a316133ea565b5060043560005260126020526103c760018060a01b036040818160002054166000526011602052600281600020825193612a6a85612f54565b8351612a7a81611898818661316c565b85526001820154166020850152015481830152519182918261139b565b346104215760003660031901126104215760206040516311e1a3008152f35b346104215760203660031901126104215763ffffffff600435612ad88161092e565b16600052600f6020526103c76115386040600020613449565b60806040612b269360208452805160208501526001600160401b0360208201511682850152015191606080820152019061135b565b90565b34610421576020366003190112610421576103c7600435612b498161092e565b63ffffffff6040916060838051612b5f81612f54565b6000815260006020820152015216600052600e60205280600020906002612bb1825193612b8b85612f54565b805485526001600160401b0360018201541660208601526118988451809481930161316c565b818301525191829182612af1565b35612b2681610800565b903590601e198136030182121561042157018035906001600160401b0382116104215760200191813603831361042157565b7f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc81526001600160a01b03909116602082015260400190565b6001600160a01b0316600090815260116020526040902090565b6001600160a01b0316600090815260146020526040902090565b9060018060a01b0316600052602052604060002090565b80546001600160a01b0319166001600160a01b03909216919091179055565b634e487b7160e01b600052604160045260246000fd5b634e487b7160e01b600052603260045260246000fd5b601354811015612ce557601360005260206000200190600090565b612cb4565b8054821015612ce55760005260206000200190600090565b60135490600160401b821015612d41576001820180601355821015612ce5576013600052612d3f91600080516020614af283398151915201612c7f565b565b612c9e565b90600182811c92168015612d76575b6020831014612d6057565b634e487b7160e01b600052602260045260246000fd5b91607f1691612d55565b91612d9a9183549060031b91821b91600019901b19161790565b9055565b818110612da9575050565b60008155600101612d9e565b9190601f8111612dc457505050565b612d3f926000526020600020906020601f840160051c83019310612df0575b601f0160051c0190612d9e565b9091508190612de3565b90612e058180612bc9565b906001600160401b038211612d4157612e2882612e228654612d46565b86612db5565b600090601f8311600114612e8c578260409360029593612e5f93600092612e81575b50508160011b916000199060031b1c19161790565b84555b612e7a612e7160208301612bbf565b60018601612c7f565b0135910155565b013590503880612e4a565b601f19831691612ea186600052602060002090565b92815b818110612ee657509260019285926040966002989610612ecc575b505050811b018455612e62565b0135600019600384901b60f8161c19169055388080612ebf565b91936020600181928787013581550195019201612ea4565b90918060409360208452816020850152848401376000828201840152601f01601f1916010190565b604081019081106001600160401b03821117612d4157604052565b6001600160401b038111612d4157604052565b606081019081106001600160401b03821117612d4157604052565b90601f801991011681019081106001600160401b03821117612d4157604052565b60405190612d3f82612f54565b9291926001600160401b038211612d415760405191612fc6601f8201601f191660200184612f6f565b829481845281830111610421578281602093846000960137010152565b63ffffffff166000526007602052604060002090565b63ffffffff16600052600d602052604060002090565b63ffffffff16600052600c602052604060002090565b63ffffffff16600052600f602052604060002090565b63ffffffff166000526010602052604060002090565b63ffffffff16600052600e602052604060002090565b63ffffffff90911681526001600160401b03909116602082015260400190565b916020612d3f92949363ffffffff604082019616815201906129c6565b9190811015612ce55760051b0190565b35612b268161092e565b6040808252810183905292939291606083019060005b8181106130ef575050602091509360018060a01b0316910152565b909160019063ffffffff85356131048161092e565b168152602094850194019291016130d4565b634e487b7160e01b600052601160045260246000fd5b906001820180921161313a57565b613116565b9190820180921161313a57565b63ffffffff91821681526020810192909252909116604082015260600190565b80546000939261317b82612d46565b918282526020936001916001811690816000146131e357506001146131a2575b5050505050565b90939495506000929192528360002092846000945b8386106131cf5750505050010190388080808061319b565b8054858701830152940193859082016131b7565b60ff19168685015250505090151560051b01019150388080808061319b565b90612d3f613216926040519384809261316c565b0383612f6f565b90600a54821015612ce557600a600052600382901c7fc65a7bb8d6351c1cf70c95a316cc6a92839c986682d98bc35f958f4883f9d2a8019160021b601c1690565b9190918054831015612ce557600052601c60206000208360031c019260021b1690565b600a5490600160401b821015612d41576132a4826001612d3f9401600a5561321d565b90919063ffffffff8084549260031b9316831b921b1916179055565b80549190600160401b831015612d4157826132a4916001612d3f9501815561325e565b6001600160401b03166000526006602052604060002090565b6001600160401b03166000526009602052604060002090565b90816020910312610421575180151581036104215790565b6040513d6000823e3d90fd5b6133438154612d46565b908161334d575050565b81601f6000931160011461335f575055565b90808391825261337e601f60208420940160051c840160018501612d9e565b5555565b6002612d3f91600081556000600182015501613339565b805460008255806133a8575050565b612d3f9160005260076020600020910160031c810190612d9e565b6001600160a01b0391821681529116602082015263ffffffff909116604082015260600190565b604051906133f782612f54565b6000604083606081528260208201520152565b9060405161341781612f54565b604060028294825161342d81611898818561316c565b845260018101546001600160a01b031660208501520154910152565b90604080518093805492613470613464858560209181520190565b92600052602060002090565b936000915b8160078401106135105750612d3f9454918181106134f9575b8181106134df575b8181106134c6578181106116ab57818110611690578181106116755781811061165a571061164c57500383612f6f565b604083901c63ffffffff168452926001906020906116d9565b602083811c63ffffffff1685529093600191019301613496565b63ffffffff8316845292600190602001930161348e565b935091600161010060089261356488546117bc63ffffffff6135398582851663ffffffff169052565b61355060208285828901921c1663ffffffff169052565b63ffffffff838c1c821616858c0152611763565b01950191019093918693613475565b90821015612ce5576109079160051b810190612bc9565b91909182516001600160401b038111612d41576135b1816135ab8454612d46565b84612db5565b602080601f83116001146135ef57508190612d9a9394956000926135e45750508160011b916000199060031b1c19161790565b015190503880612e4a565b90601f1983169561360585600052602060002090565b926000905b88821061364257505083600195969710613629575b505050811b019055565b015160001960f88460031b161c1916905538808061361f565b8060018596829496860151815501950193019061360a565b91908051835560016001600160401b03906040600260209661369b8560208801511660018301906001600160401b03166001600160401b0319825416179055565b01930151948551928311612d41576136b783612e228654612d46565b602091601f84116001146136eb5750508190612d9a9394956000926135e45750508160011b916000199060031b1c19161790565b95601f9291921984169661370486600052602060002090565b936000915b898310613728575050508360019596971061362957505050811b019055565b838501518655948501949381019391810191613709565b9095969491929461374e613d82565b8615611e28578086036138ac5782860361389a5761376b82613f47565b9063ffffffff91828116881161387b5750908491613787613e2a565b95819b91936001600160401b039b61379f8689614566565b6137a7612f90565b9081526001600160401b03438e161660208201526137c36138be565b60408201526137d188613051565b906137db9161365a565b6040516001600160a01b0389168082529188169a91908d8716908c907f1c883582a5a835be8371c1c7c7826ce7d41c53a24d47d99bd81f2fb11d3a9dd790602090a48a8c43169661382b98614661565b6040516001600160a01b038216958716949092839261384c929091846130be565b037f6aa949812794f9f889bf427dbb4863137504d5f668b8d07a4739e27732a91f5291a490612d3f6001600355565b60405163bda1d91160e01b81529081906105f7908a876004850161314c565b604051634afaff6960e01b8152600490fd5b60405163ef0ec6d560e01b8152600490fd5b60405190602082018281106001600160401b03821117612d415760405260008252565b908160209103126104215751612b2681610800565b63ffffffff90911681526001600160a01b03909116602082015260400190565b6001600160401b0380911690811461313a5760010190565b612b269054612d46565b613943913691612f9d565b602081519101206000526000602052613963600160406000200154612d46565b151590565b60001981019190821161313a57565b634e487b7160e01b600052603160045260246000fd5b60135480156139cf576000198181019180831015612ce557601360008190529101600080516020614af28339815191520180546001600160a01b031916905555565b613977565b60026000916139e281613339565b8260018201550155565b6001600160401b038111612d415760051b60200190565b90613a0d826139ec565b613a1a6040519182612f6f565b8281528092613a2b601f19916139ec565b0190602036910137565b8051821015612ce55760209160051b010190565b6001600160a01b03909116815260406020808301829052835191830182905260609092019282019160005b828110613a82575050505090565b835185529381019392810192600101613a74565b7f9932ac90c712958ddf268e2164fb3d9392ce2e7e670a8ecda984ca525e159ca86000819052600160205260ff613aec837e25aaf7519c296722c64380f60289d9fc58c9ca0dc46e92e3da83dbdb0b5ecd612c68565b541615613af7575050565b60405163e2517d3f60e01b81526001600160a01b039092166004830152602482015260449150fd5b60008052600160205260ff613b54827fa6eef7e35abe7026729641147f7915573c7e97b47efa546f5f6e3230263bcb49612c68565b541615613b5e5750565b60405163e2517d3f60e01b81526001600160a01b03909116600482015260006024820152604490fd5b7f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a66000819052600160205260ff613aec837f64e21244e91af723e1b962171ed4828dcecc0d7b89872e516a5db8266da80000612c68565b7fc2979137d1774e40fe2638d355bf7a7b092be4c67f242aad1655e1e27f9df9cc6000819052600160205260ff613aec837f17a69125dab863dd2aa3c165715f610b4133310ad7b451220ae51dcb46fb27ff612c68565b80600052600160205260ff613aec836040600020612c68565b906020612b2692818152019061135b565b91909182519283516001600160401b038111612d4157613c8981613c838554612d46565b85612db5565b602080601f8311600114613cd0575091613cc482602093600195612d3f98996000926135e45750508160011b916000199060031b1c19161790565b84555b0151910161358a565b90601f19831696613ce686600052602060002090565b926000905b898210613d305750509260019492859260209583612d3f9a9b10613d17575b505050811b018455613cc7565b015160001960f88460031b161c19169055388080613d0a565b80600185968294968601518155019501930190613ceb565b91613d7290613d6460409396959660608652606086019061135b565b90848203602086015261135b565b6001600160a01b03909416910152565b600260035414613d93576002600355565b604051633ee5aeb560e01b8152600490fd5b9190916000805b838110613dba575050505050565b613dc58186856130a4565b35613dcf8161092e565b63ffffffff90811690835b838110613dec57505050600101613dac565b8282613df9838b8a6130a4565b35613e038161092e565b1614613e1157600101613dda565b60405163b115867b60e01b815260048101849052602490fd5b333360005260056020526001600160401b0360406000205416918215613e4c57565b604051633f5962c360e21b8152600490fd5b805480156139cf576000190190613e8a613e78838361325e565b63ffffffff82549160031b1b19169055565b55565b9290919280549060005b828110613ec457604051630fb1568360e31b815263ffffffff868116600483015287166024820152604490fd5b613ece818361325e565b63ffffffff91549082600392818a1692841b1c1614613ef1575050600101613e97565b6132a49293959750612d3f9650613f13613f0d613f2096613968565b8761325e565b9054911b1c16918461325e565b613e5e565b90816020910312610421575160048110156104215790565b600411156118df57565b604051630d64d3e960e11b815263ffffffff9190911660048201526020816024817f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03165afa9081156112b857600091613fd6575b50613fad81613f3d565b60018114613fd05780613fc1600292613f3d565b14613fcb57600090565b600f90565b50602890565b613ff8915060203d602011613ffe575b613ff08183612f6f565b810190613f25565b38613fa3565b503d613fe6565b606091612b26949363ffffffff8092168352166020820152816040820152019061135b565b90929192835160209060208601209060005b83548110156140b9578261406a6002610f3e63ffffffff61405d868a61325e565b90549060031b1c16613051565b8381519101201461407d5760010161403c565b846105f761409f61408f8a948861325e565b905463ffffffff9160031b1c1690565b9260405193849363170a65df60e11b855260048501614005565b50505050509050565b801580614149575b80614130575b61410f576140de828261499f565b91826140e957505090565b60009182526002602052604090912061410b916001600160a01b031690614a3c565b5090565b604051630d1ea59160e41b81526001600160a01b0383166004820152602490fd5b50806000526002602052600160406000205411156140d0565b5080600052600160205260ff614163836040600020612c68565b54166140ca565b906001600160401b0382169081600052600960205261419d8160406000209063ffffffff16600052602052604060002090565b548015614222576000936141df6120a692613e8a95875260086020526141c66040882091613968565b6141d08254613968565b8082036141e4575b5050613e5e565b6132fc565b61421063ffffffff6141f961421a938661325e565b90549060031b1c1692612599846132a4838861325e565b916120a6866132fc565b5538806141d8565b50505050565b63ffffffff90818116600052600b60205260406000205480156142e8576000199281840191821161313a57600a5484810190811161313a578083036142a2575b505050600a549081156139cf57600092613e8a9201614289613e788261321d565b600a5563ffffffff16600052600b602052604060002090565b6142df916142b26142c89261321d565b90549060031b1c1692612599846132a48361321d565b9163ffffffff16600052600b602052604060002090565b55388080614268565b505050565b63ffffffff1680600052600c602052604060002060ff198154169055600080516020614b12833981519152602060405160008152a2565b63ffffffff1680600052600c6020526040600020600160ff19825416179055600080516020614b12833981519152602060405160018152a2565b63ffffffff1680600052600c6020526040600020600360ff19825416179055600080516020614b12833981519152602060405160038152a2565b63ffffffff1680600052600c6020526040600020600460ff19825416179055600080516020614b12833981519152602060405160048152a2565b63ffffffff1680600052600c6020526040600020600260ff19825416179055600080516020614b12833981519152602060405160028152a2565b6040516331a9108f60e11b815263ffffffff821660048201529091906001600160a01b036020826024817f000000000000000000000000000000000000000000000000000000000000000085165afa9182156112b857600092614545575b50309116036128595761447f6109ea83612fe3565b6001600160401b03808316911603614528575061449e610a1882612ff9565b6144a7816118d5565b614508576144b7610a188261300f565b6144c0816129bc565b600181036144eb5750806144e66144d9612d3f93612ff9565b805460ff19166001179055565b6143d2565b604051630a48f29960e41b81529182916105f79160048401613087565b60405163091fa4d160e01b815263ffffffff919091166004820152602490fd5b6040516312a262b560e31b81529182916105f79160048401613067565b61455f91925060203d6020116122c8576122b88183612f6f565b903861446a565b6040516331a9108f60e11b815263ffffffff821660048201529091906001600160a01b036020826024817f000000000000000000000000000000000000000000000000000000000000000085165afa9182156112b857600092614640575b5030911603612859576145d96109ea83612fe3565b6001600160401b0380831691160361452857506145f8610a1882612ff9565b614601816118d5565b61450857614611610a188261300f565b61461a816129bc565b600181036144eb5750806144e6614633612d3f93612ff9565b805460ff19166002179055565b61465a91925060203d6020116122c8576122b88183612f6f565b90386145c4565b9594969092939791976032891161475b5761467d898086613da5565b61468687613025565b9560005b8a811061469e575050505050505050505050565b6146a981838c6130a4565b358015611e28576146bb82858a613573565b6146c8611a738284613938565b61473e57610f556147178f8e8e61207689988f8f998f996107186147389c60019f899d614702610ae861471d93610b819e611dad9a6130a4565b9c8d9b8b61471136898b612f9d565b9161402a565b8a61440c565b614725612f90565b9586526001600160401b03166020860152565b0161468a565b604051630bfda35f60e11b81529182916105f79160048401612efe565b60405163bb1cb70b60e01b8152600481018a905260326024820152604490fd5b6040519060208083018160006301ffc9a760e01b95868452866024820152602481526147a681612f54565b51617530938685fa933d600051908661484b575b5085614841575b50846147de575b505050816147d4575090565b612b2691506148d1565b83945090600091839460405185810192835263ffffffff60e01b60248201526024815261480a81612f54565b5192fa60005190913d83614836575b50508161482c575b5015903880806147c8565b9050151538614821565b101591503880614819565b15159450386147c1565b8411159550386147ba565b600090808252600160205260ff6148708460408520612c68565b54166148cb57808252600160205261488b8360408420612c68565b805460ff1916600117905533926001600160a01b0316917f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d9080a4600190565b50905090565b6000602091604051838101906301ffc9a760e01b8252634ed3c4d360e01b60248201526024815261490181612f54565b5191617530fa6000513d82614922575b508161491b575090565b9050151590565b60201115915038614911565b6001810190826000528160205260406000205415600014614997578054600160401b811015612d415761498261496b826001879401855584612cea565b819391549060031b91821b91600019901b19161790565b90555491600052602052604060002055600190565b505050600090565b600090808252600160205260ff6149b98460408520612c68565b5416156148cb5780825260016020526149d58360408420612c68565b805460ff1916905533926001600160a01b0316917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9080a4600190565b80549081156139cf5760001991820191614a2c8383612cea565b909182549160031b1b1916905555565b6001810191806000528260205260406000205492831515600014614ae857600019928484019085821161313a57805494850194851161313a576000958583614a9f97614a909503614aa5575b505050614a12565b90600052602052604060002090565b55600190565b614acf614ac991614ab9614adf9487612cea565b90549060031b1c92839187612cea565b90612d80565b8590600052602052604060002090565b55388080614a88565b5050505060009056fe66de8ffda797e3de9c05e8fc57b3bf0ec28a930d40b0d285d93c06501cf6a0900632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057aa2646970667358221220f42dc8b3d7e81503eea4b091044208eae03c7cb18c1cc0fa508d0db2b13cd06264736f6c634300081800332f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0dcd26cf13f682bfb1c1349c1ef6d91a1c560b0f1e471add6d423ffe58ac786a3f9932ac90c712958ddf268e2164fb3d9392ce2e7e670a8ecda984ca525e159ca89f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a61948e62cb88693562db3600e12aba035ba28da4a0626473ef28234bb89054073",
}

// ClueTreasuryABI is the input ABI used to generate the binding from.
// Deprecated: Use ClueTreasuryMetaData.ABI instead.
var ClueTreasuryABI = ClueTreasuryMetaData.ABI

// ClueTreasuryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ClueTreasuryMetaData.Bin instead.
var ClueTreasuryBin = ClueTreasuryMetaData.Bin

// DeployClueTreasury deploys a new Ethereum contract, binding an instance of ClueTreasury to it.
func DeployClueTreasury(auth *bind.TransactOpts, backend bind.ContractBackend, initialAdmin common.Address, clueCode_ common.Address) (common.Address, *types.Transaction, *ClueTreasury, error) {
	parsed, err := ClueTreasuryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ClueTreasuryBin), backend, initialAdmin, clueCode_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &ClueTreasury{ClueTreasuryCaller: ClueTreasuryCaller{contract: contract}, ClueTreasuryTransactor: ClueTreasuryTransactor{contract: contract}, ClueTreasuryFilterer: ClueTreasuryFilterer{contract: contract}}, nil
}

// ClueTreasury is an auto generated Go binding around an Ethereum contract.
type ClueTreasury struct {
	ClueTreasuryCaller     // Read-only binding to the contract
	ClueTreasuryTransactor // Write-only binding to the contract
	ClueTreasuryFilterer   // Log filterer for contract events
}

// ClueTreasuryCaller is an auto generated read-only Go binding around an Ethereum contract.
type ClueTreasuryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueTreasuryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ClueTreasuryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueTreasuryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ClueTreasuryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueTreasurySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ClueTreasurySession struct {
	Contract     *ClueTreasury     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ClueTreasuryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ClueTreasuryCallerSession struct {
	Contract *ClueTreasuryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// ClueTreasuryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ClueTreasuryTransactorSession struct {
	Contract     *ClueTreasuryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// ClueTreasuryRaw is an auto generated low-level Go binding around an Ethereum contract.
type ClueTreasuryRaw struct {
	Contract *ClueTreasury // Generic contract binding to access the raw methods on
}

// ClueTreasuryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ClueTreasuryCallerRaw struct {
	Contract *ClueTreasuryCaller // Generic read-only contract binding to access the raw methods on
}

// ClueTreasuryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ClueTreasuryTransactorRaw struct {
	Contract *ClueTreasuryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewClueTreasury creates a new instance of ClueTreasury, bound to a specific deployed contract.
func NewClueTreasury(address common.Address, backend bind.ContractBackend) (*ClueTreasury, error) {
	contract, err := bindClueTreasury(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ClueTreasury{ClueTreasuryCaller: ClueTreasuryCaller{contract: contract}, ClueTreasuryTransactor: ClueTreasuryTransactor{contract: contract}, ClueTreasuryFilterer: ClueTreasuryFilterer{contract: contract}}, nil
}

// NewClueTreasuryCaller creates a new read-only instance of ClueTreasury, bound to a specific deployed contract.
func NewClueTreasuryCaller(address common.Address, caller bind.ContractCaller) (*ClueTreasuryCaller, error) {
	contract, err := bindClueTreasury(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryCaller{contract: contract}, nil
}

// NewClueTreasuryTransactor creates a new write-only instance of ClueTreasury, bound to a specific deployed contract.
func NewClueTreasuryTransactor(address common.Address, transactor bind.ContractTransactor) (*ClueTreasuryTransactor, error) {
	contract, err := bindClueTreasury(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryTransactor{contract: contract}, nil
}

// NewClueTreasuryFilterer creates a new log filterer instance of ClueTreasury, bound to a specific deployed contract.
func NewClueTreasuryFilterer(address common.Address, filterer bind.ContractFilterer) (*ClueTreasuryFilterer, error) {
	contract, err := bindClueTreasury(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryFilterer{contract: contract}, nil
}

// bindClueTreasury binds a generic wrapper to an already deployed contract.
func bindClueTreasury(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ClueTreasuryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueTreasury *ClueTreasuryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueTreasury.Contract.ClueTreasuryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueTreasury *ClueTreasuryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ClueTreasuryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueTreasury *ClueTreasuryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ClueTreasuryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueTreasury *ClueTreasuryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueTreasury.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueTreasury *ClueTreasuryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueTreasury.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueTreasury *ClueTreasuryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueTreasury.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) DEFAULTADMINROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.DEFAULTADMINROLE(&_ClueTreasury.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.DEFAULTADMINROLE(&_ClueTreasury.CallOpts)
}

// DELEGATORROLE is a free data retrieval call binding the contract method 0x97b8a3a7.
//
// Solidity: function DELEGATOR_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) DELEGATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "DELEGATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DELEGATORROLE is a free data retrieval call binding the contract method 0x97b8a3a7.
//
// Solidity: function DELEGATOR_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) DELEGATORROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.DELEGATORROLE(&_ClueTreasury.CallOpts)
}

// DELEGATORROLE is a free data retrieval call binding the contract method 0x97b8a3a7.
//
// Solidity: function DELEGATOR_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) DELEGATORROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.DELEGATORROLE(&_ClueTreasury.CallOpts)
}

// EXECUTORMANAGERROLE is a free data retrieval call binding the contract method 0x385b8a53.
//
// Solidity: function EXECUTOR_MANAGER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) EXECUTORMANAGERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "EXECUTOR_MANAGER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// EXECUTORMANAGERROLE is a free data retrieval call binding the contract method 0x385b8a53.
//
// Solidity: function EXECUTOR_MANAGER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) EXECUTORMANAGERROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.EXECUTORMANAGERROLE(&_ClueTreasury.CallOpts)
}

// EXECUTORMANAGERROLE is a free data retrieval call binding the contract method 0x385b8a53.
//
// Solidity: function EXECUTOR_MANAGER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) EXECUTORMANAGERROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.EXECUTORMANAGERROLE(&_ClueTreasury.CallOpts)
}

// MAXLINKEDSTATICSGRADEA is a free data retrieval call binding the contract method 0xdd6d722f.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCaller) MAXLINKEDSTATICSGRADEA(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MAX_LINKED_STATICS_GRADE_A")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MAXLINKEDSTATICSGRADEA is a free data retrieval call binding the contract method 0xdd6d722f.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasurySession) MAXLINKEDSTATICSGRADEA() (uint32, error) {
	return _ClueTreasury.Contract.MAXLINKEDSTATICSGRADEA(&_ClueTreasury.CallOpts)
}

// MAXLINKEDSTATICSGRADEA is a free data retrieval call binding the contract method 0xdd6d722f.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCallerSession) MAXLINKEDSTATICSGRADEA() (uint32, error) {
	return _ClueTreasury.Contract.MAXLINKEDSTATICSGRADEA(&_ClueTreasury.CallOpts)
}

// MAXLINKEDSTATICSGRADES is a free data retrieval call binding the contract method 0x12ebfeaf.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCaller) MAXLINKEDSTATICSGRADES(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MAX_LINKED_STATICS_GRADE_S")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MAXLINKEDSTATICSGRADES is a free data retrieval call binding the contract method 0x12ebfeaf.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasurySession) MAXLINKEDSTATICSGRADES() (uint32, error) {
	return _ClueTreasury.Contract.MAXLINKEDSTATICSGRADES(&_ClueTreasury.CallOpts)
}

// MAXLINKEDSTATICSGRADES is a free data retrieval call binding the contract method 0x12ebfeaf.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCallerSession) MAXLINKEDSTATICSGRADES() (uint32, error) {
	return _ClueTreasury.Contract.MAXLINKEDSTATICSGRADES(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADEA is a free data retrieval call binding the contract method 0xf1179d17.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCaller) MAXSERIALALLOCATIONGRADEA(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MAX_SERIAL_ALLOCATION_GRADE_A")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MAXSERIALALLOCATIONGRADEA is a free data retrieval call binding the contract method 0xf1179d17.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasurySession) MAXSERIALALLOCATIONGRADEA() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADEA(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADEA is a free data retrieval call binding the contract method 0xf1179d17.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCallerSession) MAXSERIALALLOCATIONGRADEA() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADEA(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADEB is a free data retrieval call binding the contract method 0x3dde499a.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_B() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCaller) MAXSERIALALLOCATIONGRADEB(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MAX_SERIAL_ALLOCATION_GRADE_B")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MAXSERIALALLOCATIONGRADEB is a free data retrieval call binding the contract method 0x3dde499a.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_B() view returns(uint32)
func (_ClueTreasury *ClueTreasurySession) MAXSERIALALLOCATIONGRADEB() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADEB(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADEB is a free data retrieval call binding the contract method 0x3dde499a.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_B() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCallerSession) MAXSERIALALLOCATIONGRADEB() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADEB(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADES is a free data retrieval call binding the contract method 0x70c63942.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCaller) MAXSERIALALLOCATIONGRADES(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MAX_SERIAL_ALLOCATION_GRADE_S")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MAXSERIALALLOCATIONGRADES is a free data retrieval call binding the contract method 0x70c63942.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasurySession) MAXSERIALALLOCATIONGRADES() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADES(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADES is a free data retrieval call binding the contract method 0x70c63942.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCallerSession) MAXSERIALALLOCATIONGRADES() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADES(&_ClueTreasury.CallOpts)
}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) MINTERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MINTER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) MINTERROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.MINTERROLE(&_ClueTreasury.CallOpts)
}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) MINTERROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.MINTERROLE(&_ClueTreasury.CallOpts)
}

// REGISTRYROLE is a free data retrieval call binding the contract method 0x42f1e879.
//
// Solidity: function REGISTRY_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) REGISTRYROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "REGISTRY_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// REGISTRYROLE is a free data retrieval call binding the contract method 0x42f1e879.
//
// Solidity: function REGISTRY_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) REGISTRYROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.REGISTRYROLE(&_ClueTreasury.CallOpts)
}

// REGISTRYROLE is a free data retrieval call binding the contract method 0x42f1e879.
//
// Solidity: function REGISTRY_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) REGISTRYROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.REGISTRYROLE(&_ClueTreasury.CallOpts)
}

// AllVaultCodes is a free data retrieval call binding the contract method 0x5fdbccc9.
//
// Solidity: function allVaultCodes() view returns(uint32[] codes, uint32 total)
func (_ClueTreasury *ClueTreasuryCaller) AllVaultCodes(opts *bind.CallOpts) (struct {
	Codes []uint32
	Total uint32
}, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "allVaultCodes")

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
func (_ClueTreasury *ClueTreasurySession) AllVaultCodes() (struct {
	Codes []uint32
	Total uint32
}, error) {
	return _ClueTreasury.Contract.AllVaultCodes(&_ClueTreasury.CallOpts)
}

// AllVaultCodes is a free data retrieval call binding the contract method 0x5fdbccc9.
//
// Solidity: function allVaultCodes() view returns(uint32[] codes, uint32 total)
func (_ClueTreasury *ClueTreasuryCallerSession) AllVaultCodes() (struct {
	Codes []uint32
	Total uint32
}, error) {
	return _ClueTreasury.Contract.AllVaultCodes(&_ClueTreasury.CallOpts)
}

// ApprovedNetwork is a free data retrieval call binding the contract method 0x19ec6f9a.
//
// Solidity: function approvedNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasuryCaller) ApprovedNetwork(opts *bind.CallOpts, blockchain string) (bool, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "approvedNetwork", blockchain)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ApprovedNetwork is a free data retrieval call binding the contract method 0x19ec6f9a.
//
// Solidity: function approvedNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasurySession) ApprovedNetwork(blockchain string) (bool, error) {
	return _ClueTreasury.Contract.ApprovedNetwork(&_ClueTreasury.CallOpts, blockchain)
}

// ApprovedNetwork is a free data retrieval call binding the contract method 0x19ec6f9a.
//
// Solidity: function approvedNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasuryCallerSession) ApprovedNetwork(blockchain string) (bool, error) {
	return _ClueTreasury.Contract.ApprovedNetwork(&_ClueTreasury.CallOpts, blockchain)
}

// ClueCode is a free data retrieval call binding the contract method 0xe5a46e45.
//
// Solidity: function clueCode() view returns(address)
func (_ClueTreasury *ClueTreasuryCaller) ClueCode(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "clueCode")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ClueCode is a free data retrieval call binding the contract method 0xe5a46e45.
//
// Solidity: function clueCode() view returns(address)
func (_ClueTreasury *ClueTreasurySession) ClueCode() (common.Address, error) {
	return _ClueTreasury.Contract.ClueCode(&_ClueTreasury.CallOpts)
}

// ClueCode is a free data retrieval call binding the contract method 0xe5a46e45.
//
// Solidity: function clueCode() view returns(address)
func (_ClueTreasury *ClueTreasuryCallerSession) ClueCode() (common.Address, error) {
	return _ClueTreasury.Contract.ClueCode(&_ClueTreasury.CallOpts)
}

// CodeData is a free data retrieval call binding the contract method 0xfd348248.
//
// Solidity: function codeData(uint32 code) view returns((bytes32,uint64,string))
func (_ClueTreasury *ClueTreasuryCaller) CodeData(opts *bind.CallOpts, code uint32) (IClueTreasuryData, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "codeData", code)

	if err != nil {
		return *new(IClueTreasuryData), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueTreasuryData)).(*IClueTreasuryData)

	return out0, err

}

// CodeData is a free data retrieval call binding the contract method 0xfd348248.
//
// Solidity: function codeData(uint32 code) view returns((bytes32,uint64,string))
func (_ClueTreasury *ClueTreasurySession) CodeData(code uint32) (IClueTreasuryData, error) {
	return _ClueTreasury.Contract.CodeData(&_ClueTreasury.CallOpts, code)
}

// CodeData is a free data retrieval call binding the contract method 0xfd348248.
//
// Solidity: function codeData(uint32 code) view returns((bytes32,uint64,string))
func (_ClueTreasury *ClueTreasuryCallerSession) CodeData(code uint32) (IClueTreasuryData, error) {
	return _ClueTreasury.Contract.CodeData(&_ClueTreasury.CallOpts, code)
}

// CodeOrg is a free data retrieval call binding the contract method 0x758753be.
//
// Solidity: function codeOrg(uint32 code) view returns(uint64)
func (_ClueTreasury *ClueTreasuryCaller) CodeOrg(opts *bind.CallOpts, code uint32) (uint64, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "codeOrg", code)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// CodeOrg is a free data retrieval call binding the contract method 0x758753be.
//
// Solidity: function codeOrg(uint32 code) view returns(uint64)
func (_ClueTreasury *ClueTreasurySession) CodeOrg(code uint32) (uint64, error) {
	return _ClueTreasury.Contract.CodeOrg(&_ClueTreasury.CallOpts, code)
}

// CodeOrg is a free data retrieval call binding the contract method 0x758753be.
//
// Solidity: function codeOrg(uint32 code) view returns(uint64)
func (_ClueTreasury *ClueTreasuryCallerSession) CodeOrg(code uint32) (uint64, error) {
	return _ClueTreasury.Contract.CodeOrg(&_ClueTreasury.CallOpts, code)
}

// CodeStatus is a free data retrieval call binding the contract method 0xe7402d2a.
//
// Solidity: function codeStatus(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasuryCaller) CodeStatus(opts *bind.CallOpts, code uint32) (uint8, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "codeStatus", code)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// CodeStatus is a free data retrieval call binding the contract method 0xe7402d2a.
//
// Solidity: function codeStatus(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasurySession) CodeStatus(code uint32) (uint8, error) {
	return _ClueTreasury.Contract.CodeStatus(&_ClueTreasury.CallOpts, code)
}

// CodeStatus is a free data retrieval call binding the contract method 0xe7402d2a.
//
// Solidity: function codeStatus(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasuryCallerSession) CodeStatus(code uint32) (uint8, error) {
	return _ClueTreasury.Contract.CodeStatus(&_ClueTreasury.CallOpts, code)
}

// CodeType is a free data retrieval call binding the contract method 0x8ab9efb5.
//
// Solidity: function codeType(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasuryCaller) CodeType(opts *bind.CallOpts, code uint32) (uint8, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "codeType", code)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// CodeType is a free data retrieval call binding the contract method 0x8ab9efb5.
//
// Solidity: function codeType(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasurySession) CodeType(code uint32) (uint8, error) {
	return _ClueTreasury.Contract.CodeType(&_ClueTreasury.CallOpts, code)
}

// CodeType is a free data retrieval call binding the contract method 0x8ab9efb5.
//
// Solidity: function codeType(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasuryCallerSession) CodeType(code uint32) (uint8, error) {
	return _ClueTreasury.Contract.CodeType(&_ClueTreasury.CallOpts, code)
}

// ExecutorAt is a free data retrieval call binding the contract method 0x3d1f3671.
//
// Solidity: function executorAt(uint256 index) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCaller) ExecutorAt(opts *bind.CallOpts, index *big.Int) (IClueTreasuryExecutor, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "executorAt", index)

	if err != nil {
		return *new(IClueTreasuryExecutor), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueTreasuryExecutor)).(*IClueTreasuryExecutor)

	return out0, err

}

// ExecutorAt is a free data retrieval call binding the contract method 0x3d1f3671.
//
// Solidity: function executorAt(uint256 index) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasurySession) ExecutorAt(index *big.Int) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorAt(&_ClueTreasury.CallOpts, index)
}

// ExecutorAt is a free data retrieval call binding the contract method 0x3d1f3671.
//
// Solidity: function executorAt(uint256 index) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCallerSession) ExecutorAt(index *big.Int) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorAt(&_ClueTreasury.CallOpts, index)
}

// ExecutorByKey is a free data retrieval call binding the contract method 0xe75551cc.
//
// Solidity: function executorByKey(bytes32 ed25519Key) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCaller) ExecutorByKey(opts *bind.CallOpts, ed25519Key [32]byte) (IClueTreasuryExecutor, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "executorByKey", ed25519Key)

	if err != nil {
		return *new(IClueTreasuryExecutor), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueTreasuryExecutor)).(*IClueTreasuryExecutor)

	return out0, err

}

// ExecutorByKey is a free data retrieval call binding the contract method 0xe75551cc.
//
// Solidity: function executorByKey(bytes32 ed25519Key) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasurySession) ExecutorByKey(ed25519Key [32]byte) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorByKey(&_ClueTreasury.CallOpts, ed25519Key)
}

// ExecutorByKey is a free data retrieval call binding the contract method 0xe75551cc.
//
// Solidity: function executorByKey(bytes32 ed25519Key) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCallerSession) ExecutorByKey(ed25519Key [32]byte) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorByKey(&_ClueTreasury.CallOpts, ed25519Key)
}

// ExecutorCount is a free data retrieval call binding the contract method 0x8ec1f4ca.
//
// Solidity: function executorCount() view returns(uint256)
func (_ClueTreasury *ClueTreasuryCaller) ExecutorCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "executorCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ExecutorCount is a free data retrieval call binding the contract method 0x8ec1f4ca.
//
// Solidity: function executorCount() view returns(uint256)
func (_ClueTreasury *ClueTreasurySession) ExecutorCount() (*big.Int, error) {
	return _ClueTreasury.Contract.ExecutorCount(&_ClueTreasury.CallOpts)
}

// ExecutorCount is a free data retrieval call binding the contract method 0x8ec1f4ca.
//
// Solidity: function executorCount() view returns(uint256)
func (_ClueTreasury *ClueTreasuryCallerSession) ExecutorCount() (*big.Int, error) {
	return _ClueTreasury.Contract.ExecutorCount(&_ClueTreasury.CallOpts)
}

// ExecutorOf is a free data retrieval call binding the contract method 0x848676a2.
//
// Solidity: function executorOf(address account) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCaller) ExecutorOf(opts *bind.CallOpts, account common.Address) (IClueTreasuryExecutor, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "executorOf", account)

	if err != nil {
		return *new(IClueTreasuryExecutor), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueTreasuryExecutor)).(*IClueTreasuryExecutor)

	return out0, err

}

// ExecutorOf is a free data retrieval call binding the contract method 0x848676a2.
//
// Solidity: function executorOf(address account) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasurySession) ExecutorOf(account common.Address) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorOf(&_ClueTreasury.CallOpts, account)
}

// ExecutorOf is a free data retrieval call binding the contract method 0x848676a2.
//
// Solidity: function executorOf(address account) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCallerSession) ExecutorOf(account common.Address) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorOf(&_ClueTreasury.CallOpts, account)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _ClueTreasury.Contract.GetRoleAdmin(&_ClueTreasury.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _ClueTreasury.Contract.GetRoleAdmin(&_ClueTreasury.CallOpts, role)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_ClueTreasury *ClueTreasuryCaller) GetRoleMember(opts *bind.CallOpts, role [32]byte, index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "getRoleMember", role, index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_ClueTreasury *ClueTreasurySession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _ClueTreasury.Contract.GetRoleMember(&_ClueTreasury.CallOpts, role, index)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_ClueTreasury *ClueTreasuryCallerSession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _ClueTreasury.Contract.GetRoleMember(&_ClueTreasury.CallOpts, role, index)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_ClueTreasury *ClueTreasuryCaller) GetRoleMemberCount(opts *bind.CallOpts, role [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "getRoleMemberCount", role)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_ClueTreasury *ClueTreasurySession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _ClueTreasury.Contract.GetRoleMemberCount(&_ClueTreasury.CallOpts, role)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_ClueTreasury *ClueTreasuryCallerSession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _ClueTreasury.Contract.GetRoleMemberCount(&_ClueTreasury.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueTreasury *ClueTreasuryCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueTreasury *ClueTreasurySession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _ClueTreasury.Contract.HasRole(&_ClueTreasury.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueTreasury *ClueTreasuryCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _ClueTreasury.Contract.HasRole(&_ClueTreasury.CallOpts, role, account)
}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address account) view returns(bool)
func (_ClueTreasury *ClueTreasuryCaller) IsExecutor(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "isExecutor", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address account) view returns(bool)
func (_ClueTreasury *ClueTreasurySession) IsExecutor(account common.Address) (bool, error) {
	return _ClueTreasury.Contract.IsExecutor(&_ClueTreasury.CallOpts, account)
}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address account) view returns(bool)
func (_ClueTreasury *ClueTreasuryCallerSession) IsExecutor(account common.Address) (bool, error) {
	return _ClueTreasury.Contract.IsExecutor(&_ClueTreasury.CallOpts, account)
}

// IsNetwork is a free data retrieval call binding the contract method 0xc93d24a0.
//
// Solidity: function isNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasuryCaller) IsNetwork(opts *bind.CallOpts, blockchain string) (bool, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "isNetwork", blockchain)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsNetwork is a free data retrieval call binding the contract method 0xc93d24a0.
//
// Solidity: function isNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasurySession) IsNetwork(blockchain string) (bool, error) {
	return _ClueTreasury.Contract.IsNetwork(&_ClueTreasury.CallOpts, blockchain)
}

// IsNetwork is a free data retrieval call binding the contract method 0xc93d24a0.
//
// Solidity: function isNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasuryCallerSession) IsNetwork(blockchain string) (bool, error) {
	return _ClueTreasury.Contract.IsNetwork(&_ClueTreasury.CallOpts, blockchain)
}

// NetworkOf is a free data retrieval call binding the contract method 0xc104636d.
//
// Solidity: function networkOf(string blockchain) view returns((string,string))
func (_ClueTreasury *ClueTreasuryCaller) NetworkOf(opts *bind.CallOpts, blockchain string) (ClueConstantsNetwork, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "networkOf", blockchain)

	if err != nil {
		return *new(ClueConstantsNetwork), err
	}

	out0 := *abi.ConvertType(out[0], new(ClueConstantsNetwork)).(*ClueConstantsNetwork)

	return out0, err

}

// NetworkOf is a free data retrieval call binding the contract method 0xc104636d.
//
// Solidity: function networkOf(string blockchain) view returns((string,string))
func (_ClueTreasury *ClueTreasurySession) NetworkOf(blockchain string) (ClueConstantsNetwork, error) {
	return _ClueTreasury.Contract.NetworkOf(&_ClueTreasury.CallOpts, blockchain)
}

// NetworkOf is a free data retrieval call binding the contract method 0xc104636d.
//
// Solidity: function networkOf(string blockchain) view returns((string,string))
func (_ClueTreasury *ClueTreasuryCallerSession) NetworkOf(blockchain string) (ClueConstantsNetwork, error) {
	return _ClueTreasury.Contract.NetworkOf(&_ClueTreasury.CallOpts, blockchain)
}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 tokenId, bytes ) view returns(bytes4)
func (_ClueTreasury *ClueTreasuryCaller) OnERC721Received(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, tokenId *big.Int, arg3 []byte) ([4]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "onERC721Received", arg0, arg1, tokenId, arg3)

	if err != nil {
		return *new([4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)

	return out0, err

}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 tokenId, bytes ) view returns(bytes4)
func (_ClueTreasury *ClueTreasurySession) OnERC721Received(arg0 common.Address, arg1 common.Address, tokenId *big.Int, arg3 []byte) ([4]byte, error) {
	return _ClueTreasury.Contract.OnERC721Received(&_ClueTreasury.CallOpts, arg0, arg1, tokenId, arg3)
}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 tokenId, bytes ) view returns(bytes4)
func (_ClueTreasury *ClueTreasuryCallerSession) OnERC721Received(arg0 common.Address, arg1 common.Address, tokenId *big.Int, arg3 []byte) ([4]byte, error) {
	return _ClueTreasury.Contract.OnERC721Received(&_ClueTreasury.CallOpts, arg0, arg1, tokenId, arg3)
}

// OrganisationAddress is a free data retrieval call binding the contract method 0x4fe5d430.
//
// Solidity: function organisationAddress(uint64 orgId) view returns(address)
func (_ClueTreasury *ClueTreasuryCaller) OrganisationAddress(opts *bind.CallOpts, orgId uint64) (common.Address, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "organisationAddress", orgId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OrganisationAddress is a free data retrieval call binding the contract method 0x4fe5d430.
//
// Solidity: function organisationAddress(uint64 orgId) view returns(address)
func (_ClueTreasury *ClueTreasurySession) OrganisationAddress(orgId uint64) (common.Address, error) {
	return _ClueTreasury.Contract.OrganisationAddress(&_ClueTreasury.CallOpts, orgId)
}

// OrganisationAddress is a free data retrieval call binding the contract method 0x4fe5d430.
//
// Solidity: function organisationAddress(uint64 orgId) view returns(address)
func (_ClueTreasury *ClueTreasuryCallerSession) OrganisationAddress(orgId uint64) (common.Address, error) {
	return _ClueTreasury.Contract.OrganisationAddress(&_ClueTreasury.CallOpts, orgId)
}

// OrganisationCount is a free data retrieval call binding the contract method 0xd52c842f.
//
// Solidity: function organisationCount() view returns(uint64)
func (_ClueTreasury *ClueTreasuryCaller) OrganisationCount(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "organisationCount")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// OrganisationCount is a free data retrieval call binding the contract method 0xd52c842f.
//
// Solidity: function organisationCount() view returns(uint64)
func (_ClueTreasury *ClueTreasurySession) OrganisationCount() (uint64, error) {
	return _ClueTreasury.Contract.OrganisationCount(&_ClueTreasury.CallOpts)
}

// OrganisationCount is a free data retrieval call binding the contract method 0xd52c842f.
//
// Solidity: function organisationCount() view returns(uint64)
func (_ClueTreasury *ClueTreasuryCallerSession) OrganisationCount() (uint64, error) {
	return _ClueTreasury.Contract.OrganisationCount(&_ClueTreasury.CallOpts)
}

// OrganisationId is a free data retrieval call binding the contract method 0xa086d36d.
//
// Solidity: function organisationId(address organisation) view returns(uint64)
func (_ClueTreasury *ClueTreasuryCaller) OrganisationId(opts *bind.CallOpts, organisation common.Address) (uint64, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "organisationId", organisation)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// OrganisationId is a free data retrieval call binding the contract method 0xa086d36d.
//
// Solidity: function organisationId(address organisation) view returns(uint64)
func (_ClueTreasury *ClueTreasurySession) OrganisationId(organisation common.Address) (uint64, error) {
	return _ClueTreasury.Contract.OrganisationId(&_ClueTreasury.CallOpts, organisation)
}

// OrganisationId is a free data retrieval call binding the contract method 0xa086d36d.
//
// Solidity: function organisationId(address organisation) view returns(uint64)
func (_ClueTreasury *ClueTreasuryCallerSession) OrganisationId(organisation common.Address) (uint64, error) {
	return _ClueTreasury.Contract.OrganisationId(&_ClueTreasury.CallOpts, organisation)
}

// OrganisationVaultCodes is a free data retrieval call binding the contract method 0x43968aa0.
//
// Solidity: function organisationVaultCodes(uint64 orgId) view returns(uint32[])
func (_ClueTreasury *ClueTreasuryCaller) OrganisationVaultCodes(opts *bind.CallOpts, orgId uint64) ([]uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "organisationVaultCodes", orgId)

	if err != nil {
		return *new([]uint32), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)

	return out0, err

}

// OrganisationVaultCodes is a free data retrieval call binding the contract method 0x43968aa0.
//
// Solidity: function organisationVaultCodes(uint64 orgId) view returns(uint32[])
func (_ClueTreasury *ClueTreasurySession) OrganisationVaultCodes(orgId uint64) ([]uint32, error) {
	return _ClueTreasury.Contract.OrganisationVaultCodes(&_ClueTreasury.CallOpts, orgId)
}

// OrganisationVaultCodes is a free data retrieval call binding the contract method 0x43968aa0.
//
// Solidity: function organisationVaultCodes(uint64 orgId) view returns(uint32[])
func (_ClueTreasury *ClueTreasuryCallerSession) OrganisationVaultCodes(orgId uint64) ([]uint32, error) {
	return _ClueTreasury.Contract.OrganisationVaultCodes(&_ClueTreasury.CallOpts, orgId)
}

// RouteStaticCodes is a free data retrieval call binding the contract method 0xf33ae79d.
//
// Solidity: function routeStaticCodes(uint32 code) view returns(uint32[])
func (_ClueTreasury *ClueTreasuryCaller) RouteStaticCodes(opts *bind.CallOpts, code uint32) ([]uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "routeStaticCodes", code)

	if err != nil {
		return *new([]uint32), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)

	return out0, err

}

// RouteStaticCodes is a free data retrieval call binding the contract method 0xf33ae79d.
//
// Solidity: function routeStaticCodes(uint32 code) view returns(uint32[])
func (_ClueTreasury *ClueTreasurySession) RouteStaticCodes(code uint32) ([]uint32, error) {
	return _ClueTreasury.Contract.RouteStaticCodes(&_ClueTreasury.CallOpts, code)
}

// RouteStaticCodes is a free data retrieval call binding the contract method 0xf33ae79d.
//
// Solidity: function routeStaticCodes(uint32 code) view returns(uint32[])
func (_ClueTreasury *ClueTreasuryCallerSession) RouteStaticCodes(code uint32) ([]uint32, error) {
	return _ClueTreasury.Contract.RouteStaticCodes(&_ClueTreasury.CallOpts, code)
}

// RouteStaticCount is a free data retrieval call binding the contract method 0xcbe574ca.
//
// Solidity: function routeStaticCount(uint32 code) view returns(uint256)
func (_ClueTreasury *ClueTreasuryCaller) RouteStaticCount(opts *bind.CallOpts, code uint32) (*big.Int, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "routeStaticCount", code)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RouteStaticCount is a free data retrieval call binding the contract method 0xcbe574ca.
//
// Solidity: function routeStaticCount(uint32 code) view returns(uint256)
func (_ClueTreasury *ClueTreasurySession) RouteStaticCount(code uint32) (*big.Int, error) {
	return _ClueTreasury.Contract.RouteStaticCount(&_ClueTreasury.CallOpts, code)
}

// RouteStaticCount is a free data retrieval call binding the contract method 0xcbe574ca.
//
// Solidity: function routeStaticCount(uint32 code) view returns(uint256)
func (_ClueTreasury *ClueTreasuryCallerSession) RouteStaticCount(code uint32) (*big.Int, error) {
	return _ClueTreasury.Contract.RouteStaticCount(&_ClueTreasury.CallOpts, code)
}

// StaticRoute is a free data retrieval call binding the contract method 0x316d015b.
//
// Solidity: function staticRoute(uint32 staticCode) view returns(uint32 routeCode)
func (_ClueTreasury *ClueTreasuryCaller) StaticRoute(opts *bind.CallOpts, staticCode uint32) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "staticRoute", staticCode)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// StaticRoute is a free data retrieval call binding the contract method 0x316d015b.
//
// Solidity: function staticRoute(uint32 staticCode) view returns(uint32 routeCode)
func (_ClueTreasury *ClueTreasurySession) StaticRoute(staticCode uint32) (uint32, error) {
	return _ClueTreasury.Contract.StaticRoute(&_ClueTreasury.CallOpts, staticCode)
}

// StaticRoute is a free data retrieval call binding the contract method 0x316d015b.
//
// Solidity: function staticRoute(uint32 staticCode) view returns(uint32 routeCode)
func (_ClueTreasury *ClueTreasuryCallerSession) StaticRoute(staticCode uint32) (uint32, error) {
	return _ClueTreasury.Contract.StaticRoute(&_ClueTreasury.CallOpts, staticCode)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueTreasury *ClueTreasuryCaller) SupportsInterface(opts *bind.CallOpts, id [4]byte) (bool, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "supportsInterface", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueTreasury *ClueTreasurySession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueTreasury.Contract.SupportsInterface(&_ClueTreasury.CallOpts, id)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueTreasury *ClueTreasuryCallerSession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueTreasury.Contract.SupportsInterface(&_ClueTreasury.CallOpts, id)
}

// ActivateCode is a paid mutator transaction binding the contract method 0xd99930f2.
//
// Solidity: function activateCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactor) ActivateCode(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "activateCode", code)
}

// ActivateCode is a paid mutator transaction binding the contract method 0xd99930f2.
//
// Solidity: function activateCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasurySession) ActivateCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ActivateCode(&_ClueTreasury.TransactOpts, code)
}

// ActivateCode is a paid mutator transaction binding the contract method 0xd99930f2.
//
// Solidity: function activateCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) ActivateCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ActivateCode(&_ClueTreasury.TransactOpts, code)
}

// AddNetwork is a paid mutator transaction binding the contract method 0x12fefeb8.
//
// Solidity: function addNetwork(string blockchain, string shortName) returns()
func (_ClueTreasury *ClueTreasuryTransactor) AddNetwork(opts *bind.TransactOpts, blockchain string, shortName string) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "addNetwork", blockchain, shortName)
}

// AddNetwork is a paid mutator transaction binding the contract method 0x12fefeb8.
//
// Solidity: function addNetwork(string blockchain, string shortName) returns()
func (_ClueTreasury *ClueTreasurySession) AddNetwork(blockchain string, shortName string) (*types.Transaction, error) {
	return _ClueTreasury.Contract.AddNetwork(&_ClueTreasury.TransactOpts, blockchain, shortName)
}

// AddNetwork is a paid mutator transaction binding the contract method 0x12fefeb8.
//
// Solidity: function addNetwork(string blockchain, string shortName) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) AddNetwork(blockchain string, shortName string) (*types.Transaction, error) {
	return _ClueTreasury.Contract.AddNetwork(&_ClueTreasury.TransactOpts, blockchain, shortName)
}

// ApproveExecutor is a paid mutator transaction binding the contract method 0x042155b1.
//
// Solidity: function approveExecutor((string,address,bytes32) executor_) returns()
func (_ClueTreasury *ClueTreasuryTransactor) ApproveExecutor(opts *bind.TransactOpts, executor_ IClueTreasuryExecutor) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "approveExecutor", executor_)
}

// ApproveExecutor is a paid mutator transaction binding the contract method 0x042155b1.
//
// Solidity: function approveExecutor((string,address,bytes32) executor_) returns()
func (_ClueTreasury *ClueTreasurySession) ApproveExecutor(executor_ IClueTreasuryExecutor) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ApproveExecutor(&_ClueTreasury.TransactOpts, executor_)
}

// ApproveExecutor is a paid mutator transaction binding the contract method 0x042155b1.
//
// Solidity: function approveExecutor((string,address,bytes32) executor_) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) ApproveExecutor(executor_ IClueTreasuryExecutor) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ApproveExecutor(&_ClueTreasury.TransactOpts, executor_)
}

// ArchiveCode is a paid mutator transaction binding the contract method 0xdf8117d8.
//
// Solidity: function archiveCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactor) ArchiveCode(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "archiveCode", code)
}

// ArchiveCode is a paid mutator transaction binding the contract method 0xdf8117d8.
//
// Solidity: function archiveCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasurySession) ArchiveCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ArchiveCode(&_ClueTreasury.TransactOpts, code)
}

// ArchiveCode is a paid mutator transaction binding the contract method 0xdf8117d8.
//
// Solidity: function archiveCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) ArchiveCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ArchiveCode(&_ClueTreasury.TransactOpts, code)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasuryTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasurySession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.GrantRole(&_ClueTreasury.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.GrantRole(&_ClueTreasury.TransactOpts, role, account)
}

// LinkStaticCodes is a paid mutator transaction binding the contract method 0x317ac40b.
//
// Solidity: function linkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) LinkStaticCodes(opts *bind.TransactOpts, routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "linkStaticCodes", routeCode, staticCodes)
}

// LinkStaticCodes is a paid mutator transaction binding the contract method 0x317ac40b.
//
// Solidity: function linkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) LinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.LinkStaticCodes(&_ClueTreasury.TransactOpts, routeCode, staticCodes)
}

// LinkStaticCodes is a paid mutator transaction binding the contract method 0x317ac40b.
//
// Solidity: function linkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) LinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.LinkStaticCodes(&_ClueTreasury.TransactOpts, routeCode, staticCodes)
}

// Mint is a paid mutator transaction binding the contract method 0xd35e29d7.
//
// Solidity: function mint(address to, uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactor) Mint(opts *bind.TransactOpts, to common.Address, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "mint", to, code)
}

// Mint is a paid mutator transaction binding the contract method 0xd35e29d7.
//
// Solidity: function mint(address to, uint32 code) returns()
func (_ClueTreasury *ClueTreasurySession) Mint(to common.Address, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.Mint(&_ClueTreasury.TransactOpts, to, code)
}

// Mint is a paid mutator transaction binding the contract method 0xd35e29d7.
//
// Solidity: function mint(address to, uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) Mint(to common.Address, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.Mint(&_ClueTreasury.TransactOpts, to, code)
}

// MintBatch is a paid mutator transaction binding the contract method 0xe733054f.
//
// Solidity: function mintBatch(address to, uint32[] codes) returns()
func (_ClueTreasury *ClueTreasuryTransactor) MintBatch(opts *bind.TransactOpts, to common.Address, codes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "mintBatch", to, codes)
}

// MintBatch is a paid mutator transaction binding the contract method 0xe733054f.
//
// Solidity: function mintBatch(address to, uint32[] codes) returns()
func (_ClueTreasury *ClueTreasurySession) MintBatch(to common.Address, codes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.MintBatch(&_ClueTreasury.TransactOpts, to, codes)
}

// MintBatch is a paid mutator transaction binding the contract method 0xe733054f.
//
// Solidity: function mintBatch(address to, uint32[] codes) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) MintBatch(to common.Address, codes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.MintBatch(&_ClueTreasury.TransactOpts, to, codes)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0x9fdf639f.
//
// Solidity: function registerRouteCode(uint32 code, bytes32 routeChecksum, uint32[] staticCodes, string[] staticNetworks, bytes32[] staticChecksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) RegisterRouteCode(opts *bind.TransactOpts, code uint32, routeChecksum [32]byte, staticCodes []uint32, staticNetworks []string, staticChecksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "registerRouteCode", code, routeChecksum, staticCodes, staticNetworks, staticChecksums)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0x9fdf639f.
//
// Solidity: function registerRouteCode(uint32 code, bytes32 routeChecksum, uint32[] staticCodes, string[] staticNetworks, bytes32[] staticChecksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) RegisterRouteCode(code uint32, routeChecksum [32]byte, staticCodes []uint32, staticNetworks []string, staticChecksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterRouteCode(&_ClueTreasury.TransactOpts, code, routeChecksum, staticCodes, staticNetworks, staticChecksums)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0x9fdf639f.
//
// Solidity: function registerRouteCode(uint32 code, bytes32 routeChecksum, uint32[] staticCodes, string[] staticNetworks, bytes32[] staticChecksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) RegisterRouteCode(code uint32, routeChecksum [32]byte, staticCodes []uint32, staticNetworks []string, staticChecksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterRouteCode(&_ClueTreasury.TransactOpts, code, routeChecksum, staticCodes, staticNetworks, staticChecksums)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0xb04ec463.
//
// Solidity: function registerStaticCode(uint32 code, bytes32 checksum, string network) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) RegisterStaticCode(opts *bind.TransactOpts, code uint32, checksum [32]byte, network string) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "registerStaticCode", code, checksum, network)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0xb04ec463.
//
// Solidity: function registerStaticCode(uint32 code, bytes32 checksum, string network) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) RegisterStaticCode(code uint32, checksum [32]byte, network string) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterStaticCode(&_ClueTreasury.TransactOpts, code, checksum, network)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0xb04ec463.
//
// Solidity: function registerStaticCode(uint32 code, bytes32 checksum, string network) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) RegisterStaticCode(code uint32, checksum [32]byte, network string) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterStaticCode(&_ClueTreasury.TransactOpts, code, checksum, network)
}

// RegisterStaticCodes is a paid mutator transaction binding the contract method 0x8f3df2f8.
//
// Solidity: function registerStaticCodes(uint32[] codes, string[] networks, bytes32[] checksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) RegisterStaticCodes(opts *bind.TransactOpts, codes []uint32, networks []string, checksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "registerStaticCodes", codes, networks, checksums)
}

// RegisterStaticCodes is a paid mutator transaction binding the contract method 0x8f3df2f8.
//
// Solidity: function registerStaticCodes(uint32[] codes, string[] networks, bytes32[] checksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) RegisterStaticCodes(codes []uint32, networks []string, checksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterStaticCodes(&_ClueTreasury.TransactOpts, codes, networks, checksums)
}

// RegisterStaticCodes is a paid mutator transaction binding the contract method 0x8f3df2f8.
//
// Solidity: function registerStaticCodes(uint32[] codes, string[] networks, bytes32[] checksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) RegisterStaticCodes(codes []uint32, networks []string, checksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterStaticCodes(&_ClueTreasury.TransactOpts, codes, networks, checksums)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_ClueTreasury *ClueTreasuryTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_ClueTreasury *ClueTreasurySession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RenounceRole(&_ClueTreasury.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RenounceRole(&_ClueTreasury.TransactOpts, role, callerConfirmation)
}

// RevokeExecutor is a paid mutator transaction binding the contract method 0xd5101251.
//
// Solidity: function revokeExecutor(address account) returns()
func (_ClueTreasury *ClueTreasuryTransactor) RevokeExecutor(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "revokeExecutor", account)
}

// RevokeExecutor is a paid mutator transaction binding the contract method 0xd5101251.
//
// Solidity: function revokeExecutor(address account) returns()
func (_ClueTreasury *ClueTreasurySession) RevokeExecutor(account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RevokeExecutor(&_ClueTreasury.TransactOpts, account)
}

// RevokeExecutor is a paid mutator transaction binding the contract method 0xd5101251.
//
// Solidity: function revokeExecutor(address account) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) RevokeExecutor(account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RevokeExecutor(&_ClueTreasury.TransactOpts, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasuryTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasurySession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RevokeRole(&_ClueTreasury.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RevokeRole(&_ClueTreasury.TransactOpts, role, account)
}

// UnlinkStaticCodes is a paid mutator transaction binding the contract method 0x22e18c9b.
//
// Solidity: function unlinkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) UnlinkStaticCodes(opts *bind.TransactOpts, routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "unlinkStaticCodes", routeCode, staticCodes)
}

// UnlinkStaticCodes is a paid mutator transaction binding the contract method 0x22e18c9b.
//
// Solidity: function unlinkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) UnlinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.UnlinkStaticCodes(&_ClueTreasury.TransactOpts, routeCode, staticCodes)
}

// UnlinkStaticCodes is a paid mutator transaction binding the contract method 0x22e18c9b.
//
// Solidity: function unlinkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) UnlinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.UnlinkStaticCodes(&_ClueTreasury.TransactOpts, routeCode, staticCodes)
}

// VaultCodeAndRegister is a paid mutator transaction binding the contract method 0xc48b95ce.
//
// Solidity: function vaultCodeAndRegister(uint32 code, address organisation) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) VaultCodeAndRegister(opts *bind.TransactOpts, code uint32, organisation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "vaultCodeAndRegister", code, organisation)
}

// VaultCodeAndRegister is a paid mutator transaction binding the contract method 0xc48b95ce.
//
// Solidity: function vaultCodeAndRegister(uint32 code, address organisation) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) VaultCodeAndRegister(code uint32, organisation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.VaultCodeAndRegister(&_ClueTreasury.TransactOpts, code, organisation)
}

// VaultCodeAndRegister is a paid mutator transaction binding the contract method 0xc48b95ce.
//
// Solidity: function vaultCodeAndRegister(uint32 code, address organisation) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) VaultCodeAndRegister(code uint32, organisation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.VaultCodeAndRegister(&_ClueTreasury.TransactOpts, code, organisation)
}

// WithdrawCode is a paid mutator transaction binding the contract method 0x393a82ef.
//
// Solidity: function withdrawCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactor) WithdrawCode(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "withdrawCode", code)
}

// WithdrawCode is a paid mutator transaction binding the contract method 0x393a82ef.
//
// Solidity: function withdrawCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasurySession) WithdrawCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.WithdrawCode(&_ClueTreasury.TransactOpts, code)
}

// WithdrawCode is a paid mutator transaction binding the contract method 0x393a82ef.
//
// Solidity: function withdrawCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) WithdrawCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.WithdrawCode(&_ClueTreasury.TransactOpts, code)
}

// ClueTreasuryCodeRegisteredIterator is returned from FilterCodeRegistered and is used to iterate over the raw logs and unpacked data for CodeRegistered events raised by the ClueTreasury contract.
type ClueTreasuryCodeRegisteredIterator struct {
	Event *ClueTreasuryCodeRegistered // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryCodeRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryCodeRegistered)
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
		it.Event = new(ClueTreasuryCodeRegistered)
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
func (it *ClueTreasuryCodeRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryCodeRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryCodeRegistered represents a CodeRegistered event raised by the ClueTreasury contract.
type ClueTreasuryCodeRegistered struct {
	Code         uint32
	OrgId        uint64
	Organisation common.Address
	CodeType     uint8
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCodeRegistered is a free log retrieval operation binding the contract event 0xff1f289f0e7892e81da535db1123fc2ae9bce8ce4b5398a36d1690eabcb75dbd.
//
// Solidity: event CodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, uint8 codeType, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterCodeRegistered(opts *bind.FilterOpts, code []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryCodeRegisteredIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "CodeRegistered", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryCodeRegisteredIterator{contract: _ClueTreasury.contract, event: "CodeRegistered", logs: logs, sub: sub}, nil
}

// WatchCodeRegistered is a free log subscription operation binding the contract event 0xff1f289f0e7892e81da535db1123fc2ae9bce8ce4b5398a36d1690eabcb75dbd.
//
// Solidity: event CodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, uint8 codeType, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchCodeRegistered(opts *bind.WatchOpts, sink chan<- *ClueTreasuryCodeRegistered, code []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "CodeRegistered", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryCodeRegistered)
				if err := _ClueTreasury.contract.UnpackLog(event, "CodeRegistered", log); err != nil {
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

// ParseCodeRegistered is a log parse operation binding the contract event 0xff1f289f0e7892e81da535db1123fc2ae9bce8ce4b5398a36d1690eabcb75dbd.
//
// Solidity: event CodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, uint8 codeType, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseCodeRegistered(log types.Log) (*ClueTreasuryCodeRegistered, error) {
	event := new(ClueTreasuryCodeRegistered)
	if err := _ClueTreasury.contract.UnpackLog(event, "CodeRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryCodeReleasedIterator is returned from FilterCodeReleased and is used to iterate over the raw logs and unpacked data for CodeReleased events raised by the ClueTreasury contract.
type ClueTreasuryCodeReleasedIterator struct {
	Event *ClueTreasuryCodeReleased // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryCodeReleasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryCodeReleased)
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
		it.Event = new(ClueTreasuryCodeReleased)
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
func (it *ClueTreasuryCodeReleasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryCodeReleasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryCodeReleased represents a CodeReleased event raised by the ClueTreasury contract.
type ClueTreasuryCodeReleased struct {
	Code     uint32
	OrgId    uint64
	Receiver common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCodeReleased is a free log retrieval operation binding the contract event 0xfa56434d860ca230f5b10990865d9857eaf93fb598fbdf5cd266334355a63e43.
//
// Solidity: event CodeReleased(uint32 indexed code, uint64 indexed orgId, address indexed receiver)
func (_ClueTreasury *ClueTreasuryFilterer) FilterCodeReleased(opts *bind.FilterOpts, code []uint32, orgId []uint64, receiver []common.Address) (*ClueTreasuryCodeReleasedIterator, error) {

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

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "CodeReleased", codeRule, orgIdRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryCodeReleasedIterator{contract: _ClueTreasury.contract, event: "CodeReleased", logs: logs, sub: sub}, nil
}

// WatchCodeReleased is a free log subscription operation binding the contract event 0xfa56434d860ca230f5b10990865d9857eaf93fb598fbdf5cd266334355a63e43.
//
// Solidity: event CodeReleased(uint32 indexed code, uint64 indexed orgId, address indexed receiver)
func (_ClueTreasury *ClueTreasuryFilterer) WatchCodeReleased(opts *bind.WatchOpts, sink chan<- *ClueTreasuryCodeReleased, code []uint32, orgId []uint64, receiver []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "CodeReleased", codeRule, orgIdRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryCodeReleased)
				if err := _ClueTreasury.contract.UnpackLog(event, "CodeReleased", log); err != nil {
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

// ParseCodeReleased is a log parse operation binding the contract event 0xfa56434d860ca230f5b10990865d9857eaf93fb598fbdf5cd266334355a63e43.
//
// Solidity: event CodeReleased(uint32 indexed code, uint64 indexed orgId, address indexed receiver)
func (_ClueTreasury *ClueTreasuryFilterer) ParseCodeReleased(log types.Log) (*ClueTreasuryCodeReleased, error) {
	event := new(ClueTreasuryCodeReleased)
	if err := _ClueTreasury.contract.UnpackLog(event, "CodeReleased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryCodeStatusSetIterator is returned from FilterCodeStatusSet and is used to iterate over the raw logs and unpacked data for CodeStatusSet events raised by the ClueTreasury contract.
type ClueTreasuryCodeStatusSetIterator struct {
	Event *ClueTreasuryCodeStatusSet // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryCodeStatusSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryCodeStatusSet)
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
		it.Event = new(ClueTreasuryCodeStatusSet)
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
func (it *ClueTreasuryCodeStatusSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryCodeStatusSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryCodeStatusSet represents a CodeStatusSet event raised by the ClueTreasury contract.
type ClueTreasuryCodeStatusSet struct {
	Code      uint32
	NewStatus uint8
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCodeStatusSet is a free log retrieval operation binding the contract event 0x0632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057a.
//
// Solidity: event CodeStatusSet(uint32 indexed code, uint8 newStatus)
func (_ClueTreasury *ClueTreasuryFilterer) FilterCodeStatusSet(opts *bind.FilterOpts, code []uint32) (*ClueTreasuryCodeStatusSetIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "CodeStatusSet", codeRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryCodeStatusSetIterator{contract: _ClueTreasury.contract, event: "CodeStatusSet", logs: logs, sub: sub}, nil
}

// WatchCodeStatusSet is a free log subscription operation binding the contract event 0x0632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057a.
//
// Solidity: event CodeStatusSet(uint32 indexed code, uint8 newStatus)
func (_ClueTreasury *ClueTreasuryFilterer) WatchCodeStatusSet(opts *bind.WatchOpts, sink chan<- *ClueTreasuryCodeStatusSet, code []uint32) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "CodeStatusSet", codeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryCodeStatusSet)
				if err := _ClueTreasury.contract.UnpackLog(event, "CodeStatusSet", log); err != nil {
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
func (_ClueTreasury *ClueTreasuryFilterer) ParseCodeStatusSet(log types.Log) (*ClueTreasuryCodeStatusSet, error) {
	event := new(ClueTreasuryCodeStatusSet)
	if err := _ClueTreasury.contract.UnpackLog(event, "CodeStatusSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryCodeVaultedIterator is returned from FilterCodeVaulted and is used to iterate over the raw logs and unpacked data for CodeVaulted events raised by the ClueTreasury contract.
type ClueTreasuryCodeVaultedIterator struct {
	Event *ClueTreasuryCodeVaulted // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryCodeVaultedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryCodeVaulted)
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
		it.Event = new(ClueTreasuryCodeVaulted)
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
func (it *ClueTreasuryCodeVaultedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryCodeVaultedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryCodeVaulted represents a CodeVaulted event raised by the ClueTreasury contract.
type ClueTreasuryCodeVaulted struct {
	Code         uint32
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCodeVaulted is a free log retrieval operation binding the contract event 0x34e6d4294292dde99b5d82a49afada72c70b81868740f9ed618be4c1884676ef.
//
// Solidity: event CodeVaulted(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterCodeVaulted(opts *bind.FilterOpts, code []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryCodeVaultedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "CodeVaulted", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryCodeVaultedIterator{contract: _ClueTreasury.contract, event: "CodeVaulted", logs: logs, sub: sub}, nil
}

// WatchCodeVaulted is a free log subscription operation binding the contract event 0x34e6d4294292dde99b5d82a49afada72c70b81868740f9ed618be4c1884676ef.
//
// Solidity: event CodeVaulted(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchCodeVaulted(opts *bind.WatchOpts, sink chan<- *ClueTreasuryCodeVaulted, code []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "CodeVaulted", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryCodeVaulted)
				if err := _ClueTreasury.contract.UnpackLog(event, "CodeVaulted", log); err != nil {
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

// ParseCodeVaulted is a log parse operation binding the contract event 0x34e6d4294292dde99b5d82a49afada72c70b81868740f9ed618be4c1884676ef.
//
// Solidity: event CodeVaulted(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseCodeVaulted(log types.Log) (*ClueTreasuryCodeVaulted, error) {
	event := new(ClueTreasuryCodeVaulted)
	if err := _ClueTreasury.contract.UnpackLog(event, "CodeVaulted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryExecutorApprovedIterator is returned from FilterExecutorApproved and is used to iterate over the raw logs and unpacked data for ExecutorApproved events raised by the ClueTreasury contract.
type ClueTreasuryExecutorApprovedIterator struct {
	Event *ClueTreasuryExecutorApproved // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryExecutorApprovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryExecutorApproved)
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
		it.Event = new(ClueTreasuryExecutorApproved)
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
func (it *ClueTreasuryExecutorApprovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryExecutorApprovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryExecutorApproved represents a ExecutorApproved event raised by the ClueTreasury contract.
type ClueTreasuryExecutorApproved struct {
	Account    common.Address
	Name       string
	Ed25519Key [32]byte
	Sender     common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterExecutorApproved is a free log retrieval operation binding the contract event 0x097cdf439f8d831d04bd688858dc2c317cb26f23ab334f6bf728e754b8473cd6.
//
// Solidity: event ExecutorApproved(address indexed account, string name, bytes32 indexed ed25519Key, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterExecutorApproved(opts *bind.FilterOpts, account []common.Address, ed25519Key [][32]byte, sender []common.Address) (*ClueTreasuryExecutorApprovedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	var ed25519KeyRule []interface{}
	for _, ed25519KeyItem := range ed25519Key {
		ed25519KeyRule = append(ed25519KeyRule, ed25519KeyItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "ExecutorApproved", accountRule, ed25519KeyRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryExecutorApprovedIterator{contract: _ClueTreasury.contract, event: "ExecutorApproved", logs: logs, sub: sub}, nil
}

// WatchExecutorApproved is a free log subscription operation binding the contract event 0x097cdf439f8d831d04bd688858dc2c317cb26f23ab334f6bf728e754b8473cd6.
//
// Solidity: event ExecutorApproved(address indexed account, string name, bytes32 indexed ed25519Key, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchExecutorApproved(opts *bind.WatchOpts, sink chan<- *ClueTreasuryExecutorApproved, account []common.Address, ed25519Key [][32]byte, sender []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	var ed25519KeyRule []interface{}
	for _, ed25519KeyItem := range ed25519Key {
		ed25519KeyRule = append(ed25519KeyRule, ed25519KeyItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "ExecutorApproved", accountRule, ed25519KeyRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryExecutorApproved)
				if err := _ClueTreasury.contract.UnpackLog(event, "ExecutorApproved", log); err != nil {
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

// ParseExecutorApproved is a log parse operation binding the contract event 0x097cdf439f8d831d04bd688858dc2c317cb26f23ab334f6bf728e754b8473cd6.
//
// Solidity: event ExecutorApproved(address indexed account, string name, bytes32 indexed ed25519Key, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseExecutorApproved(log types.Log) (*ClueTreasuryExecutorApproved, error) {
	event := new(ClueTreasuryExecutorApproved)
	if err := _ClueTreasury.contract.UnpackLog(event, "ExecutorApproved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryExecutorRevokedIterator is returned from FilterExecutorRevoked and is used to iterate over the raw logs and unpacked data for ExecutorRevoked events raised by the ClueTreasury contract.
type ClueTreasuryExecutorRevokedIterator struct {
	Event *ClueTreasuryExecutorRevoked // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryExecutorRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryExecutorRevoked)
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
		it.Event = new(ClueTreasuryExecutorRevoked)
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
func (it *ClueTreasuryExecutorRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryExecutorRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryExecutorRevoked represents a ExecutorRevoked event raised by the ClueTreasury contract.
type ClueTreasuryExecutorRevoked struct {
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterExecutorRevoked is a free log retrieval operation binding the contract event 0x7575ca93f396e55f3340b3093036ba963f2bddbd35a745f5a4ffed7d4b976f19.
//
// Solidity: event ExecutorRevoked(address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterExecutorRevoked(opts *bind.FilterOpts, account []common.Address, sender []common.Address) (*ClueTreasuryExecutorRevokedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "ExecutorRevoked", accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryExecutorRevokedIterator{contract: _ClueTreasury.contract, event: "ExecutorRevoked", logs: logs, sub: sub}, nil
}

// WatchExecutorRevoked is a free log subscription operation binding the contract event 0x7575ca93f396e55f3340b3093036ba963f2bddbd35a745f5a4ffed7d4b976f19.
//
// Solidity: event ExecutorRevoked(address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchExecutorRevoked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryExecutorRevoked, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "ExecutorRevoked", accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryExecutorRevoked)
				if err := _ClueTreasury.contract.UnpackLog(event, "ExecutorRevoked", log); err != nil {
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

// ParseExecutorRevoked is a log parse operation binding the contract event 0x7575ca93f396e55f3340b3093036ba963f2bddbd35a745f5a4ffed7d4b976f19.
//
// Solidity: event ExecutorRevoked(address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseExecutorRevoked(log types.Log) (*ClueTreasuryExecutorRevoked, error) {
	event := new(ClueTreasuryExecutorRevoked)
	if err := _ClueTreasury.contract.UnpackLog(event, "ExecutorRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryNetworkAddedIterator is returned from FilterNetworkAdded and is used to iterate over the raw logs and unpacked data for NetworkAdded events raised by the ClueTreasury contract.
type ClueTreasuryNetworkAddedIterator struct {
	Event *ClueTreasuryNetworkAdded // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryNetworkAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryNetworkAdded)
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
		it.Event = new(ClueTreasuryNetworkAdded)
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
func (it *ClueTreasuryNetworkAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryNetworkAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryNetworkAdded represents a NetworkAdded event raised by the ClueTreasury contract.
type ClueTreasuryNetworkAdded struct {
	Blockchain string
	ShortName  string
	Sender     common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNetworkAdded is a free log retrieval operation binding the contract event 0xcd26cf13f682bfb1c1349c1ef6d91a1c560b0f1e471add6d423ffe58ac786a3f.
//
// Solidity: event NetworkAdded(string blockchain, string shortName, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterNetworkAdded(opts *bind.FilterOpts) (*ClueTreasuryNetworkAddedIterator, error) {

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "NetworkAdded")
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryNetworkAddedIterator{contract: _ClueTreasury.contract, event: "NetworkAdded", logs: logs, sub: sub}, nil
}

// WatchNetworkAdded is a free log subscription operation binding the contract event 0xcd26cf13f682bfb1c1349c1ef6d91a1c560b0f1e471add6d423ffe58ac786a3f.
//
// Solidity: event NetworkAdded(string blockchain, string shortName, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchNetworkAdded(opts *bind.WatchOpts, sink chan<- *ClueTreasuryNetworkAdded) (event.Subscription, error) {

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "NetworkAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryNetworkAdded)
				if err := _ClueTreasury.contract.UnpackLog(event, "NetworkAdded", log); err != nil {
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

// ParseNetworkAdded is a log parse operation binding the contract event 0xcd26cf13f682bfb1c1349c1ef6d91a1c560b0f1e471add6d423ffe58ac786a3f.
//
// Solidity: event NetworkAdded(string blockchain, string shortName, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseNetworkAdded(log types.Log) (*ClueTreasuryNetworkAdded, error) {
	event := new(ClueTreasuryNetworkAdded)
	if err := _ClueTreasury.contract.UnpackLog(event, "NetworkAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryOrganisationRegisteredIterator is returned from FilterOrganisationRegistered and is used to iterate over the raw logs and unpacked data for OrganisationRegistered events raised by the ClueTreasury contract.
type ClueTreasuryOrganisationRegisteredIterator struct {
	Event *ClueTreasuryOrganisationRegistered // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryOrganisationRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryOrganisationRegistered)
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
		it.Event = new(ClueTreasuryOrganisationRegistered)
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
func (it *ClueTreasuryOrganisationRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryOrganisationRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryOrganisationRegistered represents a OrganisationRegistered event raised by the ClueTreasury contract.
type ClueTreasuryOrganisationRegistered struct {
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOrganisationRegistered is a free log retrieval operation binding the contract event 0xe22eb106577a7c663529e87e0512f31e3ba58336f9f504c5376d05489bcd4d6f.
//
// Solidity: event OrganisationRegistered(uint64 indexed orgId, address indexed organisation, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterOrganisationRegistered(opts *bind.FilterOpts, orgId []uint64, organisation []common.Address, sender []common.Address) (*ClueTreasuryOrganisationRegisteredIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "OrganisationRegistered", orgIdRule, organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryOrganisationRegisteredIterator{contract: _ClueTreasury.contract, event: "OrganisationRegistered", logs: logs, sub: sub}, nil
}

// WatchOrganisationRegistered is a free log subscription operation binding the contract event 0xe22eb106577a7c663529e87e0512f31e3ba58336f9f504c5376d05489bcd4d6f.
//
// Solidity: event OrganisationRegistered(uint64 indexed orgId, address indexed organisation, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchOrganisationRegistered(opts *bind.WatchOpts, sink chan<- *ClueTreasuryOrganisationRegistered, orgId []uint64, organisation []common.Address, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "OrganisationRegistered", orgIdRule, organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryOrganisationRegistered)
				if err := _ClueTreasury.contract.UnpackLog(event, "OrganisationRegistered", log); err != nil {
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

// ParseOrganisationRegistered is a log parse operation binding the contract event 0xe22eb106577a7c663529e87e0512f31e3ba58336f9f504c5376d05489bcd4d6f.
//
// Solidity: event OrganisationRegistered(uint64 indexed orgId, address indexed organisation, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseOrganisationRegistered(log types.Log) (*ClueTreasuryOrganisationRegistered, error) {
	event := new(ClueTreasuryOrganisationRegistered)
	if err := _ClueTreasury.contract.UnpackLog(event, "OrganisationRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryRegisterStaticCodesLinkedIterator is returned from FilterRegisterStaticCodesLinked and is used to iterate over the raw logs and unpacked data for RegisterStaticCodesLinked events raised by the ClueTreasury contract.
type ClueTreasuryRegisterStaticCodesLinkedIterator struct {
	Event *ClueTreasuryRegisterStaticCodesLinked // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryRegisterStaticCodesLinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRegisterStaticCodesLinked)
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
		it.Event = new(ClueTreasuryRegisterStaticCodesLinked)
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
func (it *ClueTreasuryRegisterStaticCodesLinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRegisterStaticCodesLinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRegisterStaticCodesLinked represents a RegisterStaticCodesLinked event raised by the ClueTreasury contract.
type ClueTreasuryRegisterStaticCodesLinked struct {
	RouteCode    uint32
	Code         []uint32
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRegisterStaticCodesLinked is a free log retrieval operation binding the contract event 0x6aa949812794f9f889bf427dbb4863137504d5f668b8d07a4739e27732a91f52.
//
// Solidity: event RegisterStaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRegisterStaticCodesLinked(opts *bind.FilterOpts, routeCode []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryRegisterStaticCodesLinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RegisterStaticCodesLinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRegisterStaticCodesLinkedIterator{contract: _ClueTreasury.contract, event: "RegisterStaticCodesLinked", logs: logs, sub: sub}, nil
}

// WatchRegisterStaticCodesLinked is a free log subscription operation binding the contract event 0x6aa949812794f9f889bf427dbb4863137504d5f668b8d07a4739e27732a91f52.
//
// Solidity: event RegisterStaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRegisterStaticCodesLinked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRegisterStaticCodesLinked, routeCode []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RegisterStaticCodesLinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRegisterStaticCodesLinked)
				if err := _ClueTreasury.contract.UnpackLog(event, "RegisterStaticCodesLinked", log); err != nil {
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

// ParseRegisterStaticCodesLinked is a log parse operation binding the contract event 0x6aa949812794f9f889bf427dbb4863137504d5f668b8d07a4739e27732a91f52.
//
// Solidity: event RegisterStaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseRegisterStaticCodesLinked(log types.Log) (*ClueTreasuryRegisterStaticCodesLinked, error) {
	event := new(ClueTreasuryRegisterStaticCodesLinked)
	if err := _ClueTreasury.contract.UnpackLog(event, "RegisterStaticCodesLinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the ClueTreasury contract.
type ClueTreasuryRoleAdminChangedIterator struct {
	Event *ClueTreasuryRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRoleAdminChanged)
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
		it.Event = new(ClueTreasuryRoleAdminChanged)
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
func (it *ClueTreasuryRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRoleAdminChanged represents a RoleAdminChanged event raised by the ClueTreasury contract.
type ClueTreasuryRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*ClueTreasuryRoleAdminChangedIterator, error) {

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

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRoleAdminChangedIterator{contract: _ClueTreasury.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRoleAdminChanged)
				if err := _ClueTreasury.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_ClueTreasury *ClueTreasuryFilterer) ParseRoleAdminChanged(log types.Log) (*ClueTreasuryRoleAdminChanged, error) {
	event := new(ClueTreasuryRoleAdminChanged)
	if err := _ClueTreasury.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the ClueTreasury contract.
type ClueTreasuryRoleGrantedIterator struct {
	Event *ClueTreasuryRoleGranted // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRoleGranted)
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
		it.Event = new(ClueTreasuryRoleGranted)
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
func (it *ClueTreasuryRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRoleGranted represents a RoleGranted event raised by the ClueTreasury contract.
type ClueTreasuryRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*ClueTreasuryRoleGrantedIterator, error) {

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

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRoleGrantedIterator{contract: _ClueTreasury.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRoleGranted)
				if err := _ClueTreasury.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_ClueTreasury *ClueTreasuryFilterer) ParseRoleGranted(log types.Log) (*ClueTreasuryRoleGranted, error) {
	event := new(ClueTreasuryRoleGranted)
	if err := _ClueTreasury.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the ClueTreasury contract.
type ClueTreasuryRoleRevokedIterator struct {
	Event *ClueTreasuryRoleRevoked // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRoleRevoked)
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
		it.Event = new(ClueTreasuryRoleRevoked)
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
func (it *ClueTreasuryRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRoleRevoked represents a RoleRevoked event raised by the ClueTreasury contract.
type ClueTreasuryRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*ClueTreasuryRoleRevokedIterator, error) {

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

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRoleRevokedIterator{contract: _ClueTreasury.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRoleRevoked)
				if err := _ClueTreasury.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_ClueTreasury *ClueTreasuryFilterer) ParseRoleRevoked(log types.Log) (*ClueTreasuryRoleRevoked, error) {
	event := new(ClueTreasuryRoleRevoked)
	if err := _ClueTreasury.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryRouteCodeRegisteredIterator is returned from FilterRouteCodeRegistered and is used to iterate over the raw logs and unpacked data for RouteCodeRegistered events raised by the ClueTreasury contract.
type ClueTreasuryRouteCodeRegisteredIterator struct {
	Event *ClueTreasuryRouteCodeRegistered // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryRouteCodeRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRouteCodeRegistered)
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
		it.Event = new(ClueTreasuryRouteCodeRegistered)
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
func (it *ClueTreasuryRouteCodeRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRouteCodeRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRouteCodeRegistered represents a RouteCodeRegistered event raised by the ClueTreasury contract.
type ClueTreasuryRouteCodeRegistered struct {
	Code         uint32
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRouteCodeRegistered is a free log retrieval operation binding the contract event 0x1c883582a5a835be8371c1c7c7826ce7d41c53a24d47d99bd81f2fb11d3a9dd7.
//
// Solidity: event RouteCodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRouteCodeRegistered(opts *bind.FilterOpts, code []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryRouteCodeRegisteredIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RouteCodeRegistered", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRouteCodeRegisteredIterator{contract: _ClueTreasury.contract, event: "RouteCodeRegistered", logs: logs, sub: sub}, nil
}

// WatchRouteCodeRegistered is a free log subscription operation binding the contract event 0x1c883582a5a835be8371c1c7c7826ce7d41c53a24d47d99bd81f2fb11d3a9dd7.
//
// Solidity: event RouteCodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRouteCodeRegistered(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRouteCodeRegistered, code []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RouteCodeRegistered", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRouteCodeRegistered)
				if err := _ClueTreasury.contract.UnpackLog(event, "RouteCodeRegistered", log); err != nil {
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

// ParseRouteCodeRegistered is a log parse operation binding the contract event 0x1c883582a5a835be8371c1c7c7826ce7d41c53a24d47d99bd81f2fb11d3a9dd7.
//
// Solidity: event RouteCodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseRouteCodeRegistered(log types.Log) (*ClueTreasuryRouteCodeRegistered, error) {
	event := new(ClueTreasuryRouteCodeRegistered)
	if err := _ClueTreasury.contract.UnpackLog(event, "RouteCodeRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryStaticCodesLinkedIterator is returned from FilterStaticCodesLinked and is used to iterate over the raw logs and unpacked data for StaticCodesLinked events raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesLinkedIterator struct {
	Event *ClueTreasuryStaticCodesLinked // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryStaticCodesLinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryStaticCodesLinked)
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
		it.Event = new(ClueTreasuryStaticCodesLinked)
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
func (it *ClueTreasuryStaticCodesLinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryStaticCodesLinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryStaticCodesLinked represents a StaticCodesLinked event raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesLinked struct {
	RouteCode    uint32
	Code         []uint32
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterStaticCodesLinked is a free log retrieval operation binding the contract event 0xdf6b8fce35ee3f8d7816d4718109e08dbd851af8913c66ced2e6441b4fccb6e9.
//
// Solidity: event StaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterStaticCodesLinked(opts *bind.FilterOpts, routeCode []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryStaticCodesLinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "StaticCodesLinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryStaticCodesLinkedIterator{contract: _ClueTreasury.contract, event: "StaticCodesLinked", logs: logs, sub: sub}, nil
}

// WatchStaticCodesLinked is a free log subscription operation binding the contract event 0xdf6b8fce35ee3f8d7816d4718109e08dbd851af8913c66ced2e6441b4fccb6e9.
//
// Solidity: event StaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchStaticCodesLinked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryStaticCodesLinked, routeCode []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "StaticCodesLinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryStaticCodesLinked)
				if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesLinked", log); err != nil {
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

// ParseStaticCodesLinked is a log parse operation binding the contract event 0xdf6b8fce35ee3f8d7816d4718109e08dbd851af8913c66ced2e6441b4fccb6e9.
//
// Solidity: event StaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseStaticCodesLinked(log types.Log) (*ClueTreasuryStaticCodesLinked, error) {
	event := new(ClueTreasuryStaticCodesLinked)
	if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesLinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryStaticCodesRegisteredIterator is returned from FilterStaticCodesRegistered and is used to iterate over the raw logs and unpacked data for StaticCodesRegistered events raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesRegisteredIterator struct {
	Event *ClueTreasuryStaticCodesRegistered // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryStaticCodesRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryStaticCodesRegistered)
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
		it.Event = new(ClueTreasuryStaticCodesRegistered)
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
func (it *ClueTreasuryStaticCodesRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryStaticCodesRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryStaticCodesRegistered represents a StaticCodesRegistered event raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesRegistered struct {
	OrgId        uint64
	Organisation common.Address
	Codes        []uint32
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterStaticCodesRegistered is a free log retrieval operation binding the contract event 0xeabf21237cbb173cac0ad1153c7ef1a57500090ff05218be07c13465d164beea.
//
// Solidity: event StaticCodesRegistered(uint64 indexed orgId, address indexed organisation, uint32[] codes, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterStaticCodesRegistered(opts *bind.FilterOpts, orgId []uint64, organisation []common.Address) (*ClueTreasuryStaticCodesRegisteredIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "StaticCodesRegistered", orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryStaticCodesRegisteredIterator{contract: _ClueTreasury.contract, event: "StaticCodesRegistered", logs: logs, sub: sub}, nil
}

// WatchStaticCodesRegistered is a free log subscription operation binding the contract event 0xeabf21237cbb173cac0ad1153c7ef1a57500090ff05218be07c13465d164beea.
//
// Solidity: event StaticCodesRegistered(uint64 indexed orgId, address indexed organisation, uint32[] codes, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchStaticCodesRegistered(opts *bind.WatchOpts, sink chan<- *ClueTreasuryStaticCodesRegistered, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "StaticCodesRegistered", orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryStaticCodesRegistered)
				if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesRegistered", log); err != nil {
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

// ParseStaticCodesRegistered is a log parse operation binding the contract event 0xeabf21237cbb173cac0ad1153c7ef1a57500090ff05218be07c13465d164beea.
//
// Solidity: event StaticCodesRegistered(uint64 indexed orgId, address indexed organisation, uint32[] codes, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseStaticCodesRegistered(log types.Log) (*ClueTreasuryStaticCodesRegistered, error) {
	event := new(ClueTreasuryStaticCodesRegistered)
	if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryStaticCodesUnlinkedIterator is returned from FilterStaticCodesUnlinked and is used to iterate over the raw logs and unpacked data for StaticCodesUnlinked events raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesUnlinkedIterator struct {
	Event *ClueTreasuryStaticCodesUnlinked // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryStaticCodesUnlinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryStaticCodesUnlinked)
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
		it.Event = new(ClueTreasuryStaticCodesUnlinked)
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
func (it *ClueTreasuryStaticCodesUnlinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryStaticCodesUnlinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryStaticCodesUnlinked represents a StaticCodesUnlinked event raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesUnlinked struct {
	RouteCode    uint32
	Code         []uint32
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterStaticCodesUnlinked is a free log retrieval operation binding the contract event 0x47a1870e87a77f0461a97259141847727026ad82b205f65ee519247fb8b84591.
//
// Solidity: event StaticCodesUnlinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterStaticCodesUnlinked(opts *bind.FilterOpts, routeCode []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryStaticCodesUnlinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "StaticCodesUnlinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryStaticCodesUnlinkedIterator{contract: _ClueTreasury.contract, event: "StaticCodesUnlinked", logs: logs, sub: sub}, nil
}

// WatchStaticCodesUnlinked is a free log subscription operation binding the contract event 0x47a1870e87a77f0461a97259141847727026ad82b205f65ee519247fb8b84591.
//
// Solidity: event StaticCodesUnlinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchStaticCodesUnlinked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryStaticCodesUnlinked, routeCode []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "StaticCodesUnlinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryStaticCodesUnlinked)
				if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesUnlinked", log); err != nil {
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

// ParseStaticCodesUnlinked is a log parse operation binding the contract event 0x47a1870e87a77f0461a97259141847727026ad82b205f65ee519247fb8b84591.
//
// Solidity: event StaticCodesUnlinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseStaticCodesUnlinked(log types.Log) (*ClueTreasuryStaticCodesUnlinked, error) {
	event := new(ClueTreasuryStaticCodesUnlinked)
	if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesUnlinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
