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

// IClueTreasuryData is an auto generated low-level Go binding around an user-defined struct.
type IClueTreasuryData struct {
	Checksum    [32]byte
	BlockNumber uint64
}

// IClueTreasuryExecutor is an auto generated low-level Go binding around an user-defined struct.
type IClueTreasuryExecutor struct {
	Name       string
	Account    common.Address
	Ed25519Key [32]byte
}

// ClueTreasuryMetaData contains all meta data concerning the ClueTreasury contract.
var ClueTreasuryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"initialAdmin\",\"type\":\"address\"},{\"internalType\":\"contractIClueCode\",\"name\":\"clueCode_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CannotRemoveLastTreasuryAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"CodeAlreadyVaulted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotArchivable\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"CodeNotOwnedByOrganisation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotStateless\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotVault\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotVaulted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"ExecutorIndexOutOfBounds\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ExecutorKeyInUse\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ExecutorNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidClueCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidCodeChecksum\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"InvalidERC721Sender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"InvalidExecutorAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"InvalidExecutorKey\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidExecutorName\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOrganisationAddress\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"NotCodeOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"NotOrganisationController\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOwningOrganisation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OrganisationIdOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"StaticChecksumLengthMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"max\",\"type\":\"uint32\"}],\"name\":\"TooManyLinkedStatics\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"enumIClueTreasury.CodeType\",\"name\":\"codeType\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"CodeRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"CodeReleased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"CodeStatusSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"CodeVaulted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ExecutorApproved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ExecutorRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"staticCodes\",\"type\":\"uint32[]\"}],\"name\":\"RouteStaticsLinked\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DELEGATOR_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"EXECUTOR_MANAGER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_LINKED_STATICS_GRADE_A\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_LINKED_STATICS_GRADE_S\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SERIAL_ALLOCATION_GRADE_A\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SERIAL_ALLOCATION_GRADE_B\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SERIAL_ALLOCATION_GRADE_S\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MINTER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"REGISTRY_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"activateCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allVaultCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"},{\"internalType\":\"uint32\",\"name\":\"total\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"executor_\",\"type\":\"tuple\"}],\"name\":\"approveExecutor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"archiveCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"clueCode\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeData\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"checksum\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"blockNumber\",\"type\":\"uint64\"}],\"internalType\":\"structIClueTreasury.Data\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeOrg\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeStatus\",\"outputs\":[{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeType\",\"outputs\":[{\"internalType\":\"enumIClueTreasury.CodeType\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"executorAt\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"name\":\"executorByKey\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"executorCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"executorOf\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getRoleMember\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleMemberCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"isExecutor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"}],\"name\":\"mintBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onERC721Received\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"organisationAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"organisationCount\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"}],\"name\":\"organisationId\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"organisationVaultCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"routeChecksum\",\"type\":\"bytes32\"},{\"internalType\":\"uint32[]\",\"name\":\"staticCodes\",\"type\":\"uint32[]\"},{\"internalType\":\"bytes32[]\",\"name\":\"staticChecksums\",\"type\":\"bytes32[]\"}],\"name\":\"registerRouteCode\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"checksum\",\"type\":\"bytes32\"}],\"name\":\"registerStaticCode\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"callerConfirmation\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeExecutor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"routeStaticCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"id\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"}],\"name\":\"vaultCodeAndRegister\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"withdrawCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x60a034620002165762003f0c90601f38839003908101601f19168201906001600160401b038211838310176200021b5780839160409586948552833981010312620002165780516001600160a01b0380821691908282036200021657602080940151908116908181036200021657600191826002551562000205579085929160805260008051602062003ecc833981519152946200014260009387855284835283868620019788549860008051602062003eec833981519152809155807fbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff9a838c8a80a48060008051602062003eac8339815191529a8b89528b888b8b20019183835493558a80a4620001128362000231565b620001ea575b6200012383620002b1565b620001cf575b50620001358262000342565b620001b4575b50620003ce565b62000198575b83516139a49081620004e8823960805181818161095301528181611543015281816119fb01528181611e8701528181611f140152818161255c015281816131d5015281816132d6015261349e0152f35b620001a795835252206200045a565b5038808281808062000148565b8552838352620001c7878787206200045a565b50386200013b565b8652848452620001e2888888206200045a565b503862000129565b868052858552620001fe898989206200045a565b5062000118565b8551633d219c1d60e01b8152600490fd5b600080fd5b634e487b7160e01b600052604160045260246000fd5b6001600160a01b031660008181527fad3228b676f7d3cd4284a5443f17f1962b36e491b30a40b2405849e597ba5fb5602052604081205490919060ff16620002ad57818052816020526040822081835260205260408220600160ff19825416179055339160008051602062003e8c8339815191528180a4600190565b5090565b6001600160a01b031660008181527f0a53e73864620236ae8f220690a15a7e4438b7a8f9a5aa637c07161427083d2b602052604081205490919060008051602062003eec8339815191529060ff166200033d57808352826020526040832082845260205260408320600160ff1982541617905560008051602062003e8c833981519152339380a4600190565b505090565b6001600160a01b031660008181527f0781d7cac9c378efa22a7481e4d4d29704a680ddf504b3bc50b517700ee11e6c602052604081205490919060008051602062003ecc8339815191529060ff166200033d57808352826020526040832082845260205260408320600160ff1982541617905560008051602062003e8c833981519152339380a4600190565b6001600160a01b031660008181527f03e77f01c603c5d3c66773fa0a943cc4fce9f0766f5dc58b9848d6559028f803602052604081205490919060008051602062003eac8339815191529060ff166200033d57808352826020526040832082845260205260408320600160ff1982541617905560008051602062003e8c833981519152339380a4600190565b91906001830160009082825280602052604082205415600014620004e15784549468010000000000000000861015620004cd5760018601808255861015620004b957836040949596828552602085200155549382526020522055600190565b634e487b7160e01b83526032600452602483fd5b634e487b7160e01b83526041600452602483fd5b5092505056fe6080604052600436101561001257600080fd5b60003560e01c806301ffc9a7146102e7578063042155b1146102e257806312ebfeaf146102dd578063150b7a02146102d8578063248a9ca3146102d35780632f2ff15d146102ce57806336568abe146102c9578063385b8a53146102c4578063393a82ef146102bf5780633d1f3671146102ba5780633dde499a146102b557806342f1e879146102b057806343968aa0146102ab5780634fe5d430146102a65780635fdbccc9146102a157806370c639421461029c578063758753be146102975780637aa5cc4414610292578063848676a21461028d5780638ab9efb5146102885780638ec1f4ca146102835780639010d07c1461027e57806391d148541461027957806397b8a3a714610274578063a086d36d1461026f578063a217fddf1461026a578063c48b95ce14610265578063ca15c87314610260578063cc4f1df91461025b578063d35e29d714610256578063d510125114610251578063d52c842f1461024c578063d539139314610247578063d547741f14610242578063d99930f21461023d578063dd6d722f14610238578063debfda3014610233578063df8117d81461022e578063e5a46e4514610229578063e733054f14610224578063e7402d2a1461021f578063e75551cc1461021a578063f1179d1714610215578063f33ae79d146102105763fd3482481461020b57600080fd5b612173565b612138565b612119565b612011565b611fcc565b611eb6565b611e71565b611d89565b611d45565b611d29565b611c6e565b611c2c565b611bf1565b611bca565b611a6e565b6119bb565b611910565b6118e4565b61148f565b611473565b61142d565b6113f2565b6113ae565b611367565b611349565b611302565b6111d4565b610f81565b610f0d565b610eee565b610c9c565b610c65565b610c22565b610b8b565b610b6c565b610aec565b6107c1565b610778565b61072b565b6106b9565b61068a565b610606565b6105d9565b61039b565b346103965760203660031901126103965760043563ffffffff60e01b81168091036103965761033c906328acaa1760e21b8114908115610385575b8115610340575b5060405190151581529081906020820190565b0390f35b635a05180f60e01b81149150811561035a575b5038610329565b637965db0b60e01b811491508115610374575b5038610353565b6301ffc9a760e01b1490503861036d565b63d1c942dd60e01b81149150610322565b600080fd5b346103965760031960203682011261039657600480356001600160401b038111610396576060818301938236030112610396576103d6612cba565b6103e2602482016121ef565b6001600160a01b03928184169283156105a6576103ff86806121fc565b905015610596576044013593841561057a57610435610428866000526010602052604060002090565b546001600160a01b031690565b90811684811515918261056f575b50506105405750506104ec6104fc946104e6836104807f097cdf439f8d831d04bd688858dc2c317cb26f23ab334f6bf728e754b8473cd695612267565b600181015461049f906001600160a01b03165b6001600160a01b031690565b61050157506104ad81612335565b6011546104b982612281565b555b6104cd836104c883612267565b61242d565b6104e1876000526010602052604060002090565b6122b2565b806121fc565b6040513396909283929083612531565b0390a4005b60020154878103610513575b506104bb565b61052a61053a916000526010602052604060002090565b80546001600160a01b0319169055565b3861050d565b6040805163056f760960e31b81529283018681526001600160a01b0390921660208301528291010390fd5b0390fd5b141590508438610443565b60405163c3a8295f60e01b815280830186815281906020010390fd5b506040516311c3b22360e01b8152fd5b5060405163932b553760e01b81526001600160a01b0390921690820190815281906020010390fd5b600091031261039657565b3461039657600036600319011261039657602060405160288152f35b6001600160a01b0381160361039657565b34610396576080366003190112610396576106226004356105f5565b61062d6024356105f5565b6064356001600160401b03808211610396573660238301121561039657816004013590811161039657369101602401116103965761033c61066f604435612559565b6040516001600160e01b031990911681529081906020820190565b346103965760203660031901126103965760043560005260006020526020600160406000200154604051908152f35b34610396576040366003190112610396576024356004356106d9826105f5565b600091818352826020526106f36001604085200154612de1565b6106fd8183613697565b610705578280f35b908252600160205260408220610724916001600160a01b03169061376d565b5038808280f35b3461039657604036600319011261039657602435610748816105f5565b336001600160a01b038216036107665761076490600435612dfa565b005b60405163334bd91960e11b8152600490fd5b346103965760003660031901126103965760206040517f9932ac90c712958ddf268e2164fb3d9392ce2e7e670a8ecda984ca525e159ca88152f35b63ffffffff81160361039657565b346103965760203660031901126103965760048035906107e0826107b3565b6107e8612ea2565b6108016107f4836125d8565b546001600160401b031690565b6001600160401b0381168015610a505761081d6104288361261a565b604051632474521560e21b81526001600160a01b0393919060208180610845338a830161222e565b03818886165afa9081156109d357600091610a21575b50156109f557508490610877610870836125ee565b5460ff1690565b61088081611fb5565b600181036109d8575090610911916108ab61089a836125d8565b805467ffffffffffffffff19169055565b6108c16108b783612604565b805460ff19169055565b6108ea6108de8363ffffffff16600052600d602052604060002090565b60016000918281550155565b61090c6109078363ffffffff16600052600e602052604060002090565b61270d565b612ec3565b61091a84612fac565b339063ffffffff85167ffa56434d860ca230f5b10990865d9857eaf93fb598fbdf5cd266334355a63e43600080a461095183613071565b7f00000000000000000000000000000000000000000000000000000000000000001691823b15610396576109a19260009283604051809681958294632142170760e11b8452339030908501612737565b03925af180156109d3576109ba575b6107646001600255565b806109c76109cd9261264c565b806105ce565b386109b0565b6126ce565b604051630a48f29960e41b815290819061056b9085838a016126da565b60408051639b5f6cd160e01b81526001600160a01b039092168287019081523360208201528291010390fd5b610a43915060203d602011610a49575b610a3b8183612695565b8101906126b6565b3861085b565b503d610a31565b505060405163418c05d760e11b815263ffffffff90921690820190815281906020010390fd5b91909160208082528351936060602084015284519182608085015260005b838110610ad857505060a09394506040906000858486010152610ac560208201518386019060018060a01b03169052565b01516060830152601f01601f1916010190565b86810182015185820160a001528101610a94565b3461039657602036600319011261039657600435610b0861276b565b50601154811015610b545760008051602061392f83398151915201546001600160a01b03166000908152600f6020526040902061033c90610b489061278b565b60405191829182610a76565b60249060405190637c7dd30960e11b82526004820152fd5b346103965760003660031901126103965760206040516308f0d1808152f35b346103965760003660031901126103965760206040517fc2979137d1774e40fe2638d355bf7a7b092be4c67f242aad1655e1e27f9df9cc8152f35b6020906003190112610396576004356001600160401b03811681036103965790565b90815180825260208080930193019160005b828110610c08575050505090565b835163ffffffff1685529381019392810192600101610bfa565b34610396576001600160401b03610c3836610bc6565b16600052600760205261033c610c516040600020612837565b604051918291602083526020830190610be8565b34610396576001600160401b03610c7b36610bc6565b166000526005602052602060018060a01b0360406000205416604051908152f35b346103965760003660031901126103965760408051600954808252909190826020810160096000527f6e1540171b6c0c960b71a7020d9f60077f6af931a8bbf590da0223dacf75c7af926000905b806007830110610e2b57610d40945491818110610e14575b818110610dfa575b818110610ddf575b818110610dc4575b818110610da9575b818110610d8e575b818110610d73575b10610d65575b500383612695565b63ffffffff825116610d5b8251938385948552840190610be8565b9060208301520390f35b60e01c815260200138610d38565b60c083901c63ffffffff168452926001906020019301610d32565b60a083901c63ffffffff168452926001906020019301610d2a565b608083901c63ffffffff168452926001906020019301610d22565b606083901c63ffffffff168452926001906020019301610d1a565b82871c63ffffffff168452926001906020905b019301610d12565b602083811c63ffffffff1685529093600191019301610d0a565b63ffffffff83168452926001906020019301610d02565b916008919350610100600191610ee08754610ed563ffffffff610e558582851663ffffffff169052565b610e6c60208285828901921c1663ffffffff169052565b63ffffffff838d1c821616858d01525b610e9360608285828901921c1663ffffffff169052565b610eaa60808285828901921c1663ffffffff169052565b610ec160a08285828901921c1663ffffffff169052565b60c09083828701921c1663ffffffff169052565b60e090811c90830152565b019401920185929391610cea565b34610396576000366003190112610396576020604051631dcd65008152f35b346103965760203660031901126103965763ffffffff600435610f2f816107b3565b16600052600660205260206001600160401b0360406000205416604051908152f35b9181601f84011215610396578235916001600160401b038311610396576020808501948460051b01011161039657565b346103965760803660031901126103965760048035610f9f816107b3565b602435916001600160401b039160443583811161039657610fc39036908401610f51565b909260643585811161039657610fdc9036908301610f51565b9091610fe6612ea2565b87156111c5578184036111b657610ffc856131b2565b9763ffffffff9889811686116111805750611015613270565b919098431691611026818b8a6132a4565b61102e61275e565b91825261106c60209261104d8560208301906001600160401b03169052565b6110678a63ffffffff16600052600d602052604060002090565b61297c565b6110868863ffffffff16600052600e602052604060002090565b9460005b8881106110f3575061033c8b8b7f8fe2950ffb9a0102739df92f94f69ddf2d3ec73b909ed45cb9df92263a99e0908f8d6110cc8e604051938493169583612a7a565b0390a26110d96001600255565b6040516001600160401b0390911681529081906020820190565b6110fe81838a61299a565b35801561116f57906111698d6111636001948f888f61112488611129926111309561299a565b6129aa565b948561346c565b61113861275e565b9081526001600160401b038a16898201526110678363ffffffff16600052600d602052604060002090565b89612a57565b0161108a565b604051634193c61160e01b81528790fd5b6040805163bda1d91160e01b815263ffffffff808a16828701908152602081018a90529316918301919091529081906060010390fd5b60405163ef0ec6d560e01b8152fd5b604051634193c61160e01b8152fd5b3461039657602080600319360112610396576004356111f2816105f5565b6111fa61276b565b506001600160a01b03166000908152600f8252604080822090519161121e8361265f565b6040519080835461122e81612379565b808552916001918083169081156112bd5750600114611289575b61033c876002886112768c8a611260818c0382612695565b855260018301546001600160a01b031690850152565b0154604082015260405191829182610a76565b92508483528683205b8284106112aa57505050810184018482611260611248565b8054858501890152928701928101611292565b60ff191689870152505050151560051b8201850190508482611260611248565b634e487b7160e01b600052602160045260246000fd5b600311156112fd57565b6112dd565b346103965760203660031901126103965763ffffffff600435611324816107b3565b16600052600c60205260ff6040600020541660405160038210156112fd576020918152f35b34610396576000366003190112610396576020601154604051908152f35b346103965760403660031901126103965760043560005260016020526020611395602435604060002061231d565b905460405160039290921b1c6001600160a01b03168152f35b3461039657604036600319011261039657602060ff6113e66024356113d2816105f5565b60043560005260008452604060002061229b565b54166040519015158152f35b346103965760003660031901126103965760206040517f1948e62cb88693562db3600e12aba035ba28da4a0626473ef28234bb890540738152f35b346103965760203660031901126103965760043561144a816105f5565b60018060a01b0316600052600460205260206001600160401b0360406000205416604051908152f35b3461039657600036600319011261039657602060405160008152f35b34610396576040806003193601126103965760048035916114af836107b3565b602435916114bc836105f5565b6114c4612ea2565b6000936001600160a01b03848116801580156118ce575b6118be578451632474521560e21b8152602097908881806114fe338a830161222e565b0381865afa9081156109d35782916118a1575b5015611876576115236107f4856125d8565b926001600160401b039384811661185a575086516331a9108f60e11b81527f000000000000000000000000000000000000000000000000000000000000000082169980828c81806115818c828f0163ffffffff909116815260200190565b03915afa9384156109d3579361182b575b50503391160361180e576001600160a01b03861660009081526004602052604090206115bd906107f4565b9582871615611754575b50906116c5916115df876115da866125d8565b612961565b61160584611600896001600160401b03166000526007602052604060002090565b612a57565b611622876001600160401b03166000526007602052604060002090565b54611645856116308a612633565b9063ffffffff16600052602052604060002090565b5561164f84612a18565b60095461166c8563ffffffff16600052600a602052604060002090565b55855133815263ffffffff85169288169083907f34e6d4294292dde99b5d82a49afada72c70b81868740f9ed618be4c1884676ef90602090a46116ae836130a8565b6116c0600160ff196013541617601355565b601455565b843b15610396576116f194600092838551809881958294632142170760e11b8452309033908501612737565b03925af19283156109d35761033c93611741575b5061171560ff1960135416601355565b61171f6000601455565b6117296001600255565b516001600160401b0390911681529081906020820190565b806109c761174e9261264c565b38611705565b95506117686003546001600160401b031690565b82808216146117fe579061177f6116c59392612b1c565b61179f816001600160401b03166001600160401b03196003541617600355565b6117cd81986117c4836115da8360018060a01b03166000526004602052604060002090565b6104e18361261a565b81833392167fe22eb106577a7c663529e87e0512f31e3ba58336f9f504c5376d05489bcd4d6f600080a490916115c7565b855163b9ee89bf60e01b81528590fd5b505061056b83519283926312068bd960e01b845233918401612afc565b61184b929350803d10611853575b6118438183612695565b810190612ae7565b903880611592565b503d611839565b87516324bb471160e01b815290819061056b9088838b01612ac7565b8551639b5f6cd160e01b81526001600160a01b03881681870190815233602082015281906040010390fd5b6118b89150893d8b11610a4957610a3b8183612695565b38611511565b8451633f5962c360e21b81528490fd5b506118df6118db876135bc565b1590565b6114db565b346103965760203660031901126103965760043560005260016020526020604060002054604051908152f35b346103965760403660031901126103965760043561192d816107b3565b602435611938612ea2565b80156119a95761199f61195d91600161033c94611953613270565b818397929761346c565b6001600160401b0390604051936119738561267a565b845263ffffffff6020850191834316835216600052600d60205260406000209351845551169101612961565b6110d96001600255565b604051634193c61160e01b8152600490fd5b346103965760006040366003190112611a6b576004356119da816105f5565b81602435916119e8836107b3565b6119f0612d37565b6001600160a01b03907f0000000000000000000000000000000000000000000000000000000000000000821690813b15611a67578360449263ffffffff60405197889687956340c10f1960e01b87521660048601521660248401525af180156109d357611a5b575080f35b611a649061264c565b80f35b8380fd5b80fd5b3461039657602036600319011261039657600435611a8b816105f5565b611a93612cba565b611a9c81612267565b60018101546001600160a01b039190821615611ba95761052a6002611acd9201546000526010602052604060002090565b611adf611ad983612281565b54612b39565b611aea601154612b39565b808203611b43575b5050611afc612b6c565b6000611b0783612281565b55611b19611b1483612267565b612bb3565b3391167f7575ca93f396e55f3340b3093036ba963f2bddbd35a745f5a4ffed7d4b976f19600080a3005b611b9b611b6a611b55611ba1936122fd565b905460039190911b1c6001600160a01b031690565b92611b9684611b78836122fd565b90919060018060a01b038084549260031b9316831b921b1916179055565b612b48565b91612281565b553880611af2565b6040516302cf3fb360e51b81526001600160a01b0384166004820152602490fd5b346103965760003660031901126103965760206001600160401b0360035416604051908152f35b346103965760003660031901126103965760206040517f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a68152f35b3461039657604036600319011261039657610764602435600435611c4f826105f5565b806000526000602052611c69600160406000200154612de1565b612dfa565b3461039657602036600319011261039657600435611c8b816107b3565b611c93612d8c565b63ffffffff811660005260066020526001600160401b03611cc060406000206001600160401b0390541690565b1615611d0957611cd2610870826125ee565b90611cdc82611fb5565b60028203611ced57610764906130e2565b61056b604051928392637d6bc46b60e11b8452600484016126da565b60405163418c05d760e11b815263ffffffff919091166004820152602490fd5b34610396576000366003190112610396576020604051600f8152f35b34610396576020366003190112610396576020600435611d64816105f5565b60018060a01b03809116600052600f8252600160406000200154161515604051908152f35b3461039657602036600319011261039657600435611da6816107b3565b611db26107f4826125d8565b6001600160401b03811615611e5357610493610428611dd09261261a565b3303611e3457611de2610870826125ee565b90611dec82611fb5565b600282141580611e20575b611e04576107649061311c565b61056b60405192839263febaa4cb60e01b8452600484016126da565b50611e2a82611fb5565b6003821415611df7565b60405163fe9b069560e01b815290819061056b90339060048401612afc565b60405163418c05d760e11b815263ffffffff83166004820152602490fd5b34610396576000366003190112610396576040517f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03168152602090f35b3461039657604036600319011261039657600435611ed3816105f5565b6024356001600160401b03811161039657611ef2903690600401610f51565b9190611efc612d37565b611f0583612c27565b9260005b818110611f875750507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316929050823b1561039657611f6a92600092836040518096819582946375ceb34160e01b845260048401612c6d565b03925af180156109d357611f7a57005b806109c76107649261264c565b80611fa4611f9b611124600194868861299a565b63ffffffff1690565b611fae8288612c59565b5201611f09565b600511156112fd57565b9060058210156112fd5752565b346103965760203660031901126103965763ffffffff600435611fee816107b3565b16600052600b602052602060ff6040600020541661200f6040518092611fbf565bf35b34610396576020806003193601126103965761202b61276b565b506004356000908152601082526040808220546001600160a01b03168252600f835280822081519261205c8461265f565b82519080835461206b81612379565b808552916001918083169081156120f957506001146120c5575b50505061033c958261209f600295946120b5940382612695565b865260018301546001600160a01b031690860152565b0154818301525191829182610a76565b92508483528783205b8284106120e65750505081018501858261209f612085565b80548585018a01529288019281016120ce565b60ff19168a870152505050151560051b820186019050858261209f612085565b346103965760003660031901126103965760206040516311e1a3008152f35b346103965760203660031901126103965763ffffffff60043561215a816107b3565b16600052600e60205261033c610c516040600020612837565b346103965760203660031901126103965763ffffffff600435612195816107b3565b600060206040516121a58161267a565b828152015216600052600d602052604080600020600182516121c68161267a565b60208354938483526001600160401b039384910154169101908152835192835251166020820152f35b356121f9816105f5565b90565b903590601e198136030182121561039657018035906001600160401b0382116103965760200191813603831361039657565b7f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc81526001600160a01b03909116602082015260400190565b6001600160a01b03166000908152600f6020526040902090565b6001600160a01b0316600090815260126020526040902090565b9060018060a01b0316600052602052604060002090565b80546001600160a01b0319166001600160a01b03909216919091179055565b634e487b7160e01b600052604160045260246000fd5b634e487b7160e01b600052603260045260246000fd5b60115481101561231857601160005260206000200190600090565b6122e7565b80548210156123185760005260206000200190600090565b60115490600160401b8210156123745760018201806011558210156123185760116000526123729160008051602061392f833981519152016122b2565b565b6122d1565b90600182811c921680156123a9575b602083101461239357565b634e487b7160e01b600052602260045260246000fd5b91607f1691612388565b916123cd9183549060031b91821b91600019901b19161790565b9055565b8181106123dc575050565b600081556001016123d1565b9190601f81116123f757505050565b612372926000526020600020906020601f840160051c83019310612423575b601f0160051c01906123d1565b9091508190612416565b9061243881806121fc565b906001600160401b0382116123745761245b826124558654612379565b866123e8565b600090601f83116001146124bf578260409360029593612492936000926124b4575b50508160011b916000199060031b1c19161790565b84555b6124ad6124a4602083016121ef565b600186016122b2565b0135910155565b01359050388061247d565b601f198316916124d486600052602060002090565b92815b818110612519575092600192859260409660029896106124ff575b505050811b018455612495565b0135600019600384901b60f8161c191690553880806124f2565b919360206001819287870135815501950192016124d7565b90918060409360208452816020850152848401376000828201840152601f01601f1916010190565b337f00000000000000000000000000000000000000000000000000000000000000006001600160a01b031614801591906125ca575b81156125bd575b506125a557630a85bd0160e11b90565b60405163ac35c5c360e01b8152336004820152602490fd5b9050601454141538612595565b60135460ff1615915061258e565b63ffffffff166000526006602052604060002090565b63ffffffff16600052600b602052604060002090565b63ffffffff16600052600c602052604060002090565b6001600160401b03166000526005602052604060002090565b6001600160401b03166000526008602052604060002090565b6001600160401b03811161237457604052565b606081019081106001600160401b0382111761237457604052565b604081019081106001600160401b0382111761237457604052565b90601f801991011681019081106001600160401b0382111761237457604052565b90816020910312610396575180151581036103965790565b6040513d6000823e3d90fd5b91602061237292949363ffffffff60408201961681520190611fbf565b634e487b7160e01b600052601160045260246000fd5b8054600082558061271c575050565b6123729160005260076020600020910160031c8101906123d1565b6001600160a01b0391821681529116602082015263ffffffff909116604082015260600190565b604051906123728261267a565b604051906127788261265f565b6000604083606081528260208201520152565b906040516127988161265f565b80926040516000908254916127ac83612379565b80835260209360019081811690811561281b57506001146127e7575b50506002928261209f604096946127e0940382612695565b0154910152565b60008681528581209093505b828410612808575050508101820182826127c8565b80548585018701529285019281016127f3565b60ff1916868601525050151560051b82018301905082826127c8565b9060408051809380549261285e612852858560209181520190565b92600052602060002090565b936000915b8160078401106128fe57506123729454918181106128e7575b8181106128cd575b8181106128b457818110610dc457818110610da957818110610d8e57818110610d735710610d6557500383612695565b604083901c63ffffffff16845292600190602090610df2565b602083811c63ffffffff1685529093600191019301612884565b63ffffffff8316845292600190602001930161287c565b93509160016101006008926129528854610ed563ffffffff6129278582851663ffffffff169052565b61293e60208285828901921c1663ffffffff169052565b63ffffffff838c1c821616858c0152610e7c565b01950191019093918693612863565b906001600160401b03166001600160401b0319825416179055565b60016001600160401b03602061237294805185550151169101612961565b91908110156123185760051b0190565b356121f9816107b3565b90600954821015612318576009600052600382901c7f6e1540171b6c0c960b71a7020d9f60077f6af931a8bbf590da0223dacf75c7af019160021b601c1690565b919091805483101561231857600052601c60206000208360031c019260021b1690565b60095490600160401b82101561237457612a3b82600161237294016009556129b4565b90919063ffffffff8084549260031b9316831b921b1916179055565b80549190600160401b8310156123745782612a3b916001612372950181556129f5565b909160406020928260208201602083525201929160005b828110612a9f575050505090565b90919293828060019263ffffffff8835612ab8816107b3565b16815201950193929101612a91565b63ffffffff90911681526001600160401b03909116602082015260400190565b9081602091031261039657516121f9816105f5565b63ffffffff90911681526001600160a01b03909116602082015260400190565b6001600160401b03809116908114612b345760010190565b6126f7565b600019810191908211612b3457565b9060018201809211612b3457565b634e487b7160e01b600052603160045260246000fd5b6011548015612bae5760001981810191808310156123185760116000819052910160008051602061392f8339815191520180546001600160a01b031916905555565b612b56565b6002600091612bc28154612379565b80612bd3575b508260018201550155565b601f8111600114612be957508281555b38612bc8565b8390828252612c07601f60208420920160051c8201600183016123d1565b81835555612be3565b6001600160401b0381116123745760051b60200190565b90612c3182612c10565b612c3e6040519182612695565b8281528092612c4f601f1991612c10565b0190602036910137565b80518210156123185760209160051b010190565b6001600160a01b03909116815260406020808301829052835191830182905260609092019282019160005b828110612ca6575050505090565b835185529381019392810192600101612c98565b7f9932ac90c712958ddf268e2164fb3d9392ce2e7e670a8ecda984ca525e159ca8600081815260205260ff612d0f337f03e77f01c603c5d3c66773fa0a943cc4fce9f0766f5dc58b9848d6559028f80361229b565b541615612d195750565b6044906040519063e2517d3f60e01b82523360048301526024820152fd5b7f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a6600081815260205260ff612d0f337f0781d7cac9c378efa22a7481e4d4d29704a680ddf504b3bc50b517700ee11e6c61229b565b7fc2979137d1774e40fe2638d355bf7a7b092be4c67f242aad1655e1e27f9df9cc600081815260205260ff612d0f337ff335f57b756ddd7e591b923d07203a74acc727c4bda262e47a8da634def041a661229b565b80600052600060205260ff612d0f33604060002061229b565b801580612e81575b80612e68575b612e4757612e1682826137de565b9182612e2157505090565b600091825260016020526040909120612e43916001600160a01b031690613879565b5090565b604051630d1ea59160e41b81526001600160a01b0383166004820152602490fd5b5080600052600160205260016040600020541115612e08565b5080600052600060205260ff612e9b83604060002061229b565b5416612e02565b6002805414612eb15760028055565b604051633ee5aeb560e01b8152600490fd5b906001600160401b03821690816000526008602052612ef68160406000209063ffffffff16600052602052604060002090565b54918215612fa6576000526007602052612f14604060002092612b39565b612f1e8354612b39565b808203612f68575b505081548015612bae57600093612f6593611630926000190190612f5f612f4d83836129f5565b63ffffffff82549160031b1b19169055565b55612633565b55565b612f9463ffffffff612f7d612f9e93876129f5565b90549060031b1c1692611b9684612a3b83896129f5565b9161163086612633565b553880612f26565b50505050565b63ffffffff90818116600052600a602052604060002054801561306c5760001992818401918211612b3457600954848101908111612b3457808303613026575b505050600954908115612bae57600092612f65920161300d612f4d826129b4565b60095563ffffffff16600052600a602052604060002090565b6130639161303661304c926129b4565b90549060031b1c1692611b9684612a3b836129b4565b9163ffffffff16600052600a602052604060002090565b55388080612fec565b505050565b63ffffffff1680600052600b602052604060002060ff19815416905560008051602061394f833981519152602060405160008152a2565b63ffffffff1680600052600b6020526040600020600160ff1982541617905560008051602061394f833981519152602060405160018152a2565b63ffffffff1680600052600b6020526040600020600360ff1982541617905560008051602061394f833981519152602060405160038152a2565b63ffffffff1680600052600b6020526040600020600460ff1982541617905560008051602061394f833981519152602060405160048152a2565b63ffffffff1680600052600b6020526040600020600260ff1982541617905560008051602061394f833981519152602060405160028152a2565b90816020910312610396575160048110156103965790565b600411156112fd57565b604051630d64d3e960e11b815263ffffffff9190911660048201526020816024817f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03165afa9081156109d357600091613241575b50613218816131a8565b6001811461323b578061322c6002926131a8565b1461323657600090565b600f90565b50602890565b613263915060203d602011613269575b61325b8183612695565b810190613190565b3861320e565b503d613251565b333360005260046020526001600160401b036040600020541691821561329257565b604051633f5962c360e21b8152600490fd5b604080516331a9108f60e11b815263ffffffff8316600482015290949391926001600160a01b039290916020816024817f000000000000000000000000000000000000000000000000000000000000000088165afa9081156109d35760009161344d575b5083309116036134305761331e6107f4856125d8565b6001600160401b03808416939116839003613413575061334061087085612604565b613349816112f3565b6133f657613359610870856125ee565b61336281611fb5565b600181036133d957507fff1f289f0e7892e81da535db1123fc2ae9bce8ce4b5398a36d1690eabcb75dbd61237295966133aa61339d87612604565b805460ff19166002179055565b51600281526001600160a01b0383166020820152919093169263ffffffff85169180604081015b0390a4613156565b8651630a48f29960e41b815290819061056b9087600484016126da565b855163091fa4d160e01b815263ffffffff85166004820152602490fd5b86516312a262b560e31b815290819061056b908760048401612ac7565b855163418c05d760e11b815263ffffffff85166004820152602490fd5b613466915060203d602011611853576118438183612695565b38613308565b604080516331a9108f60e11b815263ffffffff8316600482015290949391926001600160a01b039290916020816024817f000000000000000000000000000000000000000000000000000000000000000088165afa9081156109d35760009161359d575b508330911603613430576134e66107f4856125d8565b6001600160401b03808416939116839003613413575061350861087085612604565b613511816112f3565b6133f657613521610870856125ee565b61352a81611fb5565b600181036133d957507fff1f289f0e7892e81da535db1123fc2ae9bce8ce4b5398a36d1690eabcb75dbd612372959661357261356587612604565b805460ff19166001179055565b51600181526001600160a01b0383166020820152919093169263ffffffff85169180604081016133d1565b6135b6915060203d602011611853576118438183612695565b386134d0565b6040519060208083018160006301ffc9a760e01b95868452866024820152602481526135e78161265f565b51617530938685fa933d600051908661368c575b5085613682575b508461361f575b50505081613615575090565b6121f99150613710565b83945090600091839460405185810192835263ffffffff60e01b60248201526024815261364b8161265f565b5192fa60005190913d83613677575b50508161366d575b501590388080613609565b9050151538613662565b10159150388061365a565b1515945038613602565b8411159550386135fb565b6000908082528160205260ff6136b0846040852061229b565b541661370a57808252816020526136ca836040842061229b565b805460ff1916600117905533926001600160a01b0316917f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d9080a4600190565b50905090565b6000602091604051838101906301ffc9a760e01b82526305d5ad0760e41b6024820152602481526137408161265f565b5191617530fa6000513d82613761575b508161375a575090565b9050151590565b60201115915038613750565b60018101908260005281602052604060002054156000146137d6578054600160401b811015612374576137c16137aa82600187940185558461231d565b819391549060031b91821b91600019901b19161790565b90555491600052602052604060002055600190565b505050600090565b6000908082528160205260ff6137f7846040852061229b565b54161561370a5780825281602052613812836040842061229b565b805460ff1916905533926001600160a01b0316917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9080a4600190565b8054908115612bae5760001991820191613869838361231d565b909182549160031b1b1916905555565b6001810191806000528260205260406000205492831515600014613925576000199284840190858211612b34578054948501948511612b345760009585836138dc976138cd95036138e2575b50505061384f565b90600052602052604060002090565b55600190565b61390c613906916138f661391c948761231d565b90549060031b1c9283918761231d565b906123b3565b8590600052602052604060002090565b553880806138c5565b5050505060009056fe31ecc21a745e3968a04e9570e4425bc18fa8019c68028196b546d1669c200c680632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057aa2646970667358221220530896014f2ac60756eb1299f3710b3a367eebf9117a96847ab05d931d6f7c5464736f6c634300081800332f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d9932ac90c712958ddf268e2164fb3d9392ce2e7e670a8ecda984ca525e159ca89f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a61948e62cb88693562db3600e12aba035ba28da4a0626473ef28234bb89054073",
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
// Solidity: function codeData(uint32 code) view returns((bytes32,uint64))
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
// Solidity: function codeData(uint32 code) view returns((bytes32,uint64))
func (_ClueTreasury *ClueTreasurySession) CodeData(code uint32) (IClueTreasuryData, error) {
	return _ClueTreasury.Contract.CodeData(&_ClueTreasury.CallOpts, code)
}

// CodeData is a free data retrieval call binding the contract method 0xfd348248.
//
// Solidity: function codeData(uint32 code) view returns((bytes32,uint64))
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

// RegisterRouteCode is a paid mutator transaction binding the contract method 0x7aa5cc44.
//
// Solidity: function registerRouteCode(uint32 code, bytes32 routeChecksum, uint32[] staticCodes, bytes32[] staticChecksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) RegisterRouteCode(opts *bind.TransactOpts, code uint32, routeChecksum [32]byte, staticCodes []uint32, staticChecksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "registerRouteCode", code, routeChecksum, staticCodes, staticChecksums)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0x7aa5cc44.
//
// Solidity: function registerRouteCode(uint32 code, bytes32 routeChecksum, uint32[] staticCodes, bytes32[] staticChecksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) RegisterRouteCode(code uint32, routeChecksum [32]byte, staticCodes []uint32, staticChecksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterRouteCode(&_ClueTreasury.TransactOpts, code, routeChecksum, staticCodes, staticChecksums)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0x7aa5cc44.
//
// Solidity: function registerRouteCode(uint32 code, bytes32 routeChecksum, uint32[] staticCodes, bytes32[] staticChecksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) RegisterRouteCode(code uint32, routeChecksum [32]byte, staticCodes []uint32, staticChecksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterRouteCode(&_ClueTreasury.TransactOpts, code, routeChecksum, staticCodes, staticChecksums)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0xcc4f1df9.
//
// Solidity: function registerStaticCode(uint32 code, bytes32 checksum) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) RegisterStaticCode(opts *bind.TransactOpts, code uint32, checksum [32]byte) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "registerStaticCode", code, checksum)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0xcc4f1df9.
//
// Solidity: function registerStaticCode(uint32 code, bytes32 checksum) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) RegisterStaticCode(code uint32, checksum [32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterStaticCode(&_ClueTreasury.TransactOpts, code, checksum)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0xcc4f1df9.
//
// Solidity: function registerStaticCode(uint32 code, bytes32 checksum) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) RegisterStaticCode(code uint32, checksum [32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterStaticCode(&_ClueTreasury.TransactOpts, code, checksum)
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

// ClueTreasuryRouteStaticsLinkedIterator is returned from FilterRouteStaticsLinked and is used to iterate over the raw logs and unpacked data for RouteStaticsLinked events raised by the ClueTreasury contract.
type ClueTreasuryRouteStaticsLinkedIterator struct {
	Event *ClueTreasuryRouteStaticsLinked // Event containing the contract specifics and raw log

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
func (it *ClueTreasuryRouteStaticsLinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRouteStaticsLinked)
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
		it.Event = new(ClueTreasuryRouteStaticsLinked)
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
func (it *ClueTreasuryRouteStaticsLinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRouteStaticsLinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRouteStaticsLinked represents a RouteStaticsLinked event raised by the ClueTreasury contract.
type ClueTreasuryRouteStaticsLinked struct {
	RouteCode   uint32
	StaticCodes []uint32
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRouteStaticsLinked is a free log retrieval operation binding the contract event 0x8fe2950ffb9a0102739df92f94f69ddf2d3ec73b909ed45cb9df92263a99e090.
//
// Solidity: event RouteStaticsLinked(uint32 indexed routeCode, uint32[] staticCodes)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRouteStaticsLinked(opts *bind.FilterOpts, routeCode []uint32) (*ClueTreasuryRouteStaticsLinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RouteStaticsLinked", routeCodeRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRouteStaticsLinkedIterator{contract: _ClueTreasury.contract, event: "RouteStaticsLinked", logs: logs, sub: sub}, nil
}

// WatchRouteStaticsLinked is a free log subscription operation binding the contract event 0x8fe2950ffb9a0102739df92f94f69ddf2d3ec73b909ed45cb9df92263a99e090.
//
// Solidity: event RouteStaticsLinked(uint32 indexed routeCode, uint32[] staticCodes)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRouteStaticsLinked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRouteStaticsLinked, routeCode []uint32) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RouteStaticsLinked", routeCodeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRouteStaticsLinked)
				if err := _ClueTreasury.contract.UnpackLog(event, "RouteStaticsLinked", log); err != nil {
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

// ParseRouteStaticsLinked is a log parse operation binding the contract event 0x8fe2950ffb9a0102739df92f94f69ddf2d3ec73b909ed45cb9df92263a99e090.
//
// Solidity: event RouteStaticsLinked(uint32 indexed routeCode, uint32[] staticCodes)
func (_ClueTreasury *ClueTreasuryFilterer) ParseRouteStaticsLinked(log types.Log) (*ClueTreasuryRouteStaticsLinked, error) {
	event := new(ClueTreasuryRouteStaticsLinked)
	if err := _ClueTreasury.contract.UnpackLog(event, "RouteStaticsLinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
