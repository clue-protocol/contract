// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package registry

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

// ClueAccountsAccount is an auto generated low-level Go binding around an user-defined struct.
type ClueAccountsAccount struct {
	AccountHash [32]byte
	Leaf        [32]byte
	Position    uint64
}

// ClueAccountsAccountLeaf is an auto generated low-level Go binding around an user-defined struct.
type ClueAccountsAccountLeaf struct {
	AccountHash [32]byte
	Position    uint64
}

// ClueAccountsLeaf is an auto generated low-level Go binding around an user-defined struct.
type ClueAccountsLeaf struct {
	Exists   bool
	Leaf     [32]byte
	Position uint64
}

// ClueAccountsLeafProof is an auto generated low-level Go binding around an user-defined struct.
type ClueAccountsLeafProof struct {
	AccountHash [32]byte
	Position    uint64
	Siblings    [][32]byte
}

// ClueAccountsLeafRegistration is an auto generated low-level Go binding around an user-defined struct.
type ClueAccountsLeafRegistration struct {
	Leaf     [32]byte
	Position uint64
}

// ClueChainNetworkNetwork is an auto generated low-level Go binding around an user-defined struct.
type ClueChainNetworkNetwork struct {
	Registered bool
	Name       string
	Symbol     string
}

// ClueProviderLinkStatic is an auto generated low-level Go binding around an user-defined struct.
type ClueProviderLinkStatic struct {
	StaticCode  uint32
	D           uint32
	Capacity    uint32
	LinkedCount uint32
}

// ClueProviderRouteConfig is an auto generated low-level Go binding around an user-defined struct.
type ClueProviderRouteConfig struct {
	Code          uint32
	Name          string
	PartitionType uint8
	DomainStart   uint32
	DomainEnd     uint32
}

// ClueProviderStaticConfig is an auto generated low-level Go binding around an user-defined struct.
type ClueProviderStaticConfig struct {
	Code         uint32
	BaseName     string
	Network      string
	TokenSymbol  string
	TokenAddress []byte
}

// IClueRegistryChainRecord is an auto generated low-level Go binding around an user-defined struct.
type IClueRegistryChainRecord struct {
	Root               [32]byte
	Version            uint32
	ProviderCode       uint32
	CommitSequence     uint64
	SerialCount        uint64
	OrganisationSigner [32]byte
}

// IClueRegistryChainRegistry is an auto generated low-level Go binding around an user-defined struct.
type IClueRegistryChainRegistry struct {
	ProviderCode       uint32
	ProviderName       string
	ProviderType       uint8
	Root               [32]byte
	PrevRoot           [32]byte
	TotalAccountHash   [32]byte
	OrganisationSigner [32]byte
	Version            uint32
	PrevVersion        uint32
	Status             uint8
	CommitSequence     uint64
	CommitSequenceEnd  uint64
	UpdatedSerialCount uint32
	SerialCount        uint64
	InfectedBy         IClueRegistryInfectedBy
	ValidatorsID       []*big.Int
	ApprovalCount      uint32
	Required           uint32
	BlockNumber        uint64
	TimeStamp          uint64
}

// IClueRegistryInfectedBy is an auto generated low-level Go binding around an user-defined struct.
type IClueRegistryInfectedBy struct {
	RouteCode    uint32
	RouteVersion uint32
}

// IClueRegistryResolveResult is an auto generated low-level Go binding around an user-defined struct.
type IClueRegistryResolveResult struct {
	Root               [32]byte
	Version            uint64
	Position           uint64
	ProviderType       uint8
	OrganisationSigner [32]byte
}

// ClueRegistryMetaData contains all meta data concerning the ClueRegistry contract.
var ClueRegistryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIClueCode\",\"name\":\"clueCode_\",\"type\":\"address\"},{\"internalType\":\"contractIClueEntities\",\"name\":\"clueEntities_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"}],\"name\":\"AccountAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"}],\"name\":\"AccountLeafMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"AlreadyAuthorizer\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"AlreadyConfigured\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotVaulted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConstrictEmptyName\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"ConstrictInterfaceAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"ConstrictInterfaceNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictInterfaceNotSupported\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"ConstrictInvalidInterfaceId\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictMissingRole\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictRoleNotGranted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConstrictZeroAddress\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"}],\"name\":\"DuplicateAccountLeaf\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyLeaf\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyLeafBatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyUpdateBatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"}],\"name\":\"InvalidAccountPosition\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"expected\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"got\",\"type\":\"uint32\"}],\"name\":\"InvalidChainVersion\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"enumClueAccounts.LeafCheck\",\"name\":\"reason\",\"type\":\"uint8\"}],\"name\":\"InvalidLeaf\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidName\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidNetwork\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidNetworkName\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPartition\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint8\",\"name\":\"grade\",\"type\":\"uint8\"}],\"name\":\"InvalidRouteGrade\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidToken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"}],\"name\":\"LeafNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"NameTaken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"NetworkAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"NetworkNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"NoConfirmedRoot\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"NotAnAuthorizer\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotAuthorizer\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"}],\"name\":\"PositionOutOfRange\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"RegistryCodeNotVaulted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"RegistryDuplicateProviderCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"RegistryInvalidChainRecord\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint8\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"RegistryInvalidCodeStatus\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"RegistryInvalidOrganisationSigner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"RegistryOrganisationNotActive\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"RegistryProviderNotConfigured\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint8\",\"name\":\"expected\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"got\",\"type\":\"uint8\"}],\"name\":\"RegistryProviderTypeMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"}],\"name\":\"RouteNetworkAlreadyUsed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"RouteNotConfigured\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"}],\"name\":\"RouteOrganisationMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"linkId\",\"type\":\"uint256\"}],\"name\":\"StaticAlreadyLinked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"StaticNotConfigured\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"}],\"name\":\"StaticNotLinked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"UnauthorizedOrgRole\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"UnknownProviderCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UpdateBatchLengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAccountHash\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroLeaf\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"authorizer\",\"type\":\"address\"}],\"name\":\"AuthorizerAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"authorizer\",\"type\":\"address\"}],\"name\":\"AuthorizerRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"}],\"name\":\"ChainRecordArchived\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"}],\"name\":\"ChainRecordPruned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"}],\"name\":\"ChainUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ConstrictRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"ContractInterfaceRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"}],\"name\":\"LeafRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"nameHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"NetworkRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"enumClueProvider.ProviderType\",\"name\":\"providerType\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"orgId\",\"type\":\"uint256\"}],\"name\":\"ProviderConfigured\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"linkId\",\"type\":\"uint256\"}],\"name\":\"StaticLinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"linkId\",\"type\":\"uint256\"}],\"name\":\"StaticUnlinked\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"CHAIN_RECORD_WINDOW\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"addAuthorizer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"leaves\",\"type\":\"bytes32[]\"}],\"name\":\"areRegistered\",\"outputs\":[{\"internalType\":\"bool[]\",\"name\":\"results\",\"type\":\"bool[]\"},{\"internalType\":\"bool\",\"name\":\"allRegistered\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"chainOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"providerCode\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"providerName\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"providerType\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"prevRoot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"totalAccountHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"organisationSigner\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"prevVersion\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueRegistry.CommitStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint64\",\"name\":\"commitSequence\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"commitSequenceEnd\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"updatedSerialCount\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"serialCount\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"routeVersion\",\"type\":\"uint32\"}],\"internalType\":\"structIClueRegistry.InfectedBy\",\"name\":\"infectedBy\",\"type\":\"tuple\"},{\"internalType\":\"uint256[]\",\"name\":\"validatorsID\",\"type\":\"uint256[]\"},{\"internalType\":\"uint32\",\"name\":\"approvalCount\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"required\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"blockNumber\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"timeStamp\",\"type\":\"uint64\"}],\"internalType\":\"structIClueRegistry.ChainRegistry\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"}],\"name\":\"chainRecord\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"providerCode\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"commitSequence\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"serialCount\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"organisationSigner\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueRegistry.ChainRecord\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"clueCode\",\"outputs\":[{\"internalType\":\"contractIClueCode\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"clueEntities\",\"outputs\":[{\"internalType\":\"contractIClueEntities\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"}],\"name\":\"computeLeafHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"},{\"internalType\":\"bytes32[]\",\"name\":\"siblings\",\"type\":\"bytes32[]\"}],\"internalType\":\"structClueAccounts.LeafProof\",\"name\":\"proof\",\"type\":\"tuple\"}],\"name\":\"computeRoot\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"enumClueProvider.PartitionType\",\"name\":\"partitionType\",\"type\":\"uint8\"},{\"internalType\":\"uint32\",\"name\":\"domainStart\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"domainEnd\",\"type\":\"uint32\"}],\"internalType\":\"structClueProvider.RouteConfig\",\"name\":\"cfg\",\"type\":\"tuple\"}],\"name\":\"configureRouteCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"baseName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"tokenSymbol\",\"type\":\"string\"},{\"internalType\":\"bytes\",\"name\":\"tokenAddress\",\"type\":\"bytes\"}],\"internalType\":\"structClueProvider.StaticConfig\",\"name\":\"cfg\",\"type\":\"tuple\"}],\"name\":\"configureStaticCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantConstrictRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isAuthorizer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"isNetworkRegistered\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"}],\"name\":\"isRegistered\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"}],\"name\":\"linkOfStatic\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"linkId\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"}],\"name\":\"linkStaticToRoute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"networkCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"}],\"name\":\"networkOf\",\"outputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"registered\",\"type\":\"bool\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"}],\"internalType\":\"structClueChainNetwork.Network\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nextLinkId\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"}],\"internalType\":\"structClueAccounts.AccountLeaf[]\",\"name\":\"accounts\",\"type\":\"tuple[]\"}],\"name\":\"registerAccounts\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"}],\"name\":\"registerLeaf\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"}],\"internalType\":\"structClueAccounts.LeafRegistration[]\",\"name\":\"leaves\",\"type\":\"tuple[]\"}],\"name\":\"registerLeaves\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"sym\",\"type\":\"string\"}],\"name\":\"registerNetwork\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"nameHash\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"}],\"name\":\"registeredLeaf\",\"outputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"exists\",\"type\":\"bool\"},{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"}],\"internalType\":\"structClueAccounts.Leaf\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"}],\"name\":\"requireRegistered\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"bytes\",\"name\":\"leaf\",\"type\":\"bytes\"}],\"name\":\"resolve\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"},{\"internalType\":\"uint8\",\"name\":\"providerType\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"organisationSigner\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueRegistry.ResolveResult\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeAuthorizer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeConstrictRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"}],\"name\":\"serialOfPosition\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"}],\"name\":\"staticLinkOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"d\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"capacity\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"linkedCount\",\"type\":\"uint32\"}],\"internalType\":\"structClueProvider.LinkStatic\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"id\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"}],\"name\":\"unlinkStaticFromRoute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"providerCode\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"providerName\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"providerType\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"prevRoot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"totalAccountHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"organisationSigner\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"prevVersion\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueRegistry.CommitStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint64\",\"name\":\"commitSequence\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"commitSequenceEnd\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"updatedSerialCount\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"serialCount\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"routeVersion\",\"type\":\"uint32\"}],\"internalType\":\"structIClueRegistry.InfectedBy\",\"name\":\"infectedBy\",\"type\":\"tuple\"},{\"internalType\":\"uint256[]\",\"name\":\"validatorsID\",\"type\":\"uint256[]\"},{\"internalType\":\"uint32\",\"name\":\"approvalCount\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"required\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"blockNumber\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"timeStamp\",\"type\":\"uint64\"}],\"internalType\":\"structIClueRegistry.ChainRegistry\",\"name\":\"chain\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"}],\"internalType\":\"structClueAccounts.Account[]\",\"name\":\"accounts\",\"type\":\"tuple[]\"}],\"name\":\"update\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"providerCode\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"providerName\",\"type\":\"string\"},{\"internalType\":\"uint8\",\"name\":\"providerType\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"prevRoot\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"totalAccountHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"organisationSigner\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"prevVersion\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueRegistry.CommitStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"uint64\",\"name\":\"commitSequence\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"commitSequenceEnd\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"updatedSerialCount\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"serialCount\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"routeVersion\",\"type\":\"uint32\"}],\"internalType\":\"structIClueRegistry.InfectedBy\",\"name\":\"infectedBy\",\"type\":\"tuple\"},{\"internalType\":\"uint256[]\",\"name\":\"validatorsID\",\"type\":\"uint256[]\"},{\"internalType\":\"uint32\",\"name\":\"approvalCount\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"required\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"blockNumber\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"timeStamp\",\"type\":\"uint64\"}],\"internalType\":\"structIClueRegistry.ChainRegistry[]\",\"name\":\"chains\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"leaf\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"}],\"internalType\":\"structClueAccounts.Account[][]\",\"name\":\"accounts\",\"type\":\"tuple[][]\"}],\"name\":\"updateBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"},{\"internalType\":\"bytes32[]\",\"name\":\"siblings\",\"type\":\"bytes32[]\"}],\"internalType\":\"structClueAccounts.LeafProof\",\"name\":\"proof\",\"type\":\"tuple\"}],\"name\":\"validateLeaf\",\"outputs\":[{\"internalType\":\"enumClueAccounts.LeafCheck\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"root\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"accountHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"position\",\"type\":\"uint64\"},{\"internalType\":\"bytes32[]\",\"name\":\"siblings\",\"type\":\"bytes32[]\"}],\"internalType\":\"structClueAccounts.LeafProof[]\",\"name\":\"proofs\",\"type\":\"tuple[]\"}],\"name\":\"validateLeafProofs\",\"outputs\":[{\"internalType\":\"enumClueAccounts.LeafCheck[]\",\"name\":\"results\",\"type\":\"uint8[]\"},{\"internalType\":\"bool\",\"name\":\"allValid\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60c0346200026f576200578b906001600160401b0390601f1938849003601f81018216830190838210858311176200027457808491604097889485528339810103126200026f578151926001600160a01b0380851685036200026f5760208094015181811681036200026f573315620002575760008054336001600160a01b03198216811783559193167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e08480a3338252600185528682209560ff1996600188825416179055337f7524446aaeec02f26d4b8114b6dbced23489ef2b06e64ff29c15e0d852a75a2e8480a2600880546001600160401b031916600117905560805260a0528551918287019081118382101762000243578652600b82526a24a1b63ab2a0b731b437b960a91b8483015263fe5b7d8f60e01b94858252600e855260ff87832054166200022b57938692948683959352600e8252600184862091825416179055825193818552855191828187015281965b838810620002125750508482018401527f74e70808afaa5c2676329d083dea7412982d9f92f570e6e2f7117d0e406854939450601f011682018290030190a25161550090816200028b82396080518181816113de0152818161215e0152818161296201528181613e4701526145f7015260a05181818161069b0152818161147501528181611ebd015281816121f5015281816128f601526146df0152f35b8781018201518888018b01529681019689955062000174565b865163fb6b2a0d60e01b815260048101879052602490fd5b634e487b7160e01b82526041600452602482fd5b8651631e4fbdf760e01b815260006004820152602490fd5b600080fd5b634e487b7160e01b600052604160045260246000fdfe6080604052600436101561001257600080fd5b60003560e01c806301ffc9a71461029757806309bd3c79146102925780630a3e3cca1461028d578063113eee561461028857806319942ae7146102835780631c91dd351461027e57806327258b221461027957806332f3b75c146102745780633bbbf8961461026f5780634131f5941461026a57806341cbe9d31461026557806342a6813014610260578063457a824f1461025b57806346e7ccac146102565780634a4666c1146102515780634adde8aa1461024c5780635b5736f91461024757806363bf47801461024257806363d039751461023d57806366e642f91461023857806368062ac1146102335780636ce8edce1461022e578063715018a6146102295780637333f2ad146102245780638218e3321461021f5780638da5cb5b1461021a578063a3578e3b14610215578063a3b1f74514610210578063b2f17efe1461020b578063bb03fd8b14610206578063bfa7032814610201578063c104636d146101fc578063c73755de146101f7578063ce218ee2146101f2578063d3a83638146101ed578063e1059440146101e8578063e5a46e45146101e3578063ea8db944146101de578063eb04aca2146101d95763f2fde38b146101d457600080fd5b612b2a565b612a0c565b612991565b61294c565b612925565b6128e0565b61286c565b6127d1565b61270b565b612633565b6125f9565b612491565b612145565b612084565b61205b565b611e5d565b611da7565b611cf2565b611cb3565b611c78565b611b59565b611a49565b6118d7565b611808565b6113c5565b6112f6565b6112b7565b611099565b610fbd565b610e42565b610dea565b610d17565b610aad565b610a7c565b610a41565b6109c8565b61061e565b6105cc565b610575565b6102b8565b600435906001600160e01b0319821682036102b357565b600080fd5b346102b35760203660031901126102b35760206001600160e01b03196102dc61029c565b1663f0cd76fb60e01b81149081156102fa575b506040519015158152f35b6301ffc9a760e01b149050386102ef565b634e487b7160e01b600052604160045260246000fd5b606081019081106001600160401b0382111761033c57604052565b61030b565b60c081019081106001600160401b0382111761033c57604052565b608081019081106001600160401b0382111761033c57604052565b604081019081106001600160401b0382111761033c57604052565b6001600160401b03811161033c57604052565b90601f801991011681019081106001600160401b0382111761033c57604052565b604051906103d38261035c565b565b6040519061028082018281106001600160401b0382111761033c57604052565b6040519060a082018281106001600160401b0382111761033c57604052565b6040519061012082018281106001600160401b0382111761033c57604052565b604051906103d382610321565b6040519060e082018281106001600160401b0382111761033c57604052565b604051906103d382610341565b6001600160401b038116036102b357565b6001600160401b03811161033c5760051b60200190565b9080601f830112156102b35760209082356104af8161047e565b936104bd60405195866103a5565b81855260208086019260051b8201019283116102b357602001905b8282106104e6575050505090565b813581529083019083016104d8565b91906060838203126102b3576040519061050e82610321565b81938035835260208101356105228161046d565b60208401526040810135916001600160401b0383116102b3576040926105489201610495565b910152565b634e487b7160e01b600052602160045260246000fd5b9060078210156105705752565b61054d565b346102b35760403660031901126102b3576024356001600160401b0381116102b3576105b26105aa60209236906004016104f5565b6004356136e4565b6105bf6040518092610563565bf35b60009103126102b357565b346102b35760003660031901126102b3576020604051600a8152f35b63ffffffff8116036102b357565b60409060031901126102b35760043561060e816105e8565b9060243561061b816105e8565b90565b346102b35761062c366105f6565b61063582611c20565b90610648610644835460ff1690565b1590565b6109aa5761065581611c36565b92610664610644855460ff1690565b61098c576001830154600185015481036109655760405163852e86ab60e01b815260208180610697338660048401612bca565b03817f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03165afa90811561096057600091610931575b501561091257506106e482611c4c565b54806108ec57506107058163ffffffff16600052600d602052604060002090565b9261072861072160038701958654600052602052604060002090565b5460ff1690565b6108c9576006810194855495861561084a575b509061078c61075d61075760086107b295015463ffffffff1690565b92613769565b61077f6107686103c6565b63ffffffff881681529363ffffffff166020850152565b63ffffffff166040830152565b600060608201526107ad8463ffffffff16600052600b602052604060002090565b612d65565b6108226108156107cc866000526009602052604060002090565b94866107ea63ffffffff966107e4888216809a6143e8565b50611c4c565b556108058463ffffffff16600052600d602052604060002090565b9054600052602052604060002090565b805460ff19166001179055565b167f69907c453f7f4fdf26da0ac87867fd7babfb8bc1ed97c30689bf96165f7af6ff600080a4005b95509061078c61075d61075760086107b2956001600160401b0361087583546001600160401b031690565b61089d61088182612d18565b6001600160401b03166001600160401b03196008541617600855565b16809b556108be886108b98d600052600a602052604060002090565b612d30565b94955050505061073b565b604051639ccca06b60e01b8152806108e8600588018560048401612ce5565b0390fd5b604051632ac53e2b60e01b815263ffffffff841660048201526024810191909152604490fd5b604051636a2ec10960e01b81529081906108e890339060048401612bca565b610953915060203d602011610959575b61094b81836103a5565b810190612bb2565b386106d4565b503d610941565b612c09565b506040516306bfb9e960e21b815263ffffffff918216600482015291166024820152604490fd5b60405163ee7bde1160e01b815263ffffffff83166004820152602490fd5b604051638184145760e01b815263ffffffff84166004820152602490fd5b346102b35760003660031901126102b3576020600454604051908152f35b9181601f840112156102b3578235916001600160401b0383116102b357602083818601950101116102b357565b60206003198201126102b357600435906001600160401b0382116102b357610a3d916004016109e6565b9091565b346102b357610a58610a5236610a13565b90613830565b602081519101206000526003602052602060ff604060002054166040519015158152f35b346102b35760203660031901126102b3576004356000526002602052602060ff604060002054166040519015158152f35b346102b35760203660031901126102b357610ac960043561397b565b005b60005b838110610ade5750506000910152565b8181015183820152602001610ace565b90602091610b0781518092818552858086019101610acb565b601f01601f1916010190565b6002111561057057565b90610b2782610b13565b52565b90815180825260208080930193019160005b828110610b4a575050505090565b835185529381019392810192600101610b3c565b61061b9060208152610b7960208201845163ffffffff169052565b6020830151610b966102a0918260408501526102c0840190610aee565b604085015160ff16606084015260608501516080840152608085015160a084015260a085015160c084015260c085015160e0840152610cba60e0860151610be8610100918287019063ffffffff169052565b860151610c00610120918287019063ffffffff169052565b860151610c136101409182870190610b1d565b860151610c2e61016091828701906001600160401b03169052565b860151610c4961018091828701906001600160401b03169052565b860151610c616101a0918287019063ffffffff169052565b860151610c7c6101c091828701906001600160401b03169052565b860151610ca26101e091828701906020908163ffffffff91828151168552015116910152565b8601519161022092601f198683030184870152610b2a565b94610d0761020082015192610cda610240948588019063ffffffff169052565b82015192610cf3610260948588019063ffffffff169052565b8201516001600160401b0316610280860152565b01516001600160401b0316910152565b346102b35760203660031901126102b357610de6610dda610dd5600435610d3d816105e8565b610d456103d5565b610260600091828152606060208201528260408201528260608201528260808201528260a08201528260c08201528260e08201528261010082015282610120820152826101408201528261016082015282610180820152826101a0820152610dab612dc3565b6101c082015260606101e08201528261020082015282610220820152826102408201520152611c62565b612e76565b60405191829182610b5e565b0390f35b346102b35760403660031901126102b357602435610e078161046d565b33600052600160205260ff6040600020541615610e2a57610ac9906004356139ad565b604051630a4267c160e21b8152336004820152602490fd5b346102b357610de6610e53366105f6565b6002610eaf6040928360a08151610e6981610341565b60009181838093528260208201528285820152826060820152826080820152015263ffffffff80971681526011602052209063ffffffff16600052602052604060002090565b610f12835194610ebe86610341565b8254865260018301549080821660208801528160201c16858701526001600160401b0390610efc8282881c1660608901906001600160401b03169052565b60801c1660808601906001600160401b03169052565b015460a0830152519182918291909160a08060c083019480518452602081015163ffffffff8091166020860152604082015116604085015260608101516001600160401b03809116606086015260808201511660808501520151910152565b9060206003198301126102b3576004356001600160401b03928382116102b357806023830112156102b35781600401359384116102b35760248460061b830101116102b3576024019190565b346102b357610fcb36610f71565b9033600052600191602090600160205260409260ff6040600020541615610e2a57610ff7913691613022565b9081519261100484614459565b60005b84811061101057005b61101a8185613522565b515115611088578061108161105e6001600160401b038661103c8b968a613522565b5101511661104a8489613522565b51519060c01b600052600852602860002090565b61107b8661106c858a613522565b5101516001600160401b031690565b906139ad565b5001611007565b815163725701f560e01b8152600490fd5b346102b3576040806003193601126102b3576004356110b7816105e8565b6024356001600160401b0381116102b3576110d69036906004016109e6565b9290916110e161309e565b506110eb81611c62565b9363ffffffff9081611101875463ffffffff1690565b161561125457600786015492600160ff85871c1661111e81610b13565b1480159061124a575b801561123e575b61121f5750946111c86111d2926111b9611188600261117a61116a8c61115f61115a610de69f8f613a8f565b61397b565b60038901549c613a8f565b6000526002602052604060002090565b01546001600160401b031690565b916006611199600287015460ff1690565b950154966111a56103f5565b998a52166001600160401b03166020890152565b6001600160401b031686860152565b60ff166060850152565b6080830152519182918291909160808060a08301948051845260208101516001600160401b038091166020860152604082015116604085015260ff60608201511660608501520151910152565b845163051a387360e41b815263ffffffff919091166004820152602490fd5b5060038701541561112e565b5082841615611127565b83516001620d7e7d60e41b0319815263ffffffff84166004820152602490fd5b600435906001600160a01b03821682036102b357565b602435906001600160a01b03821682036102b357565b9060018060a01b0316600052602052604060002090565b346102b35760203660031901126102b3576001600160a01b036112d8611274565b166000526001602052602060ff604060002054166040519015158152f35b346102b35760203660031901126102b35761130f611274565b611317613acb565b6001600160a01b031660008181526001602052604081205490919060ff1661137c57808252600160205261135560408320600160ff19825416179055565b7f7524446aaeec02f26d4b8114b6dbced23489ef2b06e64ff29c15e0d852a75a2e8280a280f35b60249060405190634acd53a760e11b82526004820152fd5b600319906020818301126102b357600435916001600160401b0383116102b3578260a0920301126102b35760040190565b346102b3576113d336611394565b6001600160a01b03907f00000000000000000000000000000000000000000000000000000000000000008216611408826130d9565b91604093845192633ac3a9df60e11b84526020918285806114386004998a830163ffffffff909116815260200190565b0381855afa948515610960576000956117d9575b5084156117aa57828751809263852e86ab60e01b82528180611471338b8d8401612bca565b03917f0000000000000000000000000000000000000000000000000000000000000000165afa9081156109605760009161178d575b501561176e576114c06107216114bb856130d9565b611c36565b8015611754575b61172557816114fe916114d9856130d9565b9088518080958194630d64d3e960e11b83528b830163ffffffff909116815260200190565b03915afa908115610960576000916116f8575b508583019061153261152d611526848761310a565b3691613157565b613af7565b8381519101207fb72bd9169e5731cecf365f3aced3ec60a622c3d382d245b60556ef9bd2e4358381146116e857606085019661156e888761310a565b1590506116cf5761158561152d6115268a8961310a565b50611593608087018761310a565b9050156116c157505b6115a88585018661310a565b6115b2858861310a565b916115bc9361318e565b96876115c7876130d9565b906115d191613c31565b936115dc908761310a565b916115e7908861310a565b919092608089016115f8908a61310a565b95909661160490613c9b565b978b61160e610414565b600181529a8b01528d8a015260608901528a6080890152369061163092613157565b60a0870152369061164092613157565b60c0850152369061165092613157565b60e083015263ffffffff1661010082015261166a826130d9565b61167390611c36565b9061167d916133ba565b611686906130d9565b63ffffffff16925191829161169b9183613459565b037fc4640931b6a7e07d443ae4c339e3fe0a51f98497f7c98ca343cb8b8f76db588091a2005b885163c1ab6dc160e01b8152fd5b6116dc608087018761310a565b90506116c1575061159c565b87516386eab41b60e01b81528790fd5b6117189150823d841161171e575b61171081836103a5565b8101906130f2565b38611511565b503d611706565b85856108e8611733866130d9565b9251635e7e65bd60e01b8152928392830163ffffffff909116815260200190565b50611769610721611764856130d9565b611c20565b6114c7565b50508351636a2ec10960e01b81529283926108e8925033918401612bca565b6117a49150833d85116109595761094b81836103a5565b386114a6565b86866108e86117b8876130d9565b925163418c05d760e11b8152928392830163ffffffff909116815260200190565b6117fa919550833d8511611801575b6117f281836103a5565b8101906130e3565b933861144c565b503d6117e8565b346102b35760203660031901126102b357610de66040600081805161182c81610321565b8281528260208201520152600435600052600260205280600020906001600160401b03600282519361185d85610321565b60ff815416151585526001810154602086015201541681830152519182918291909160406001600160401b0381606084019580511515855260208101516020860152015116910152565b9181601f840112156102b3578235916001600160401b0383116102b3576020808501948460051b0101116102b357565b346102b3576040806003193601126102b3576001600160401b03600480358281116102b35761190990369083016118a7565b90926024359081116102b35761192290369084016118a7565b909163fe5b7d8f60e01b95600096808852600f60205260ff61194633848b206112a0565b541615611a2d57508115611a1f57828203611a1057865b828110611968578780f35b875b81811061199a575080611994611983600193868b6134b6565b61198e83888a6134de565b91613d6d565b0161195d565b8763ffffffff6119cd6119c46119b986896119be6119b989838a6134b6565b6130d9565b966134b6565b63ffffffff1690565b9116146119dc5760010161196a565b506108e86119ef6119b98893868b6134b6565b92516389fb835960e01b8152928392830163ffffffff909116815260200190565b516322f0604560e11b81528490fd5b5162aea36d60e81b81528490fd5b8590604492519163635440b160e11b8352820152336024820152fd5b346102b35760403660031901126102b357611a6261029c565b611a6a61128a565b611a72613acb565b63ffffffff60e01b821690600092828452600f60205260ff611a9783604087206112a0565b541615611af25750818352600f602052611ac1611ab782604086206112a0565b805460ff19169055565b6001600160a01b0316907f4713dc2526db861401ffcfcc9666e6761241d332c0d7510f6b47edf41f775d2d8380a380f35b6108e860405192839263125deb9b60e31b84526004840161347c565b9092919260408201604083528151809152606083019060208093019260005b828110611b435750505060209150931515910152565b8451151584529381019392810192600101611b2d565b346102b3576020806003193601126102b3576004356001600160401b0381116102b357611b8a903690600401610495565b908151611b968161047e565b91604090611ba760405194856103a5565b828452601f19611bb68461047e565b013660208601378215159460005b848110611bda5760405180610de6898983611b0e565b611be48183613522565b516000526002835260ff846000205416611c0981611c02848a613522565b9015159052565b15611c17575b600101611bc4565b60009650611c0f565b63ffffffff166000526006602052604060002090565b63ffffffff166000526005602052604060002090565b63ffffffff16600052600c602052604060002090565b63ffffffff166000526010602052604060002090565b346102b35760203660031901126102b35763ffffffff600435611c9a816105e8565b16600052600c6020526020604060002054604051908152f35b346102b35760403660031901126102b3576020611cea600435611cd58161046d565b6024359060c01b600052600852602860002090565b604051908152f35b346102b357600080600319360112611d4d57611d0c613acb565b80546001600160a01b03198116825581906001600160a01b03167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e08280a380f35b80fd5b9092919260408201604083528151809152606083019060208093019260005b828110611d855750505060209150931515910152565b909192828082611d986001948951610563565b01950191019392919093611d6f565b346102b35760403660031901126102b3576001600160401b03602480358281116102b357366023820112156102b357806004013591611de58361047e565b92611df360405194856103a5565b8084526020946024602086019260051b850101933685116102b35760248101925b858410611e3757611e2787600435614099565b90610de660405192839283611d50565b83358381116102b3578891611e5283928836918701016104f5565b815201930192611e14565b346102b35760203660031901126102b357600435611e7a816105e8565b611e8381611c4c565b5490811561203b57611e9481611c36565b90600182015460405163852e86ab60e01b815260208180611eb9338660048401612bca565b03817f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03165afa9081156109605760009161201c575b50156109125750611f1e611f1484600052600a602052604060002090565b5463ffffffff1690565b611fa1611ab7611f38866000526009602052604060002090565b946000611f7363ffffffff96611f51888216809a6151c2565b5082611f6d8263ffffffff16600052600b602052604060002090565b55611c4c565b556003611f908563ffffffff16600052600d602052604060002090565b910154600052602052604060002090565b611fb5846000526009602052604060002090565b5415611fe4575b167fd7a3aa8460446f51145101bfcd89a42be9abc51c70fef18d7b104daedd780061600080a4005b612008611ffb85600052600a602052604060002090565b805463ffffffff19169055565b6000600661201583611c20565b0155611fbc565b612035915060203d6020116109595761094b81836103a5565b38611ef6565b60405163130eef2d60e21b815263ffffffff919091166004820152602490fd5b346102b35760003660031901126102b3576000546040516001600160a01b039091168152602090f35b346102b35760203660031901126102b357610de66004356120a4816105e8565b604080606081516120b48161035c565b60009181838093528260208201528285820152015263ffffffff8094168152600b60205220918151926120e68461035c565b548181168452818160201c1660208501528181841c168385015260601c1660608301525191829182919091606060808201938163ffffffff91828151168552826020820151166020860152826040820151166040860152015116910152565b346102b35761215336611394565b6001600160a01b03907f00000000000000000000000000000000000000000000000000000000000000008216612188826130d9565b91604093845192633ac3a9df60e11b84526020918285806121b86004998a830163ffffffff909116815260200190565b0381855afa94851561096057600095612472575b5084156117aa57828751809263852e86ab60e01b825281806121f1338b8d8401612bca565b03917f0000000000000000000000000000000000000000000000000000000000000000165afa90811561096057600091612455575b501561176e5761223b6107216114bb856130d9565b8015612440575b61172557938161227b9495612256856130d9565b9088518080988194630d64d3e960e11b835287830163ffffffff909116815260200190565b03915afa93841561096057600094612421575b5061229884613536565b600384146123df5750848201926122ae84613554565b9360608401916122bd836130d9565b9560808601966122cc886130d9565b906122d692614117565b6122df856130d9565b95848601966122ee888861310a565b36906122f992613157565b61230291613c31565b61230c888861310a565b92909361231890614171565b9461232290613554565b9561232c906130d9565b90612336906130d9565b9061233f610434565b9661234a908861355e565b63ffffffff168688015263ffffffff16858b015288612367610441565b600181529687015289860152369061237e92613157565b606084015263ffffffff16608083015260a0820152600060c08201526123a3826130d9565b6123ac90611c20565b906123b691613567565b6123bf816130d9565b916123c99161310a565b93519263ffffffff8493169461169b9284613641565b85906108e8856123ee866130d9565b936123f882613536565b5163d155266560e01b815263ffffffff90941692840192835260ff166020830152829160400190565b612439919450823d841161171e5761171081836103a5565b923861228e565b50612450610721611764856130d9565b612242565b61246c9150833d85116109595761094b81836103a5565b38612226565b61248a919550833d8511611801576117f281836103a5565b93386121cc565b346102b3576040806003193601126102b35760048035916001600160401b03928381116102b3576124c590369084016109e6565b90936024359081116102b3576124de90369085016109e6565b93909333600052600160205260ff846000205416156125e3576125018387613830565b60208151910120948560005260036020526125218560002060ff90541690565b6125c657956125a76125a27f961e1df06e00267f4b44cf03c0abbc880d2fa42ad70075750bda44fac87aaf609461259c89979561257f610de69c612563610434565b6001815292612573368b8b613157565b60208501523691613157565b8a820152612597896000526003602052604060002090565b6141a9565b546142b9565b600455565b6125b5855192839283613660565b0390a2519081529081906020820190565b505091516338c2b3ef60e11b8152938493506108e8928401613660565b8351630a4267c160e21b81523381840152602490fd5b346102b35760203660031901126102b3576004356001600160401b0381116102b357611cea61262e60209236906004016104f5565b6142c8565b346102b35760203660031901126102b35761264c611274565b612654613acb565b6001600160a01b031660008181526001602052604081205490919060ff16156126b257808252600160205260408220805460ff191690557f903496aaee8e2d4be6666f08cd54fe3cd22dda3c1323a07261835b0eb9508aaf8280a280f35b60249060405190637796e9ab60e11b82526004820152fd5b9061061b916020815281511515602082015260406126f660208401516060838501526080840190610aee565b920151906060601f1982850301910152610aee565b346102b35761271936610a13565b906040606081805161272a81610321565b6000815282602082015201526127408383613830565b602081519101206000526003602052806000209260ff8454161592836127b657505060026127a8610de69483519461277786610321565b15855283516127948161278d8160018601612c4f565b03826103a5565b602086015261278d84518094819301612c4f565b8183015251918291826126ca565b6108e88351928392634304d09360e11b845260048401613660565b346102b3576127df36610f71565b600091338352600191602091600160205260ff60408620541615610e2a57612808913691613022565b839080519261281684614459565b855b848110612823578680f35b80612851612832889386613522565b51516001600160401b03856128478589613522565b51015116906139ad565b61285c575b01612818565b93612866906142b9565b93612856565b346102b3576003196040368201126102b357600435906001600160401b03908183116102b3576102a09083360301126102b357602435918183116102b357366023840112156102b35782600401359182116102b35736602460608402850101116102b3576024610ac9930190600401613671565b346102b35760003660031901126102b3576040517f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03168152602090f35b346102b35760003660031901126102b35760206001600160401b0360085416604051908152f35b346102b35760003660031901126102b3576040517f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03168152602090f35b346102b35760203660031901126102b3576004356129ae8161046d565b6129b78161435d565b156129ea5763069f6bc66001600160401b03809216019081116129e55760209063ffffffff60405191168152f35b612d02565b60405163728b89f560e01b81526001600160401b039091166004820152602490fd5b346102b35760403660031901126102b357612a2561029c565b612a2d61128a565b90612a36613acb565b6001600160a01b038216918215612b1857612a6a6106446107218463ffffffff60e01b16600052600e602052604060002090565b612af657612a7b6106448383615277565b612ad957610815612aa891612aa38463ffffffff60e01b16600052600f602052604060002090565b6112a0565b6001600160e01b0319167f5f696a96225b3473fae034665456d136492127698c991a5f1172f17bedd4124d600080a3005b6040516369d68c7360e01b81529182916108e8916004840161347c565b604051631c3b5ba360e31b81526001600160e01b031983166004820152602490fd5b604051630de75ebb60e41b8152600490fd5b346102b35760203660031901126102b357612b43611274565b612b4b613acb565b6001600160a01b039081168015612b9957600080546001600160a01b03198116831782559092167f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e08380a380f35b604051631e4fbdf760e01b815260006004820152602490fd5b908160209103126102b3575180151581036102b35790565b9081527f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc60208201526001600160a01b03909116604082015260600190565b6040513d6000823e3d90fd5b90600182811c92168015612c45575b6020831014612c2f57565b634e487b7160e01b600052602260045260246000fd5b91607f1691612c24565b805460009392612c5e82612c15565b91828252602093600191600181169081600014612cc65750600114612c85575b5050505050565b90939495506000929192528360002092846000945b838610612cb257505050500101903880808080612c7e565b805485870183015294019385908201612c9a565b60ff19168685015250505090151560051b010191503880808080612c7e565b60409063ffffffff61061b94931681528160208201520190612c4f565b634e487b7160e01b600052601160045260246000fd5b6001600160401b038091169081146129e55760010190565b9063ffffffff1663ffffffff19825416179055565b9063ffffffff60201b82549160201b169063ffffffff60201b1916179055565b90612d8763ffffffff612d7b8184511685612d30565b60208301511683612d45565b604081810151835460609384015167ffffffffffffffff60401b199091169190921b63ffffffff60401b1617911b63ffffffff60601b16179055565b60405190612dd082610377565b60006020838281520152565b906103d3612df09260405193848092612c4f565b03836103a5565b610b2782610b13565b90604051612e0d81610377565b602081935463ffffffff908181168452821c16910152565b90604051918281549182825260209260208301916000526020600020936000905b828210612e5c575050506103d3925003836103a5565b855484526001958601958895509381019390910190612e46565b906103d3612e826103d5565b92612e9e612e94825463ffffffff1690565b63ffffffff168552565b612eaa60018201612ddc565b6020850152612eca612ec0600283015460ff1690565b60ff166040860152565b6003810154606085015260048101546080850152600581015460a0850152600681015460c0850152600781015463ffffffff80821660e0870152602082901c81166101008701529091612ff590600b90612f2f604086901c60ff166101208a01612df7565b612f82846001600160401b0396612f58888260481c166101408d01906001600160401b03169052565b6001600160401b03608882901c8916166101608c015260c81c166101808a019063ffffffff169052565b612faa612f9960088301546001600160401b031690565b6001600160401b03166101a08a0152565b612fb660098201612e00565b6101c0890152612fc8600a8201612e25565b6101e0890152015463ffffffff83821616610200880152918260201c1661022087019063ffffffff169052565b6001600160401b03604082901c83161661024086015260801c166102608401906001600160401b03169052565b92919261302e8261047e565b60409261303e60405192836103a5565b819581835260208093019160061b8401938185116102b357915b84831061306757505050505050565b85838303126102b357838691825161307e81610377565b853581528286013561308f8161046d565b83820152815201920191613058565b6040519060a082018281106001600160401b0382111761033c5760405260006080838281528260208201528260408201528260608201520152565b3561061b816105e8565b908160209103126102b3575190565b908160209103126102b3575160048110156102b35790565b903590601e19813603018212156102b357018035906001600160401b0382116102b3576020019181360383136102b357565b6001600160401b03811161033c57601f01601f191660200190565b9291926131638261313c565b9161317160405193846103a5565b8294818452818301116102b3578281602093846000960137010152565b60219194936103d39381876040519889956020870137840191600160fd1b602084015285830137016000838201520360018101855201836103a5565b916131e49183549060031b91821b91600019901b19161790565b9055565b8181106131f3575050565b600081556001016131e8565b9190601f811161320e57505050565b6103d3926000526020600020906020601f840160051c8301931061323a575b601f0160051c01906131e8565b909150819061322d565b91909182516001600160401b03811161033c5761326b816132658454612c15565b846131ff565b602080601f83116001146132aa575081906131e493949560009261329f575b50508160011b916000199060031b1c19161790565b01519050388061328a565b90601f198316956132c085600052602060002090565b926000905b8882106132fd575050836001959697106132e4575b505050811b019055565b015160001960f88460031b161c191690553880806132da565b806001859682949686015181550195019301906132c5565b91909182516001600160401b03811161033c57613336816132658454612c15565b602080601f8311600114613369575081906131e493949560009261329f5750508160011b916000199060031b1c19161790565b90601f1983169561337f85600052602060002090565b926000905b8882106133a2575050836001959697106132e457505050811b019055565b80600185968294968601518155019501930190613384565b60086134526101006103d3946133e56133d38251151590565b869060ff801983541691151516179055565b602081015160018601556040810151600286015560608101516003860155613414608082015160048701613244565b61342560a082015160058701613244565b61343660c082015160068701613244565b61344760e082015160078701613315565b015163ffffffff1690565b9101612d30565b92919061347760409160008652606060208701526060860190610aee565b930152565b6001600160e01b031990911681526001600160a01b03909116602082015260400190565b634e487b7160e01b600052603260045260246000fd5b91908110156134d95760051b8101359061029e19813603018212156102b3570190565b6134a0565b91908110156134d95760051b81013590601e19813603018212156102b35701908135916001600160401b0383116102b35760200160608302360381136102b3579190565b80518210156134d95760209160051b010190565b6004111561057057565b600311156102b357565b6003111561057057565b3561061b81613540565b610b278261354a565b9060c060069161358681511515859060ff801983541691151516179055565b60208101516001850155604081015160028501556135ab606082015160038601613244565b6135c263ffffffff60808301511660048601612d30565b6005840160a08201518051906135d78261354a565b6135e08261354a565b825460ff64ffffffff00602084015160081b1692604063ffffffff60281b91015160281b1693169068ffffffffffffffffff191617171790550151910155565b908060209392818452848401376000828201840152601f01601f1916010190565b9392916040916134779160018752606060208801526060870191613620565b91602061061b938181520191613620565b63fe5b7d8f60e01b6000819052600f6020529392919060ff6136b3337fabec2183c3d91d5fede94f395db94233fb51ffa672cbfe113827016c2e539ba46112a0565b5416156136c5576103d3939450613d6d565b60405163635440b160e11b815260048101869052336024820152604490fd5b908051801561373657613710906001600160401b0360208401511660c01b600052600852602860002090565b600052600260205260ff604060002054161561372f5761061b91614381565b5050600390565b505050600290565b63ffffffff90811660091901919082116129e557565b90600163ffffffff809316019182116129e557565b600581015460ff81169061377c8261354a565b600182146137a957508061379160029261354a565b1461379c5750600090565b6004015463ffffffff1690565b91505063ffffffff9081808260081c169160281c16039081116129e55761061b90613754565b906137d98261313c565b6137e660405191826103a5565b82815280926137f7601f199161313c565b0190602036910137565b908210156134d9570190565b60ff60209116019060ff82116129e557565b9081518110156134d9570160200190565b91909182158015613971575b61386457613849836137cf565b9260019160009160005b818110613876575050505061386457565b604051633f6ff53560e21b8152600490fd5b613892613884828486613801565b356001600160f81b03191690565b946001600160f81b0319604160f81b818816908110159081613962575b5061393c575b8616600160fd1b81036138e057506138645760019081955b851a6138d9828a61381f565b5301613853565b606160f81b81101591508161392d575b8115613907575b50156138645760019084956138cd565b600360fc1b81101591508161391e575b50386138f7565b603960f81b1015905038613917565b603d60f91b81111591506138f0565b9561394c61395c9160f81c61380d565b60f81b6001600160f81b03191690565b956138b5565b602d60f91b10159050386138af565b506040831161383c565b80600052600260205260ff60406000205416156139955750565b60249060405190630765c25560e41b82526004820152fd5b908115613a7d5781600052600260205260ff60406000205416613a7657613a4c906002604051916139dd83610321565b600183526020830185815260408401906001600160401b038093168252613a27613a11886000526002602052604060002090565b95511515869060ff801983541691151516179055565b51600185015551169101906001600160401b03166001600160401b0319825416179055565b7fca5076cc5fb966c12466ea86df0eff19077ef26d269cc848d560a74832945aed600080a2600190565b5050600090565b60405163ad7816e560e01b8152600490fd5b908015613ab95760208103613aa357503590565b90613aaf913691613157565b6020815191012090565b6040516311b8213760e31b8152600490fd5b6000546001600160a01b03163303613adf57565b60405163118cdaa760e01b8152336004820152602490fd5b90815180158015613c27575b613b2b57613b10816137cf565b9260019160009160005b828110613b3d5750505050613b2b57565b60405163430f13b360e01b8152600490fd5b613b58613b4a828461381f565b516001600160f81b03191690565b946001600160f81b0319604160f81b818816908110159081613c18575b50613c02575b8616600160fd1b8103613ba65750613b2b5760019081955b851a613b9f828a61381f565b5301613b1a565b606160f81b811015915081613bf3575b8115613bcd575b5015613b2b576001908495613b93565b600360fc1b811015915081613be4575b5038613bbd565b603960f81b1015905038613bdd565b603d60f91b8111159150613bb6565b9561394c613c129160f81c61380d565b95613b7b565b602d60f91b1015905038613b75565b5060308111613b03565b919091613c3d83613af7565b602081519101209283600052600760205263ffffffff60406000205416613c7657506103d3908360005260076020526040600020612d30565b6040516335fee77d60e01b8152602060048201529081906108e8906024830190610aee565b613ca481613536565b60018114613ccd5780613cb8600292613536565b14613cc5576308f0d18090565b6311e1a30090565b50631dcd650090565b91908260609103126102b357604051613cee81610321565b60408082948035845260208101356020850152013591613d0d8361046d565b0152565b929192613d1d8261047e565b613d2a60405191826103a5565b809483825260208092019060608095028401938185116102b357915b848310613d5557505050505050565b838691613d628486613cd6565b815201920191613d46565b91613d77836130d9565b9063ffffffff9081831693841561407857613d91866145a9565b613d9a84611c62565b91613dac6119c4845463ffffffff1690565b613f4e5760e08701600185613dc0836130d9565b1603613f1757508692613dee926119c4925b613ddc8183614ba8565b80613efb575b50505463ffffffff1690565b15613e44575b613e1f907ff69d409d49bd21162958642129e6f9adc58bfaa1d2796725317e11217cf97d8093614ed5565b613e2b60e085016130d9565b604051606095909501358552169280602081015b0390a3565b507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316803b156102b357604051634a3c758360e11b815263ffffffff8416600482015260026024820152906000908290604490829084905af18015610960577ff69d409d49bd21162958642129e6f9adc58bfaa1d2796725317e11217cf97d8093613e1f928792613ee2575b5093509050613df4565b80613eef613ef592610392565b806105c1565b38613ed8565b613f0f91613f0a913691613d11565b614cb2565b503880613de2565b613f2186916130d9565b604051632bdb6f4560e01b815263ffffffff92831660048201526001602482015291166044820152606490fd5b613f67613f62600785015463ffffffff1690565b613754565b60e0880190613f75826130d9565b86808316911603614038575092613dee926119c492868a96613f97858b614a7f565b600a82613fa3836130d9565b1611613fb1575b5050613dd2565b613fbd613fc2916130d9565b61373e565b61400a613ff882613fe38d63ffffffff166000526011602052604060002090565b9063ffffffff16600052602052604060002090565b60026000918281558260018201550155565b16897f6f808a26afbd19e6e2b540348fcfdc9b29ff253c3e7c4f6e831e2af9eb99c4fe600080a38638613faa565b866108e8614045846130d9565b604051632bdb6f4560e01b815263ffffffff93841660048201529383166024850152909116604483015281906064820190565b6040516001620d7e7d60e41b0319815263ffffffff85166004820152602490fd5b91909182516140a78161047e565b916140b560405193846103a5565b818352601f196140c48361047e565b01366020850137829460005b8381106140e4575050505061061b90615139565b6140f86140f18284613522565b51846136e4565b906141038187613522565b9160078110156105705760019252016140d0565b6001906141238161354a565b0361414b5763ffffffff80911691161061413957565b604051630d8be77760e21b8152600490fd5b63ffffffff8091161591821592614165575b505061413957565b1615159050388061415d565b61417a81613536565b600181146141a0578061418e600292613536565b1461419857600090565b6308f0d18090565b506311e1a30090565b906141c381511515839060ff801983541691151516179055565b6001808301906020808401518051926001600160401b03841161033c576141f4846141ee8754612c15565b876131ff565b602092601f851160011461423d57505092614231836040946103d398979460029760009261329f5750508160011b916000199060031b1c19161790565b90555b01519101613244565b929190601f1985169061425587600052602060002090565b946000915b8383106142a257505050936103d3979693600296936001938360409810614289575b505050811b019055614234565b015160001960f88460031b161c1916905538808061427c565b84860151875595860195948101949181019161425a565b60001981146129e55760010190565b9060209160208101926001600160401b036142f48186511684519060c01b600052600852602860002090565b94511691604080910151928351926000945b84861061431557505050505050565b9091929394966143258883613522565b5190856000868b1c60011661434e57505060005282526001846000205b97019493929190614306565b90916001938252855220614342565b6001600160401b031660018110159081614375575090565b6334fb5e399150111590565b8151156143c95760408083015151036143c25780159182156143ae575b50506143a957600190565b600690565b6143b99192506142c8565b1415388061439e565b5050600490565b5050600290565b80548210156134d95760005260206000200190600090565b6001810190826000528160205260406000205415600014614451578054600160401b81101561033c5761443c6144258260018794018555846143d0565b819391549060031b91821b91600019901b19161790565b90555491600052602052604060002055600190565b505050600090565b1561446057565b604051635608f74560e01b8152600490fd5b3560028110156102b35790565b51906103d38261046d565b81601f820112156102b35780516144a08161313c565b926144ae60405194856103a5565b818452602082840101116102b35761061b9160208085019101610acb565b51906103d382613540565b51906103d3826105e8565b6020818303126102b35780516001600160401b03918282116102b357019160c0838203126102b357614512610460565b9261451c8161447f565b845260208101518381116102b3578261453691830161448a565b6020850152614547604082016144cc565b604085015260608101519283116102b35761456960a09261457e94830161448a565b606085015260808101516080850152016144d7565b60a082015290565b908160209103126102b3575161061b81613540565b3560ff811681036102b35790565b6145b2816130d9565b9060016145c26101208301614472565b6145cb81610b13565b148015906149bd575b61499f5760408051633ac3a9df60e11b8152909190600460206001600160a01b037f000000000000000000000000000000000000000000000000000000000000000081168285806146328b88830163ffffffff909116815260200190565b0381845afa94851561096057600095614980575b50841561495e5782875180926373a0169560e11b825281806146758d8a830163ffffffff909116815260200190565b03915afa90811561096057600091614941575b5061469288611c62565b63ffffffff806146a6835463ffffffff1690565b166148b45750506146b681613536565b6001810361487b57506146cf6119c461010087016130d9565b1580159061486e575b61484c575b7f000000000000000000000000000000000000000000000000000000000000000016908551631e31f22d60e21b815260008180614721888883019190602083019252565b0381865afa908115610960576001918891600091614829575b5001516147468161354a565b61474f8161354a565b0361480b578551635ce2c65b60e11b815283810185815260c0870135602082018190529383918391908290819060400103915afa908115610960576001926000926147de575b50506147a08161354a565b036147bd575050506103d392916147b7910161459b565b90615354565b845163d4890b8f60e01b815291820192835260208301529081906040010390fd5b6147fd9250803d10614804575b6147f581836103a5565b810190614586565b3880614795565b503d6147eb565b5050835163d132a0c160e01b81529081019182529081906020010390fd5b61484691503d806000833e61483e81836103a5565b8101906144e2565b3861473a565b8551630a7d5c5b60e11b815263ffffffff881684820190815281906020010390fd5b50608085013515156146d8565b836108e8828961488b8c95613536565b516356c7e13360e11b815263ffffffff90941692840192835260ff166020830152829160400190565b90916148bf81613536565b6002810361493157506148d561010088016130d9565b906148ea6119c4600785015463ffffffff1690565b9116149081159161491e575b50156146dd578551630a7d5c5b60e11b815263ffffffff881684820190815281906020010390fd5b60039150015460808601351415386148f6565b856108e8828b61488b8e95613536565b6149589150833d851161171e5761171081836103a5565b38614688565b8651634326357360e11b815263ffffffff891685820190815281906020010390fd5b614998919550833d8511611801576117f281836103a5565b9338614646565b604051630a7d5c5b60e11b815263ffffffff83166004820152602490fd5b506060810135156145d4565b805467ffffffffffffffff60401b191660409290921b67ffffffffffffffff60401b16919091179055565b805467ffffffffffffffff60801b191660809290921b67ffffffffffffffff60801b16919091179055565b9060a060029180518455614a7860018501614a5463ffffffff614a488160208701511684612d30565b60408501511682612d45565b6001600160401b03614a6c81606086015116836149c9565b608084015116906149f4565b0151910155565b907fc30b1a41ef343225e1ed38c3d30b037ad64c7f4d5f34d2efa5fd8a263325a6416003820191614b6b8354611f146007840191614b6683549563ffffffff96614b4788821692614b376001600160401b03614adf835463ffffffff1690565b94614b216006614af960088701546001600160401b031690565b95015496614b05610460565b9a8b5263ffffffff891660208c015263ffffffff1660408b0152565b60481c1660608801906001600160401b03169052565b6001600160401b03166080860152565b60a0840152613fe38a63ffffffff166000526011602052604060002090565b614a1f565b92546040519081529281169316918060208101613e3f565b91908110156134d9576060020190565b3561061b8161046d565b61061b903690613cd6565b60009060005b838110614bbb5750505050565b6040614bdd610644614bd883614bd2868a89614b83565b01614b93565b61435d565b614c7a57614bfc614bf7614bf2848887614b83565b614b9d565b6153ed565b90614c14610721836000526002602052604060002090565b614c6157845b838110614c2c57505050600101614bae565b826020614c3a838a89614b83565b013514614c4957600101614c1a565b81516320ecf2f960e01b815260048101849052602490fd5b51630957f6db60e41b8152600481019190915260249150fd5b614c8c81614bd26108e8948887614b83565b905163728b89f560e01b81526001600160401b0390911660048201529081906024820190565b805160009291614cc182614459565b60005b828110614cd057505050565b614cfa614ce6614ce08385613522565b516153ed565b6001600160401b0360406128478587613522565b614d07575b600101614cc4565b93614d136001916142b9565b949050614cff565b9092916001600160401b03811161033c57614d3a816132658454612c15565b6000601f8211600114614d765781906131e4939495600092614d6b5750508160011b916000199060031b1c19161790565b01359050388061328a565b601f19821694614d8b84600052602060002090565b91805b878110614dc5575083600195969710614dab57505050811b019055565b0135600019600384901b60f8161c191690553880806132da565b90926020600181928686013581550194019101614d8e565b90614de781610b13565b815460ff60401b191660409190911b60ff60401b16179055565b60206103d392614e1b8135614e15816105e8565b84612d30565b013590614e27826105e8565b612d45565b903590601e19813603018212156102b357018035906001600160401b0382116102b357602001918160051b360383136102b357565b906001600160401b03831161033c57600160401b831161033c578154838355808410614eb7575b50906000526020806000209060005b848110614ea5575050505050565b83358382015592810192600101614e97565b614ecf908360005284602060002091820191016131e8565b38614e88565b919063ffffffff80931692838015918215615121575b5050615105576103d3919260005260106020526150ff610280600b6040600020614f1d614f17866130d9565b82612d30565b614f37614f2d602087018761310a565b9060018401614d1b565b614f59614f466040870161459b565b600283019060ff1660ff19825416179055565b606085013560038201556080850135600482015560a0850135600582015560c0850135600682015561506060078201614f97614f1760e089016130d9565b614fad614fa761010089016130d9565b82612d45565b614fc3614fbd6101208901614472565b82614ddd565b614ffb614fd36101408901614b93565b825467ffffffffffffffff60481b191660489190911b67ffffffffffffffff60481b16178255565b61503361500b6101608901614b93565b825467ffffffffffffffff60881b191660889190911b67ffffffffffffffff60881b16178255565b61504061018088016130d9565b815463ffffffff60c81b191660c89190911b63ffffffff60c81b16179055565b61508f6150706101a08701614b93565b60088301906001600160401b03166001600160401b0319825416179055565b6150a06101c0860160098301614e01565b6150bb6150b1610200870187614e2c565b90600a8401614e61565b01926150d36150cd61022083016130d9565b85612d30565b6150e96150e361024083016130d9565b85612d45565b614bd26150f96102608301614b93565b856149c9565b906149f4565b6040516001620d7e7d60e41b0319815260048101849052602490fd5b909150823561512f816105e8565b1614158338614eeb565b8051908115613a765760009060005b8381106151585750505050600190565b6151628183613522565b5160078110156105705760010361517b57600101615148565b5050905090565b80549081156151ac576000199182019161519c83836143d0565b909182549160031b1b1916905555565b634e487b7160e01b600052603160045260246000fd5b600181019180600052826020526040600020549283151560001461526e5760001992848401908582116129e55780549485019485116129e557600095858361522597615216950361522b575b505050615182565b90600052602052604060002090565b55600190565b61525561524f9161523f61526594876143d0565b90549060031b1c928391876143d0565b906131ca565b8590600052602052604060002090565b5538808061520e565b50505050600090565b906040519160208084018160006301ffc9a760e01b96878452876024820152602481526152a381610321565b51617530938685fa943d6000519087615349575b508661533f575b50856152dc575b505050826152d257505090565b61061b925061546b565b83955090600091839460405185810192835263ffffffff60e01b60248201526024815261530881610321565b5192fa60005190913d83615334575b50508161532a575b5015913880806152c5565b905015153861531f565b101591503880615317565b15159550386152be565b8411159650386152b7565b9060008060ff61536385611c36565b5416156153d157505060016000905b156153b35760ff918216911680820361538a57505050565b6064935063ffffffff60405193630a6ef8f560e41b855216600484015260248301526044820152fd5b60405163e1d576f960e01b815263ffffffff84166004820152602490fd5b60ff6153dc85611c20565b541615615372575050600180615372565b908151156154595760408201916001600160401b039261541e8482511683519060c01b600052600852602860002090565b936020830151918286036154325750505050565b6064945051169151604051926354d5756560e01b8452600484015260248301526044820152fd5b60405163725701f560e01b8152600490fd5b600090602092604051848101916301ffc9a760e01b835263ffffffff60e01b1660248201526024815261549d81610321565b5191617530fa6000513d826154be575b50816154b7575090565b9050151590565b602011159150386154ad56fea26469706673582212204b6afac993e7ab8b4070650a5eadc3bcec2863e91e439e1f461dfb635a54852e64736f6c63430008180033",
}

// ClueRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use ClueRegistryMetaData.ABI instead.
var ClueRegistryABI = ClueRegistryMetaData.ABI

// ClueRegistryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ClueRegistryMetaData.Bin instead.
var ClueRegistryBin = ClueRegistryMetaData.Bin

// DeployClueRegistry deploys a new Ethereum contract, binding an instance of ClueRegistry to it.
func DeployClueRegistry(auth *bind.TransactOpts, backend bind.ContractBackend, clueCode_ common.Address, clueEntities_ common.Address) (common.Address, *types.Transaction, *ClueRegistry, error) {
	parsed, err := ClueRegistryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ClueRegistryBin), backend, clueCode_, clueEntities_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &ClueRegistry{ClueRegistryCaller: ClueRegistryCaller{contract: contract}, ClueRegistryTransactor: ClueRegistryTransactor{contract: contract}, ClueRegistryFilterer: ClueRegistryFilterer{contract: contract}}, nil
}

// ClueRegistry is an auto generated Go binding around an Ethereum contract.
type ClueRegistry struct {
	ClueRegistryCaller     // Read-only binding to the contract
	ClueRegistryTransactor // Write-only binding to the contract
	ClueRegistryFilterer   // Log filterer for contract events
}

// ClueRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type ClueRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ClueRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ClueRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ClueRegistrySession struct {
	Contract     *ClueRegistry     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ClueRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ClueRegistryCallerSession struct {
	Contract *ClueRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// ClueRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ClueRegistryTransactorSession struct {
	Contract     *ClueRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// ClueRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type ClueRegistryRaw struct {
	Contract *ClueRegistry // Generic contract binding to access the raw methods on
}

// ClueRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ClueRegistryCallerRaw struct {
	Contract *ClueRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// ClueRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ClueRegistryTransactorRaw struct {
	Contract *ClueRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewClueRegistry creates a new instance of ClueRegistry, bound to a specific deployed contract.
func NewClueRegistry(address common.Address, backend bind.ContractBackend) (*ClueRegistry, error) {
	contract, err := bindClueRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ClueRegistry{ClueRegistryCaller: ClueRegistryCaller{contract: contract}, ClueRegistryTransactor: ClueRegistryTransactor{contract: contract}, ClueRegistryFilterer: ClueRegistryFilterer{contract: contract}}, nil
}

// NewClueRegistryCaller creates a new read-only instance of ClueRegistry, bound to a specific deployed contract.
func NewClueRegistryCaller(address common.Address, caller bind.ContractCaller) (*ClueRegistryCaller, error) {
	contract, err := bindClueRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryCaller{contract: contract}, nil
}

// NewClueRegistryTransactor creates a new write-only instance of ClueRegistry, bound to a specific deployed contract.
func NewClueRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*ClueRegistryTransactor, error) {
	contract, err := bindClueRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryTransactor{contract: contract}, nil
}

// NewClueRegistryFilterer creates a new log filterer instance of ClueRegistry, bound to a specific deployed contract.
func NewClueRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*ClueRegistryFilterer, error) {
	contract, err := bindClueRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryFilterer{contract: contract}, nil
}

// bindClueRegistry binds a generic wrapper to an already deployed contract.
func bindClueRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ClueRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueRegistry *ClueRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueRegistry.Contract.ClueRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueRegistry *ClueRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueRegistry.Contract.ClueRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueRegistry *ClueRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueRegistry.Contract.ClueRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueRegistry *ClueRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueRegistry *ClueRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueRegistry *ClueRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueRegistry.Contract.contract.Transact(opts, method, params...)
}

// CHAINRECORDWINDOW is a free data retrieval call binding the contract method 0x0a3e3cca.
//
// Solidity: function CHAIN_RECORD_WINDOW() view returns(uint32)
func (_ClueRegistry *ClueRegistryCaller) CHAINRECORDWINDOW(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "CHAIN_RECORD_WINDOW")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// CHAINRECORDWINDOW is a free data retrieval call binding the contract method 0x0a3e3cca.
//
// Solidity: function CHAIN_RECORD_WINDOW() view returns(uint32)
func (_ClueRegistry *ClueRegistrySession) CHAINRECORDWINDOW() (uint32, error) {
	return _ClueRegistry.Contract.CHAINRECORDWINDOW(&_ClueRegistry.CallOpts)
}

// CHAINRECORDWINDOW is a free data retrieval call binding the contract method 0x0a3e3cca.
//
// Solidity: function CHAIN_RECORD_WINDOW() view returns(uint32)
func (_ClueRegistry *ClueRegistryCallerSession) CHAINRECORDWINDOW() (uint32, error) {
	return _ClueRegistry.Contract.CHAINRECORDWINDOW(&_ClueRegistry.CallOpts)
}

// AreRegistered is a free data retrieval call binding the contract method 0x66e642f9.
//
// Solidity: function areRegistered(bytes32[] leaves) view returns(bool[] results, bool allRegistered)
func (_ClueRegistry *ClueRegistryCaller) AreRegistered(opts *bind.CallOpts, leaves [][32]byte) (struct {
	Results       []bool
	AllRegistered bool
}, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "areRegistered", leaves)

	outstruct := new(struct {
		Results       []bool
		AllRegistered bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Results = *abi.ConvertType(out[0], new([]bool)).(*[]bool)
	outstruct.AllRegistered = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// AreRegistered is a free data retrieval call binding the contract method 0x66e642f9.
//
// Solidity: function areRegistered(bytes32[] leaves) view returns(bool[] results, bool allRegistered)
func (_ClueRegistry *ClueRegistrySession) AreRegistered(leaves [][32]byte) (struct {
	Results       []bool
	AllRegistered bool
}, error) {
	return _ClueRegistry.Contract.AreRegistered(&_ClueRegistry.CallOpts, leaves)
}

// AreRegistered is a free data retrieval call binding the contract method 0x66e642f9.
//
// Solidity: function areRegistered(bytes32[] leaves) view returns(bool[] results, bool allRegistered)
func (_ClueRegistry *ClueRegistryCallerSession) AreRegistered(leaves [][32]byte) (struct {
	Results       []bool
	AllRegistered bool
}, error) {
	return _ClueRegistry.Contract.AreRegistered(&_ClueRegistry.CallOpts, leaves)
}

// ChainOf is a free data retrieval call binding the contract method 0x3bbbf896.
//
// Solidity: function chainOf(uint32 code) view returns((uint32,string,uint8,bytes32,bytes32,bytes32,bytes32,uint32,uint32,uint8,uint64,uint64,uint32,uint64,(uint32,uint32),uint256[],uint32,uint32,uint64,uint64))
func (_ClueRegistry *ClueRegistryCaller) ChainOf(opts *bind.CallOpts, code uint32) (IClueRegistryChainRegistry, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "chainOf", code)

	if err != nil {
		return *new(IClueRegistryChainRegistry), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueRegistryChainRegistry)).(*IClueRegistryChainRegistry)

	return out0, err

}

// ChainOf is a free data retrieval call binding the contract method 0x3bbbf896.
//
// Solidity: function chainOf(uint32 code) view returns((uint32,string,uint8,bytes32,bytes32,bytes32,bytes32,uint32,uint32,uint8,uint64,uint64,uint32,uint64,(uint32,uint32),uint256[],uint32,uint32,uint64,uint64))
func (_ClueRegistry *ClueRegistrySession) ChainOf(code uint32) (IClueRegistryChainRegistry, error) {
	return _ClueRegistry.Contract.ChainOf(&_ClueRegistry.CallOpts, code)
}

// ChainOf is a free data retrieval call binding the contract method 0x3bbbf896.
//
// Solidity: function chainOf(uint32 code) view returns((uint32,string,uint8,bytes32,bytes32,bytes32,bytes32,uint32,uint32,uint8,uint64,uint64,uint32,uint64,(uint32,uint32),uint256[],uint32,uint32,uint64,uint64))
func (_ClueRegistry *ClueRegistryCallerSession) ChainOf(code uint32) (IClueRegistryChainRegistry, error) {
	return _ClueRegistry.Contract.ChainOf(&_ClueRegistry.CallOpts, code)
}

// ChainRecord is a free data retrieval call binding the contract method 0x41cbe9d3.
//
// Solidity: function chainRecord(uint32 code, uint32 version) view returns((bytes32,uint32,uint32,uint64,uint64,bytes32))
func (_ClueRegistry *ClueRegistryCaller) ChainRecord(opts *bind.CallOpts, code uint32, version uint32) (IClueRegistryChainRecord, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "chainRecord", code, version)

	if err != nil {
		return *new(IClueRegistryChainRecord), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueRegistryChainRecord)).(*IClueRegistryChainRecord)

	return out0, err

}

// ChainRecord is a free data retrieval call binding the contract method 0x41cbe9d3.
//
// Solidity: function chainRecord(uint32 code, uint32 version) view returns((bytes32,uint32,uint32,uint64,uint64,bytes32))
func (_ClueRegistry *ClueRegistrySession) ChainRecord(code uint32, version uint32) (IClueRegistryChainRecord, error) {
	return _ClueRegistry.Contract.ChainRecord(&_ClueRegistry.CallOpts, code, version)
}

// ChainRecord is a free data retrieval call binding the contract method 0x41cbe9d3.
//
// Solidity: function chainRecord(uint32 code, uint32 version) view returns((bytes32,uint32,uint32,uint64,uint64,bytes32))
func (_ClueRegistry *ClueRegistryCallerSession) ChainRecord(code uint32, version uint32) (IClueRegistryChainRecord, error) {
	return _ClueRegistry.Contract.ChainRecord(&_ClueRegistry.CallOpts, code, version)
}

// ClueCode is a free data retrieval call binding the contract method 0xe5a46e45.
//
// Solidity: function clueCode() view returns(address)
func (_ClueRegistry *ClueRegistryCaller) ClueCode(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "clueCode")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ClueCode is a free data retrieval call binding the contract method 0xe5a46e45.
//
// Solidity: function clueCode() view returns(address)
func (_ClueRegistry *ClueRegistrySession) ClueCode() (common.Address, error) {
	return _ClueRegistry.Contract.ClueCode(&_ClueRegistry.CallOpts)
}

// ClueCode is a free data retrieval call binding the contract method 0xe5a46e45.
//
// Solidity: function clueCode() view returns(address)
func (_ClueRegistry *ClueRegistryCallerSession) ClueCode() (common.Address, error) {
	return _ClueRegistry.Contract.ClueCode(&_ClueRegistry.CallOpts)
}

// ClueEntities is a free data retrieval call binding the contract method 0xd3a83638.
//
// Solidity: function clueEntities() view returns(address)
func (_ClueRegistry *ClueRegistryCaller) ClueEntities(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "clueEntities")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ClueEntities is a free data retrieval call binding the contract method 0xd3a83638.
//
// Solidity: function clueEntities() view returns(address)
func (_ClueRegistry *ClueRegistrySession) ClueEntities() (common.Address, error) {
	return _ClueRegistry.Contract.ClueEntities(&_ClueRegistry.CallOpts)
}

// ClueEntities is a free data retrieval call binding the contract method 0xd3a83638.
//
// Solidity: function clueEntities() view returns(address)
func (_ClueRegistry *ClueRegistryCallerSession) ClueEntities() (common.Address, error) {
	return _ClueRegistry.Contract.ClueEntities(&_ClueRegistry.CallOpts)
}

// ComputeLeafHash is a free data retrieval call binding the contract method 0x6ce8edce.
//
// Solidity: function computeLeafHash(uint64 position, bytes32 accountHash) pure returns(bytes32)
func (_ClueRegistry *ClueRegistryCaller) ComputeLeafHash(opts *bind.CallOpts, position uint64, accountHash [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "computeLeafHash", position, accountHash)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ComputeLeafHash is a free data retrieval call binding the contract method 0x6ce8edce.
//
// Solidity: function computeLeafHash(uint64 position, bytes32 accountHash) pure returns(bytes32)
func (_ClueRegistry *ClueRegistrySession) ComputeLeafHash(position uint64, accountHash [32]byte) ([32]byte, error) {
	return _ClueRegistry.Contract.ComputeLeafHash(&_ClueRegistry.CallOpts, position, accountHash)
}

// ComputeLeafHash is a free data retrieval call binding the contract method 0x6ce8edce.
//
// Solidity: function computeLeafHash(uint64 position, bytes32 accountHash) pure returns(bytes32)
func (_ClueRegistry *ClueRegistryCallerSession) ComputeLeafHash(position uint64, accountHash [32]byte) ([32]byte, error) {
	return _ClueRegistry.Contract.ComputeLeafHash(&_ClueRegistry.CallOpts, position, accountHash)
}

// ComputeRoot is a free data retrieval call binding the contract method 0xbb03fd8b.
//
// Solidity: function computeRoot((bytes32,uint64,bytes32[]) proof) pure returns(bytes32)
func (_ClueRegistry *ClueRegistryCaller) ComputeRoot(opts *bind.CallOpts, proof ClueAccountsLeafProof) ([32]byte, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "computeRoot", proof)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ComputeRoot is a free data retrieval call binding the contract method 0xbb03fd8b.
//
// Solidity: function computeRoot((bytes32,uint64,bytes32[]) proof) pure returns(bytes32)
func (_ClueRegistry *ClueRegistrySession) ComputeRoot(proof ClueAccountsLeafProof) ([32]byte, error) {
	return _ClueRegistry.Contract.ComputeRoot(&_ClueRegistry.CallOpts, proof)
}

// ComputeRoot is a free data retrieval call binding the contract method 0xbb03fd8b.
//
// Solidity: function computeRoot((bytes32,uint64,bytes32[]) proof) pure returns(bytes32)
func (_ClueRegistry *ClueRegistryCallerSession) ComputeRoot(proof ClueAccountsLeafProof) ([32]byte, error) {
	return _ClueRegistry.Contract.ComputeRoot(&_ClueRegistry.CallOpts, proof)
}

// IsAuthorizer is a free data retrieval call binding the contract method 0x46e7ccac.
//
// Solidity: function isAuthorizer(address ) view returns(bool)
func (_ClueRegistry *ClueRegistryCaller) IsAuthorizer(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "isAuthorizer", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAuthorizer is a free data retrieval call binding the contract method 0x46e7ccac.
//
// Solidity: function isAuthorizer(address ) view returns(bool)
func (_ClueRegistry *ClueRegistrySession) IsAuthorizer(arg0 common.Address) (bool, error) {
	return _ClueRegistry.Contract.IsAuthorizer(&_ClueRegistry.CallOpts, arg0)
}

// IsAuthorizer is a free data retrieval call binding the contract method 0x46e7ccac.
//
// Solidity: function isAuthorizer(address ) view returns(bool)
func (_ClueRegistry *ClueRegistryCallerSession) IsAuthorizer(arg0 common.Address) (bool, error) {
	return _ClueRegistry.Contract.IsAuthorizer(&_ClueRegistry.CallOpts, arg0)
}

// IsNetworkRegistered is a free data retrieval call binding the contract method 0x1c91dd35.
//
// Solidity: function isNetworkRegistered(string name) view returns(bool)
func (_ClueRegistry *ClueRegistryCaller) IsNetworkRegistered(opts *bind.CallOpts, name string) (bool, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "isNetworkRegistered", name)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsNetworkRegistered is a free data retrieval call binding the contract method 0x1c91dd35.
//
// Solidity: function isNetworkRegistered(string name) view returns(bool)
func (_ClueRegistry *ClueRegistrySession) IsNetworkRegistered(name string) (bool, error) {
	return _ClueRegistry.Contract.IsNetworkRegistered(&_ClueRegistry.CallOpts, name)
}

// IsNetworkRegistered is a free data retrieval call binding the contract method 0x1c91dd35.
//
// Solidity: function isNetworkRegistered(string name) view returns(bool)
func (_ClueRegistry *ClueRegistryCallerSession) IsNetworkRegistered(name string) (bool, error) {
	return _ClueRegistry.Contract.IsNetworkRegistered(&_ClueRegistry.CallOpts, name)
}

// IsRegistered is a free data retrieval call binding the contract method 0x27258b22.
//
// Solidity: function isRegistered(bytes32 leaf) view returns(bool)
func (_ClueRegistry *ClueRegistryCaller) IsRegistered(opts *bind.CallOpts, leaf [32]byte) (bool, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "isRegistered", leaf)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsRegistered is a free data retrieval call binding the contract method 0x27258b22.
//
// Solidity: function isRegistered(bytes32 leaf) view returns(bool)
func (_ClueRegistry *ClueRegistrySession) IsRegistered(leaf [32]byte) (bool, error) {
	return _ClueRegistry.Contract.IsRegistered(&_ClueRegistry.CallOpts, leaf)
}

// IsRegistered is a free data retrieval call binding the contract method 0x27258b22.
//
// Solidity: function isRegistered(bytes32 leaf) view returns(bool)
func (_ClueRegistry *ClueRegistryCallerSession) IsRegistered(leaf [32]byte) (bool, error) {
	return _ClueRegistry.Contract.IsRegistered(&_ClueRegistry.CallOpts, leaf)
}

// LinkOfStatic is a free data retrieval call binding the contract method 0x68062ac1.
//
// Solidity: function linkOfStatic(uint32 staticCode) view returns(uint256 linkId)
func (_ClueRegistry *ClueRegistryCaller) LinkOfStatic(opts *bind.CallOpts, staticCode uint32) (*big.Int, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "linkOfStatic", staticCode)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LinkOfStatic is a free data retrieval call binding the contract method 0x68062ac1.
//
// Solidity: function linkOfStatic(uint32 staticCode) view returns(uint256 linkId)
func (_ClueRegistry *ClueRegistrySession) LinkOfStatic(staticCode uint32) (*big.Int, error) {
	return _ClueRegistry.Contract.LinkOfStatic(&_ClueRegistry.CallOpts, staticCode)
}

// LinkOfStatic is a free data retrieval call binding the contract method 0x68062ac1.
//
// Solidity: function linkOfStatic(uint32 staticCode) view returns(uint256 linkId)
func (_ClueRegistry *ClueRegistryCallerSession) LinkOfStatic(staticCode uint32) (*big.Int, error) {
	return _ClueRegistry.Contract.LinkOfStatic(&_ClueRegistry.CallOpts, staticCode)
}

// NetworkCount is a free data retrieval call binding the contract method 0x19942ae7.
//
// Solidity: function networkCount() view returns(uint256)
func (_ClueRegistry *ClueRegistryCaller) NetworkCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "networkCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NetworkCount is a free data retrieval call binding the contract method 0x19942ae7.
//
// Solidity: function networkCount() view returns(uint256)
func (_ClueRegistry *ClueRegistrySession) NetworkCount() (*big.Int, error) {
	return _ClueRegistry.Contract.NetworkCount(&_ClueRegistry.CallOpts)
}

// NetworkCount is a free data retrieval call binding the contract method 0x19942ae7.
//
// Solidity: function networkCount() view returns(uint256)
func (_ClueRegistry *ClueRegistryCallerSession) NetworkCount() (*big.Int, error) {
	return _ClueRegistry.Contract.NetworkCount(&_ClueRegistry.CallOpts)
}

// NetworkOf is a free data retrieval call binding the contract method 0xc104636d.
//
// Solidity: function networkOf(string name) view returns((bool,string,string))
func (_ClueRegistry *ClueRegistryCaller) NetworkOf(opts *bind.CallOpts, name string) (ClueChainNetworkNetwork, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "networkOf", name)

	if err != nil {
		return *new(ClueChainNetworkNetwork), err
	}

	out0 := *abi.ConvertType(out[0], new(ClueChainNetworkNetwork)).(*ClueChainNetworkNetwork)

	return out0, err

}

// NetworkOf is a free data retrieval call binding the contract method 0xc104636d.
//
// Solidity: function networkOf(string name) view returns((bool,string,string))
func (_ClueRegistry *ClueRegistrySession) NetworkOf(name string) (ClueChainNetworkNetwork, error) {
	return _ClueRegistry.Contract.NetworkOf(&_ClueRegistry.CallOpts, name)
}

// NetworkOf is a free data retrieval call binding the contract method 0xc104636d.
//
// Solidity: function networkOf(string name) view returns((bool,string,string))
func (_ClueRegistry *ClueRegistryCallerSession) NetworkOf(name string) (ClueChainNetworkNetwork, error) {
	return _ClueRegistry.Contract.NetworkOf(&_ClueRegistry.CallOpts, name)
}

// NextLinkId is a free data retrieval call binding the contract method 0xe1059440.
//
// Solidity: function nextLinkId() view returns(uint64)
func (_ClueRegistry *ClueRegistryCaller) NextLinkId(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "nextLinkId")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// NextLinkId is a free data retrieval call binding the contract method 0xe1059440.
//
// Solidity: function nextLinkId() view returns(uint64)
func (_ClueRegistry *ClueRegistrySession) NextLinkId() (uint64, error) {
	return _ClueRegistry.Contract.NextLinkId(&_ClueRegistry.CallOpts)
}

// NextLinkId is a free data retrieval call binding the contract method 0xe1059440.
//
// Solidity: function nextLinkId() view returns(uint64)
func (_ClueRegistry *ClueRegistryCallerSession) NextLinkId() (uint64, error) {
	return _ClueRegistry.Contract.NextLinkId(&_ClueRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClueRegistry *ClueRegistryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClueRegistry *ClueRegistrySession) Owner() (common.Address, error) {
	return _ClueRegistry.Contract.Owner(&_ClueRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClueRegistry *ClueRegistryCallerSession) Owner() (common.Address, error) {
	return _ClueRegistry.Contract.Owner(&_ClueRegistry.CallOpts)
}

// RegisteredLeaf is a free data retrieval call binding the contract method 0x5b5736f9.
//
// Solidity: function registeredLeaf(bytes32 leaf) view returns((bool,bytes32,uint64))
func (_ClueRegistry *ClueRegistryCaller) RegisteredLeaf(opts *bind.CallOpts, leaf [32]byte) (ClueAccountsLeaf, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "registeredLeaf", leaf)

	if err != nil {
		return *new(ClueAccountsLeaf), err
	}

	out0 := *abi.ConvertType(out[0], new(ClueAccountsLeaf)).(*ClueAccountsLeaf)

	return out0, err

}

// RegisteredLeaf is a free data retrieval call binding the contract method 0x5b5736f9.
//
// Solidity: function registeredLeaf(bytes32 leaf) view returns((bool,bytes32,uint64))
func (_ClueRegistry *ClueRegistrySession) RegisteredLeaf(leaf [32]byte) (ClueAccountsLeaf, error) {
	return _ClueRegistry.Contract.RegisteredLeaf(&_ClueRegistry.CallOpts, leaf)
}

// RegisteredLeaf is a free data retrieval call binding the contract method 0x5b5736f9.
//
// Solidity: function registeredLeaf(bytes32 leaf) view returns((bool,bytes32,uint64))
func (_ClueRegistry *ClueRegistryCallerSession) RegisteredLeaf(leaf [32]byte) (ClueAccountsLeaf, error) {
	return _ClueRegistry.Contract.RegisteredLeaf(&_ClueRegistry.CallOpts, leaf)
}

// RequireRegistered is a free data retrieval call binding the contract method 0x32f3b75c.
//
// Solidity: function requireRegistered(bytes32 leaf) view returns()
func (_ClueRegistry *ClueRegistryCaller) RequireRegistered(opts *bind.CallOpts, leaf [32]byte) error {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "requireRegistered", leaf)

	if err != nil {
		return err
	}

	return err

}

// RequireRegistered is a free data retrieval call binding the contract method 0x32f3b75c.
//
// Solidity: function requireRegistered(bytes32 leaf) view returns()
func (_ClueRegistry *ClueRegistrySession) RequireRegistered(leaf [32]byte) error {
	return _ClueRegistry.Contract.RequireRegistered(&_ClueRegistry.CallOpts, leaf)
}

// RequireRegistered is a free data retrieval call binding the contract method 0x32f3b75c.
//
// Solidity: function requireRegistered(bytes32 leaf) view returns()
func (_ClueRegistry *ClueRegistryCallerSession) RequireRegistered(leaf [32]byte) error {
	return _ClueRegistry.Contract.RequireRegistered(&_ClueRegistry.CallOpts, leaf)
}

// Resolve is a free data retrieval call binding the contract method 0x457a824f.
//
// Solidity: function resolve(uint32 code, bytes leaf) view returns((bytes32,uint64,uint64,uint8,bytes32))
func (_ClueRegistry *ClueRegistryCaller) Resolve(opts *bind.CallOpts, code uint32, leaf []byte) (IClueRegistryResolveResult, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "resolve", code, leaf)

	if err != nil {
		return *new(IClueRegistryResolveResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueRegistryResolveResult)).(*IClueRegistryResolveResult)

	return out0, err

}

// Resolve is a free data retrieval call binding the contract method 0x457a824f.
//
// Solidity: function resolve(uint32 code, bytes leaf) view returns((bytes32,uint64,uint64,uint8,bytes32))
func (_ClueRegistry *ClueRegistrySession) Resolve(code uint32, leaf []byte) (IClueRegistryResolveResult, error) {
	return _ClueRegistry.Contract.Resolve(&_ClueRegistry.CallOpts, code, leaf)
}

// Resolve is a free data retrieval call binding the contract method 0x457a824f.
//
// Solidity: function resolve(uint32 code, bytes leaf) view returns((bytes32,uint64,uint64,uint8,bytes32))
func (_ClueRegistry *ClueRegistryCallerSession) Resolve(code uint32, leaf []byte) (IClueRegistryResolveResult, error) {
	return _ClueRegistry.Contract.Resolve(&_ClueRegistry.CallOpts, code, leaf)
}

// SerialOfPosition is a free data retrieval call binding the contract method 0xea8db944.
//
// Solidity: function serialOfPosition(uint64 position) pure returns(uint32)
func (_ClueRegistry *ClueRegistryCaller) SerialOfPosition(opts *bind.CallOpts, position uint64) (uint32, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "serialOfPosition", position)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// SerialOfPosition is a free data retrieval call binding the contract method 0xea8db944.
//
// Solidity: function serialOfPosition(uint64 position) pure returns(uint32)
func (_ClueRegistry *ClueRegistrySession) SerialOfPosition(position uint64) (uint32, error) {
	return _ClueRegistry.Contract.SerialOfPosition(&_ClueRegistry.CallOpts, position)
}

// SerialOfPosition is a free data retrieval call binding the contract method 0xea8db944.
//
// Solidity: function serialOfPosition(uint64 position) pure returns(uint32)
func (_ClueRegistry *ClueRegistryCallerSession) SerialOfPosition(position uint64) (uint32, error) {
	return _ClueRegistry.Contract.SerialOfPosition(&_ClueRegistry.CallOpts, position)
}

// StaticLinkOf is a free data retrieval call binding the contract method 0xa3578e3b.
//
// Solidity: function staticLinkOf(uint32 staticCode) view returns((uint32,uint32,uint32,uint32))
func (_ClueRegistry *ClueRegistryCaller) StaticLinkOf(opts *bind.CallOpts, staticCode uint32) (ClueProviderLinkStatic, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "staticLinkOf", staticCode)

	if err != nil {
		return *new(ClueProviderLinkStatic), err
	}

	out0 := *abi.ConvertType(out[0], new(ClueProviderLinkStatic)).(*ClueProviderLinkStatic)

	return out0, err

}

// StaticLinkOf is a free data retrieval call binding the contract method 0xa3578e3b.
//
// Solidity: function staticLinkOf(uint32 staticCode) view returns((uint32,uint32,uint32,uint32))
func (_ClueRegistry *ClueRegistrySession) StaticLinkOf(staticCode uint32) (ClueProviderLinkStatic, error) {
	return _ClueRegistry.Contract.StaticLinkOf(&_ClueRegistry.CallOpts, staticCode)
}

// StaticLinkOf is a free data retrieval call binding the contract method 0xa3578e3b.
//
// Solidity: function staticLinkOf(uint32 staticCode) view returns((uint32,uint32,uint32,uint32))
func (_ClueRegistry *ClueRegistryCallerSession) StaticLinkOf(staticCode uint32) (ClueProviderLinkStatic, error) {
	return _ClueRegistry.Contract.StaticLinkOf(&_ClueRegistry.CallOpts, staticCode)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) pure returns(bool)
func (_ClueRegistry *ClueRegistryCaller) SupportsInterface(opts *bind.CallOpts, id [4]byte) (bool, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "supportsInterface", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) pure returns(bool)
func (_ClueRegistry *ClueRegistrySession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueRegistry.Contract.SupportsInterface(&_ClueRegistry.CallOpts, id)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) pure returns(bool)
func (_ClueRegistry *ClueRegistryCallerSession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueRegistry.Contract.SupportsInterface(&_ClueRegistry.CallOpts, id)
}

// ValidateLeaf is a free data retrieval call binding the contract method 0x09bd3c79.
//
// Solidity: function validateLeaf(bytes32 root, (bytes32,uint64,bytes32[]) proof) view returns(uint8)
func (_ClueRegistry *ClueRegistryCaller) ValidateLeaf(opts *bind.CallOpts, root [32]byte, proof ClueAccountsLeafProof) (uint8, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "validateLeaf", root, proof)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// ValidateLeaf is a free data retrieval call binding the contract method 0x09bd3c79.
//
// Solidity: function validateLeaf(bytes32 root, (bytes32,uint64,bytes32[]) proof) view returns(uint8)
func (_ClueRegistry *ClueRegistrySession) ValidateLeaf(root [32]byte, proof ClueAccountsLeafProof) (uint8, error) {
	return _ClueRegistry.Contract.ValidateLeaf(&_ClueRegistry.CallOpts, root, proof)
}

// ValidateLeaf is a free data retrieval call binding the contract method 0x09bd3c79.
//
// Solidity: function validateLeaf(bytes32 root, (bytes32,uint64,bytes32[]) proof) view returns(uint8)
func (_ClueRegistry *ClueRegistryCallerSession) ValidateLeaf(root [32]byte, proof ClueAccountsLeafProof) (uint8, error) {
	return _ClueRegistry.Contract.ValidateLeaf(&_ClueRegistry.CallOpts, root, proof)
}

// ValidateLeafProofs is a free data retrieval call binding the contract method 0x7333f2ad.
//
// Solidity: function validateLeafProofs(bytes32 root, (bytes32,uint64,bytes32[])[] proofs) view returns(uint8[] results, bool allValid)
func (_ClueRegistry *ClueRegistryCaller) ValidateLeafProofs(opts *bind.CallOpts, root [32]byte, proofs []ClueAccountsLeafProof) (struct {
	Results  []uint8
	AllValid bool
}, error) {
	var out []interface{}
	err := _ClueRegistry.contract.Call(opts, &out, "validateLeafProofs", root, proofs)

	outstruct := new(struct {
		Results  []uint8
		AllValid bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Results = *abi.ConvertType(out[0], new([]uint8)).(*[]uint8)
	outstruct.AllValid = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// ValidateLeafProofs is a free data retrieval call binding the contract method 0x7333f2ad.
//
// Solidity: function validateLeafProofs(bytes32 root, (bytes32,uint64,bytes32[])[] proofs) view returns(uint8[] results, bool allValid)
func (_ClueRegistry *ClueRegistrySession) ValidateLeafProofs(root [32]byte, proofs []ClueAccountsLeafProof) (struct {
	Results  []uint8
	AllValid bool
}, error) {
	return _ClueRegistry.Contract.ValidateLeafProofs(&_ClueRegistry.CallOpts, root, proofs)
}

// ValidateLeafProofs is a free data retrieval call binding the contract method 0x7333f2ad.
//
// Solidity: function validateLeafProofs(bytes32 root, (bytes32,uint64,bytes32[])[] proofs) view returns(uint8[] results, bool allValid)
func (_ClueRegistry *ClueRegistryCallerSession) ValidateLeafProofs(root [32]byte, proofs []ClueAccountsLeafProof) (struct {
	Results  []uint8
	AllValid bool
}, error) {
	return _ClueRegistry.Contract.ValidateLeafProofs(&_ClueRegistry.CallOpts, root, proofs)
}

// AddAuthorizer is a paid mutator transaction binding the contract method 0x4a4666c1.
//
// Solidity: function addAuthorizer(address account) returns()
func (_ClueRegistry *ClueRegistryTransactor) AddAuthorizer(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "addAuthorizer", account)
}

// AddAuthorizer is a paid mutator transaction binding the contract method 0x4a4666c1.
//
// Solidity: function addAuthorizer(address account) returns()
func (_ClueRegistry *ClueRegistrySession) AddAuthorizer(account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.Contract.AddAuthorizer(&_ClueRegistry.TransactOpts, account)
}

// AddAuthorizer is a paid mutator transaction binding the contract method 0x4a4666c1.
//
// Solidity: function addAuthorizer(address account) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) AddAuthorizer(account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.Contract.AddAuthorizer(&_ClueRegistry.TransactOpts, account)
}

// ConfigureRouteCode is a paid mutator transaction binding the contract method 0xa3b1f745.
//
// Solidity: function configureRouteCode((uint32,string,uint8,uint32,uint32) cfg) returns()
func (_ClueRegistry *ClueRegistryTransactor) ConfigureRouteCode(opts *bind.TransactOpts, cfg ClueProviderRouteConfig) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "configureRouteCode", cfg)
}

// ConfigureRouteCode is a paid mutator transaction binding the contract method 0xa3b1f745.
//
// Solidity: function configureRouteCode((uint32,string,uint8,uint32,uint32) cfg) returns()
func (_ClueRegistry *ClueRegistrySession) ConfigureRouteCode(cfg ClueProviderRouteConfig) (*types.Transaction, error) {
	return _ClueRegistry.Contract.ConfigureRouteCode(&_ClueRegistry.TransactOpts, cfg)
}

// ConfigureRouteCode is a paid mutator transaction binding the contract method 0xa3b1f745.
//
// Solidity: function configureRouteCode((uint32,string,uint8,uint32,uint32) cfg) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) ConfigureRouteCode(cfg ClueProviderRouteConfig) (*types.Transaction, error) {
	return _ClueRegistry.Contract.ConfigureRouteCode(&_ClueRegistry.TransactOpts, cfg)
}

// ConfigureStaticCode is a paid mutator transaction binding the contract method 0x4adde8aa.
//
// Solidity: function configureStaticCode((uint32,string,string,string,bytes) cfg) returns()
func (_ClueRegistry *ClueRegistryTransactor) ConfigureStaticCode(opts *bind.TransactOpts, cfg ClueProviderStaticConfig) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "configureStaticCode", cfg)
}

// ConfigureStaticCode is a paid mutator transaction binding the contract method 0x4adde8aa.
//
// Solidity: function configureStaticCode((uint32,string,string,string,bytes) cfg) returns()
func (_ClueRegistry *ClueRegistrySession) ConfigureStaticCode(cfg ClueProviderStaticConfig) (*types.Transaction, error) {
	return _ClueRegistry.Contract.ConfigureStaticCode(&_ClueRegistry.TransactOpts, cfg)
}

// ConfigureStaticCode is a paid mutator transaction binding the contract method 0x4adde8aa.
//
// Solidity: function configureStaticCode((uint32,string,string,string,bytes) cfg) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) ConfigureStaticCode(cfg ClueProviderStaticConfig) (*types.Transaction, error) {
	return _ClueRegistry.Contract.ConfigureStaticCode(&_ClueRegistry.TransactOpts, cfg)
}

// GrantConstrictRole is a paid mutator transaction binding the contract method 0xeb04aca2.
//
// Solidity: function grantConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueRegistry *ClueRegistryTransactor) GrantConstrictRole(opts *bind.TransactOpts, interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "grantConstrictRole", interfaceId, account)
}

// GrantConstrictRole is a paid mutator transaction binding the contract method 0xeb04aca2.
//
// Solidity: function grantConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueRegistry *ClueRegistrySession) GrantConstrictRole(interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.Contract.GrantConstrictRole(&_ClueRegistry.TransactOpts, interfaceId, account)
}

// GrantConstrictRole is a paid mutator transaction binding the contract method 0xeb04aca2.
//
// Solidity: function grantConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) GrantConstrictRole(interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.Contract.GrantConstrictRole(&_ClueRegistry.TransactOpts, interfaceId, account)
}

// LinkStaticToRoute is a paid mutator transaction binding the contract method 0x113eee56.
//
// Solidity: function linkStaticToRoute(uint32 routeCode, uint32 staticCode) returns()
func (_ClueRegistry *ClueRegistryTransactor) LinkStaticToRoute(opts *bind.TransactOpts, routeCode uint32, staticCode uint32) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "linkStaticToRoute", routeCode, staticCode)
}

// LinkStaticToRoute is a paid mutator transaction binding the contract method 0x113eee56.
//
// Solidity: function linkStaticToRoute(uint32 routeCode, uint32 staticCode) returns()
func (_ClueRegistry *ClueRegistrySession) LinkStaticToRoute(routeCode uint32, staticCode uint32) (*types.Transaction, error) {
	return _ClueRegistry.Contract.LinkStaticToRoute(&_ClueRegistry.TransactOpts, routeCode, staticCode)
}

// LinkStaticToRoute is a paid mutator transaction binding the contract method 0x113eee56.
//
// Solidity: function linkStaticToRoute(uint32 routeCode, uint32 staticCode) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) LinkStaticToRoute(routeCode uint32, staticCode uint32) (*types.Transaction, error) {
	return _ClueRegistry.Contract.LinkStaticToRoute(&_ClueRegistry.TransactOpts, routeCode, staticCode)
}

// RegisterAccounts is a paid mutator transaction binding the contract method 0x42a68130.
//
// Solidity: function registerAccounts((bytes32,uint64)[] accounts) returns()
func (_ClueRegistry *ClueRegistryTransactor) RegisterAccounts(opts *bind.TransactOpts, accounts []ClueAccountsAccountLeaf) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "registerAccounts", accounts)
}

// RegisterAccounts is a paid mutator transaction binding the contract method 0x42a68130.
//
// Solidity: function registerAccounts((bytes32,uint64)[] accounts) returns()
func (_ClueRegistry *ClueRegistrySession) RegisterAccounts(accounts []ClueAccountsAccountLeaf) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RegisterAccounts(&_ClueRegistry.TransactOpts, accounts)
}

// RegisterAccounts is a paid mutator transaction binding the contract method 0x42a68130.
//
// Solidity: function registerAccounts((bytes32,uint64)[] accounts) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) RegisterAccounts(accounts []ClueAccountsAccountLeaf) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RegisterAccounts(&_ClueRegistry.TransactOpts, accounts)
}

// RegisterLeaf is a paid mutator transaction binding the contract method 0x4131f594.
//
// Solidity: function registerLeaf(bytes32 leaf, uint64 position) returns()
func (_ClueRegistry *ClueRegistryTransactor) RegisterLeaf(opts *bind.TransactOpts, leaf [32]byte, position uint64) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "registerLeaf", leaf, position)
}

// RegisterLeaf is a paid mutator transaction binding the contract method 0x4131f594.
//
// Solidity: function registerLeaf(bytes32 leaf, uint64 position) returns()
func (_ClueRegistry *ClueRegistrySession) RegisterLeaf(leaf [32]byte, position uint64) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RegisterLeaf(&_ClueRegistry.TransactOpts, leaf, position)
}

// RegisterLeaf is a paid mutator transaction binding the contract method 0x4131f594.
//
// Solidity: function registerLeaf(bytes32 leaf, uint64 position) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) RegisterLeaf(leaf [32]byte, position uint64) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RegisterLeaf(&_ClueRegistry.TransactOpts, leaf, position)
}

// RegisterLeaves is a paid mutator transaction binding the contract method 0xc73755de.
//
// Solidity: function registerLeaves((bytes32,uint64)[] leaves) returns()
func (_ClueRegistry *ClueRegistryTransactor) RegisterLeaves(opts *bind.TransactOpts, leaves []ClueAccountsLeafRegistration) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "registerLeaves", leaves)
}

// RegisterLeaves is a paid mutator transaction binding the contract method 0xc73755de.
//
// Solidity: function registerLeaves((bytes32,uint64)[] leaves) returns()
func (_ClueRegistry *ClueRegistrySession) RegisterLeaves(leaves []ClueAccountsLeafRegistration) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RegisterLeaves(&_ClueRegistry.TransactOpts, leaves)
}

// RegisterLeaves is a paid mutator transaction binding the contract method 0xc73755de.
//
// Solidity: function registerLeaves((bytes32,uint64)[] leaves) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) RegisterLeaves(leaves []ClueAccountsLeafRegistration) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RegisterLeaves(&_ClueRegistry.TransactOpts, leaves)
}

// RegisterNetwork is a paid mutator transaction binding the contract method 0xb2f17efe.
//
// Solidity: function registerNetwork(string name, string sym) returns(bytes32 nameHash)
func (_ClueRegistry *ClueRegistryTransactor) RegisterNetwork(opts *bind.TransactOpts, name string, sym string) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "registerNetwork", name, sym)
}

// RegisterNetwork is a paid mutator transaction binding the contract method 0xb2f17efe.
//
// Solidity: function registerNetwork(string name, string sym) returns(bytes32 nameHash)
func (_ClueRegistry *ClueRegistrySession) RegisterNetwork(name string, sym string) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RegisterNetwork(&_ClueRegistry.TransactOpts, name, sym)
}

// RegisterNetwork is a paid mutator transaction binding the contract method 0xb2f17efe.
//
// Solidity: function registerNetwork(string name, string sym) returns(bytes32 nameHash)
func (_ClueRegistry *ClueRegistryTransactorSession) RegisterNetwork(name string, sym string) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RegisterNetwork(&_ClueRegistry.TransactOpts, name, sym)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ClueRegistry *ClueRegistryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ClueRegistry *ClueRegistrySession) RenounceOwnership() (*types.Transaction, error) {
	return _ClueRegistry.Contract.RenounceOwnership(&_ClueRegistry.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ClueRegistry *ClueRegistryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _ClueRegistry.Contract.RenounceOwnership(&_ClueRegistry.TransactOpts)
}

// RevokeAuthorizer is a paid mutator transaction binding the contract method 0xbfa70328.
//
// Solidity: function revokeAuthorizer(address account) returns()
func (_ClueRegistry *ClueRegistryTransactor) RevokeAuthorizer(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "revokeAuthorizer", account)
}

// RevokeAuthorizer is a paid mutator transaction binding the contract method 0xbfa70328.
//
// Solidity: function revokeAuthorizer(address account) returns()
func (_ClueRegistry *ClueRegistrySession) RevokeAuthorizer(account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RevokeAuthorizer(&_ClueRegistry.TransactOpts, account)
}

// RevokeAuthorizer is a paid mutator transaction binding the contract method 0xbfa70328.
//
// Solidity: function revokeAuthorizer(address account) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) RevokeAuthorizer(account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RevokeAuthorizer(&_ClueRegistry.TransactOpts, account)
}

// RevokeConstrictRole is a paid mutator transaction binding the contract method 0x63d03975.
//
// Solidity: function revokeConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueRegistry *ClueRegistryTransactor) RevokeConstrictRole(opts *bind.TransactOpts, interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "revokeConstrictRole", interfaceId, account)
}

// RevokeConstrictRole is a paid mutator transaction binding the contract method 0x63d03975.
//
// Solidity: function revokeConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueRegistry *ClueRegistrySession) RevokeConstrictRole(interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RevokeConstrictRole(&_ClueRegistry.TransactOpts, interfaceId, account)
}

// RevokeConstrictRole is a paid mutator transaction binding the contract method 0x63d03975.
//
// Solidity: function revokeConstrictRole(bytes4 interfaceId, address account) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) RevokeConstrictRole(interfaceId [4]byte, account common.Address) (*types.Transaction, error) {
	return _ClueRegistry.Contract.RevokeConstrictRole(&_ClueRegistry.TransactOpts, interfaceId, account)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ClueRegistry *ClueRegistryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ClueRegistry *ClueRegistrySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _ClueRegistry.Contract.TransferOwnership(&_ClueRegistry.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _ClueRegistry.Contract.TransferOwnership(&_ClueRegistry.TransactOpts, newOwner)
}

// UnlinkStaticFromRoute is a paid mutator transaction binding the contract method 0x8218e332.
//
// Solidity: function unlinkStaticFromRoute(uint32 staticCode) returns()
func (_ClueRegistry *ClueRegistryTransactor) UnlinkStaticFromRoute(opts *bind.TransactOpts, staticCode uint32) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "unlinkStaticFromRoute", staticCode)
}

// UnlinkStaticFromRoute is a paid mutator transaction binding the contract method 0x8218e332.
//
// Solidity: function unlinkStaticFromRoute(uint32 staticCode) returns()
func (_ClueRegistry *ClueRegistrySession) UnlinkStaticFromRoute(staticCode uint32) (*types.Transaction, error) {
	return _ClueRegistry.Contract.UnlinkStaticFromRoute(&_ClueRegistry.TransactOpts, staticCode)
}

// UnlinkStaticFromRoute is a paid mutator transaction binding the contract method 0x8218e332.
//
// Solidity: function unlinkStaticFromRoute(uint32 staticCode) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) UnlinkStaticFromRoute(staticCode uint32) (*types.Transaction, error) {
	return _ClueRegistry.Contract.UnlinkStaticFromRoute(&_ClueRegistry.TransactOpts, staticCode)
}

// Update is a paid mutator transaction binding the contract method 0xce218ee2.
//
// Solidity: function update((uint32,string,uint8,bytes32,bytes32,bytes32,bytes32,uint32,uint32,uint8,uint64,uint64,uint32,uint64,(uint32,uint32),uint256[],uint32,uint32,uint64,uint64) chain, (bytes32,bytes32,uint64)[] accounts) returns()
func (_ClueRegistry *ClueRegistryTransactor) Update(opts *bind.TransactOpts, chain IClueRegistryChainRegistry, accounts []ClueAccountsAccount) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "update", chain, accounts)
}

// Update is a paid mutator transaction binding the contract method 0xce218ee2.
//
// Solidity: function update((uint32,string,uint8,bytes32,bytes32,bytes32,bytes32,uint32,uint32,uint8,uint64,uint64,uint32,uint64,(uint32,uint32),uint256[],uint32,uint32,uint64,uint64) chain, (bytes32,bytes32,uint64)[] accounts) returns()
func (_ClueRegistry *ClueRegistrySession) Update(chain IClueRegistryChainRegistry, accounts []ClueAccountsAccount) (*types.Transaction, error) {
	return _ClueRegistry.Contract.Update(&_ClueRegistry.TransactOpts, chain, accounts)
}

// Update is a paid mutator transaction binding the contract method 0xce218ee2.
//
// Solidity: function update((uint32,string,uint8,bytes32,bytes32,bytes32,bytes32,uint32,uint32,uint8,uint64,uint64,uint32,uint64,(uint32,uint32),uint256[],uint32,uint32,uint64,uint64) chain, (bytes32,bytes32,uint64)[] accounts) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) Update(chain IClueRegistryChainRegistry, accounts []ClueAccountsAccount) (*types.Transaction, error) {
	return _ClueRegistry.Contract.Update(&_ClueRegistry.TransactOpts, chain, accounts)
}

// UpdateBatch is a paid mutator transaction binding the contract method 0x63bf4780.
//
// Solidity: function updateBatch((uint32,string,uint8,bytes32,bytes32,bytes32,bytes32,uint32,uint32,uint8,uint64,uint64,uint32,uint64,(uint32,uint32),uint256[],uint32,uint32,uint64,uint64)[] chains, (bytes32,bytes32,uint64)[][] accounts) returns()
func (_ClueRegistry *ClueRegistryTransactor) UpdateBatch(opts *bind.TransactOpts, chains []IClueRegistryChainRegistry, accounts [][]ClueAccountsAccount) (*types.Transaction, error) {
	return _ClueRegistry.contract.Transact(opts, "updateBatch", chains, accounts)
}

// UpdateBatch is a paid mutator transaction binding the contract method 0x63bf4780.
//
// Solidity: function updateBatch((uint32,string,uint8,bytes32,bytes32,bytes32,bytes32,uint32,uint32,uint8,uint64,uint64,uint32,uint64,(uint32,uint32),uint256[],uint32,uint32,uint64,uint64)[] chains, (bytes32,bytes32,uint64)[][] accounts) returns()
func (_ClueRegistry *ClueRegistrySession) UpdateBatch(chains []IClueRegistryChainRegistry, accounts [][]ClueAccountsAccount) (*types.Transaction, error) {
	return _ClueRegistry.Contract.UpdateBatch(&_ClueRegistry.TransactOpts, chains, accounts)
}

// UpdateBatch is a paid mutator transaction binding the contract method 0x63bf4780.
//
// Solidity: function updateBatch((uint32,string,uint8,bytes32,bytes32,bytes32,bytes32,uint32,uint32,uint8,uint64,uint64,uint32,uint64,(uint32,uint32),uint256[],uint32,uint32,uint64,uint64)[] chains, (bytes32,bytes32,uint64)[][] accounts) returns()
func (_ClueRegistry *ClueRegistryTransactorSession) UpdateBatch(chains []IClueRegistryChainRegistry, accounts [][]ClueAccountsAccount) (*types.Transaction, error) {
	return _ClueRegistry.Contract.UpdateBatch(&_ClueRegistry.TransactOpts, chains, accounts)
}

// ClueRegistryAuthorizerAddedIterator is returned from FilterAuthorizerAdded and is used to iterate over the raw logs and unpacked data for AuthorizerAdded events raised by the ClueRegistry contract.
type ClueRegistryAuthorizerAddedIterator struct {
	Event *ClueRegistryAuthorizerAdded // Event containing the contract specifics and raw log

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
func (it *ClueRegistryAuthorizerAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryAuthorizerAdded)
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
		it.Event = new(ClueRegistryAuthorizerAdded)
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
func (it *ClueRegistryAuthorizerAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryAuthorizerAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryAuthorizerAdded represents a AuthorizerAdded event raised by the ClueRegistry contract.
type ClueRegistryAuthorizerAdded struct {
	Authorizer common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterAuthorizerAdded is a free log retrieval operation binding the contract event 0x7524446aaeec02f26d4b8114b6dbced23489ef2b06e64ff29c15e0d852a75a2e.
//
// Solidity: event AuthorizerAdded(address indexed authorizer)
func (_ClueRegistry *ClueRegistryFilterer) FilterAuthorizerAdded(opts *bind.FilterOpts, authorizer []common.Address) (*ClueRegistryAuthorizerAddedIterator, error) {

	var authorizerRule []interface{}
	for _, authorizerItem := range authorizer {
		authorizerRule = append(authorizerRule, authorizerItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "AuthorizerAdded", authorizerRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryAuthorizerAddedIterator{contract: _ClueRegistry.contract, event: "AuthorizerAdded", logs: logs, sub: sub}, nil
}

// WatchAuthorizerAdded is a free log subscription operation binding the contract event 0x7524446aaeec02f26d4b8114b6dbced23489ef2b06e64ff29c15e0d852a75a2e.
//
// Solidity: event AuthorizerAdded(address indexed authorizer)
func (_ClueRegistry *ClueRegistryFilterer) WatchAuthorizerAdded(opts *bind.WatchOpts, sink chan<- *ClueRegistryAuthorizerAdded, authorizer []common.Address) (event.Subscription, error) {

	var authorizerRule []interface{}
	for _, authorizerItem := range authorizer {
		authorizerRule = append(authorizerRule, authorizerItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "AuthorizerAdded", authorizerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryAuthorizerAdded)
				if err := _ClueRegistry.contract.UnpackLog(event, "AuthorizerAdded", log); err != nil {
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

// ParseAuthorizerAdded is a log parse operation binding the contract event 0x7524446aaeec02f26d4b8114b6dbced23489ef2b06e64ff29c15e0d852a75a2e.
//
// Solidity: event AuthorizerAdded(address indexed authorizer)
func (_ClueRegistry *ClueRegistryFilterer) ParseAuthorizerAdded(log types.Log) (*ClueRegistryAuthorizerAdded, error) {
	event := new(ClueRegistryAuthorizerAdded)
	if err := _ClueRegistry.contract.UnpackLog(event, "AuthorizerAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryAuthorizerRevokedIterator is returned from FilterAuthorizerRevoked and is used to iterate over the raw logs and unpacked data for AuthorizerRevoked events raised by the ClueRegistry contract.
type ClueRegistryAuthorizerRevokedIterator struct {
	Event *ClueRegistryAuthorizerRevoked // Event containing the contract specifics and raw log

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
func (it *ClueRegistryAuthorizerRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryAuthorizerRevoked)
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
		it.Event = new(ClueRegistryAuthorizerRevoked)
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
func (it *ClueRegistryAuthorizerRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryAuthorizerRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryAuthorizerRevoked represents a AuthorizerRevoked event raised by the ClueRegistry contract.
type ClueRegistryAuthorizerRevoked struct {
	Authorizer common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterAuthorizerRevoked is a free log retrieval operation binding the contract event 0x903496aaee8e2d4be6666f08cd54fe3cd22dda3c1323a07261835b0eb9508aaf.
//
// Solidity: event AuthorizerRevoked(address indexed authorizer)
func (_ClueRegistry *ClueRegistryFilterer) FilterAuthorizerRevoked(opts *bind.FilterOpts, authorizer []common.Address) (*ClueRegistryAuthorizerRevokedIterator, error) {

	var authorizerRule []interface{}
	for _, authorizerItem := range authorizer {
		authorizerRule = append(authorizerRule, authorizerItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "AuthorizerRevoked", authorizerRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryAuthorizerRevokedIterator{contract: _ClueRegistry.contract, event: "AuthorizerRevoked", logs: logs, sub: sub}, nil
}

// WatchAuthorizerRevoked is a free log subscription operation binding the contract event 0x903496aaee8e2d4be6666f08cd54fe3cd22dda3c1323a07261835b0eb9508aaf.
//
// Solidity: event AuthorizerRevoked(address indexed authorizer)
func (_ClueRegistry *ClueRegistryFilterer) WatchAuthorizerRevoked(opts *bind.WatchOpts, sink chan<- *ClueRegistryAuthorizerRevoked, authorizer []common.Address) (event.Subscription, error) {

	var authorizerRule []interface{}
	for _, authorizerItem := range authorizer {
		authorizerRule = append(authorizerRule, authorizerItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "AuthorizerRevoked", authorizerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryAuthorizerRevoked)
				if err := _ClueRegistry.contract.UnpackLog(event, "AuthorizerRevoked", log); err != nil {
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

// ParseAuthorizerRevoked is a log parse operation binding the contract event 0x903496aaee8e2d4be6666f08cd54fe3cd22dda3c1323a07261835b0eb9508aaf.
//
// Solidity: event AuthorizerRevoked(address indexed authorizer)
func (_ClueRegistry *ClueRegistryFilterer) ParseAuthorizerRevoked(log types.Log) (*ClueRegistryAuthorizerRevoked, error) {
	event := new(ClueRegistryAuthorizerRevoked)
	if err := _ClueRegistry.contract.UnpackLog(event, "AuthorizerRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryChainRecordArchivedIterator is returned from FilterChainRecordArchived and is used to iterate over the raw logs and unpacked data for ChainRecordArchived events raised by the ClueRegistry contract.
type ClueRegistryChainRecordArchivedIterator struct {
	Event *ClueRegistryChainRecordArchived // Event containing the contract specifics and raw log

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
func (it *ClueRegistryChainRecordArchivedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryChainRecordArchived)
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
		it.Event = new(ClueRegistryChainRecordArchived)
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
func (it *ClueRegistryChainRecordArchivedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryChainRecordArchivedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryChainRecordArchived represents a ChainRecordArchived event raised by the ClueRegistry contract.
type ClueRegistryChainRecordArchived struct {
	Code    uint32
	Version uint32
	Root    [32]byte
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterChainRecordArchived is a free log retrieval operation binding the contract event 0xc30b1a41ef343225e1ed38c3d30b037ad64c7f4d5f34d2efa5fd8a263325a641.
//
// Solidity: event ChainRecordArchived(uint32 indexed code, uint32 indexed version, bytes32 root)
func (_ClueRegistry *ClueRegistryFilterer) FilterChainRecordArchived(opts *bind.FilterOpts, code []uint32, version []uint32) (*ClueRegistryChainRecordArchivedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "ChainRecordArchived", codeRule, versionRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryChainRecordArchivedIterator{contract: _ClueRegistry.contract, event: "ChainRecordArchived", logs: logs, sub: sub}, nil
}

// WatchChainRecordArchived is a free log subscription operation binding the contract event 0xc30b1a41ef343225e1ed38c3d30b037ad64c7f4d5f34d2efa5fd8a263325a641.
//
// Solidity: event ChainRecordArchived(uint32 indexed code, uint32 indexed version, bytes32 root)
func (_ClueRegistry *ClueRegistryFilterer) WatchChainRecordArchived(opts *bind.WatchOpts, sink chan<- *ClueRegistryChainRecordArchived, code []uint32, version []uint32) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "ChainRecordArchived", codeRule, versionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryChainRecordArchived)
				if err := _ClueRegistry.contract.UnpackLog(event, "ChainRecordArchived", log); err != nil {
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

// ParseChainRecordArchived is a log parse operation binding the contract event 0xc30b1a41ef343225e1ed38c3d30b037ad64c7f4d5f34d2efa5fd8a263325a641.
//
// Solidity: event ChainRecordArchived(uint32 indexed code, uint32 indexed version, bytes32 root)
func (_ClueRegistry *ClueRegistryFilterer) ParseChainRecordArchived(log types.Log) (*ClueRegistryChainRecordArchived, error) {
	event := new(ClueRegistryChainRecordArchived)
	if err := _ClueRegistry.contract.UnpackLog(event, "ChainRecordArchived", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryChainRecordPrunedIterator is returned from FilterChainRecordPruned and is used to iterate over the raw logs and unpacked data for ChainRecordPruned events raised by the ClueRegistry contract.
type ClueRegistryChainRecordPrunedIterator struct {
	Event *ClueRegistryChainRecordPruned // Event containing the contract specifics and raw log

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
func (it *ClueRegistryChainRecordPrunedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryChainRecordPruned)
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
		it.Event = new(ClueRegistryChainRecordPruned)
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
func (it *ClueRegistryChainRecordPrunedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryChainRecordPrunedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryChainRecordPruned represents a ChainRecordPruned event raised by the ClueRegistry contract.
type ClueRegistryChainRecordPruned struct {
	Code    uint32
	Version uint32
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterChainRecordPruned is a free log retrieval operation binding the contract event 0x6f808a26afbd19e6e2b540348fcfdc9b29ff253c3e7c4f6e831e2af9eb99c4fe.
//
// Solidity: event ChainRecordPruned(uint32 indexed code, uint32 indexed version)
func (_ClueRegistry *ClueRegistryFilterer) FilterChainRecordPruned(opts *bind.FilterOpts, code []uint32, version []uint32) (*ClueRegistryChainRecordPrunedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "ChainRecordPruned", codeRule, versionRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryChainRecordPrunedIterator{contract: _ClueRegistry.contract, event: "ChainRecordPruned", logs: logs, sub: sub}, nil
}

// WatchChainRecordPruned is a free log subscription operation binding the contract event 0x6f808a26afbd19e6e2b540348fcfdc9b29ff253c3e7c4f6e831e2af9eb99c4fe.
//
// Solidity: event ChainRecordPruned(uint32 indexed code, uint32 indexed version)
func (_ClueRegistry *ClueRegistryFilterer) WatchChainRecordPruned(opts *bind.WatchOpts, sink chan<- *ClueRegistryChainRecordPruned, code []uint32, version []uint32) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "ChainRecordPruned", codeRule, versionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryChainRecordPruned)
				if err := _ClueRegistry.contract.UnpackLog(event, "ChainRecordPruned", log); err != nil {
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

// ParseChainRecordPruned is a log parse operation binding the contract event 0x6f808a26afbd19e6e2b540348fcfdc9b29ff253c3e7c4f6e831e2af9eb99c4fe.
//
// Solidity: event ChainRecordPruned(uint32 indexed code, uint32 indexed version)
func (_ClueRegistry *ClueRegistryFilterer) ParseChainRecordPruned(log types.Log) (*ClueRegistryChainRecordPruned, error) {
	event := new(ClueRegistryChainRecordPruned)
	if err := _ClueRegistry.contract.UnpackLog(event, "ChainRecordPruned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryChainUpdatedIterator is returned from FilterChainUpdated and is used to iterate over the raw logs and unpacked data for ChainUpdated events raised by the ClueRegistry contract.
type ClueRegistryChainUpdatedIterator struct {
	Event *ClueRegistryChainUpdated // Event containing the contract specifics and raw log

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
func (it *ClueRegistryChainUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryChainUpdated)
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
		it.Event = new(ClueRegistryChainUpdated)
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
func (it *ClueRegistryChainUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryChainUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryChainUpdated represents a ChainUpdated event raised by the ClueRegistry contract.
type ClueRegistryChainUpdated struct {
	Code    uint32
	Version uint32
	Root    [32]byte
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterChainUpdated is a free log retrieval operation binding the contract event 0xf69d409d49bd21162958642129e6f9adc58bfaa1d2796725317e11217cf97d80.
//
// Solidity: event ChainUpdated(uint32 indexed code, uint32 indexed version, bytes32 root)
func (_ClueRegistry *ClueRegistryFilterer) FilterChainUpdated(opts *bind.FilterOpts, code []uint32, version []uint32) (*ClueRegistryChainUpdatedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "ChainUpdated", codeRule, versionRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryChainUpdatedIterator{contract: _ClueRegistry.contract, event: "ChainUpdated", logs: logs, sub: sub}, nil
}

// WatchChainUpdated is a free log subscription operation binding the contract event 0xf69d409d49bd21162958642129e6f9adc58bfaa1d2796725317e11217cf97d80.
//
// Solidity: event ChainUpdated(uint32 indexed code, uint32 indexed version, bytes32 root)
func (_ClueRegistry *ClueRegistryFilterer) WatchChainUpdated(opts *bind.WatchOpts, sink chan<- *ClueRegistryChainUpdated, code []uint32, version []uint32) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "ChainUpdated", codeRule, versionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryChainUpdated)
				if err := _ClueRegistry.contract.UnpackLog(event, "ChainUpdated", log); err != nil {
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

// ParseChainUpdated is a log parse operation binding the contract event 0xf69d409d49bd21162958642129e6f9adc58bfaa1d2796725317e11217cf97d80.
//
// Solidity: event ChainUpdated(uint32 indexed code, uint32 indexed version, bytes32 root)
func (_ClueRegistry *ClueRegistryFilterer) ParseChainUpdated(log types.Log) (*ClueRegistryChainUpdated, error) {
	event := new(ClueRegistryChainUpdated)
	if err := _ClueRegistry.contract.UnpackLog(event, "ChainUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryConstrictGrantedIterator is returned from FilterConstrictGranted and is used to iterate over the raw logs and unpacked data for ConstrictGranted events raised by the ClueRegistry contract.
type ClueRegistryConstrictGrantedIterator struct {
	Event *ClueRegistryConstrictGranted // Event containing the contract specifics and raw log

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
func (it *ClueRegistryConstrictGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryConstrictGranted)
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
		it.Event = new(ClueRegistryConstrictGranted)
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
func (it *ClueRegistryConstrictGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryConstrictGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryConstrictGranted represents a ConstrictGranted event raised by the ClueRegistry contract.
type ClueRegistryConstrictGranted struct {
	InterfaceId [4]byte
	Account     common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterConstrictGranted is a free log retrieval operation binding the contract event 0x5f696a96225b3473fae034665456d136492127698c991a5f1172f17bedd4124d.
//
// Solidity: event ConstrictGranted(bytes4 indexed interfaceId, address indexed account)
func (_ClueRegistry *ClueRegistryFilterer) FilterConstrictGranted(opts *bind.FilterOpts, interfaceId [][4]byte, account []common.Address) (*ClueRegistryConstrictGrantedIterator, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "ConstrictGranted", interfaceIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryConstrictGrantedIterator{contract: _ClueRegistry.contract, event: "ConstrictGranted", logs: logs, sub: sub}, nil
}

// WatchConstrictGranted is a free log subscription operation binding the contract event 0x5f696a96225b3473fae034665456d136492127698c991a5f1172f17bedd4124d.
//
// Solidity: event ConstrictGranted(bytes4 indexed interfaceId, address indexed account)
func (_ClueRegistry *ClueRegistryFilterer) WatchConstrictGranted(opts *bind.WatchOpts, sink chan<- *ClueRegistryConstrictGranted, interfaceId [][4]byte, account []common.Address) (event.Subscription, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "ConstrictGranted", interfaceIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryConstrictGranted)
				if err := _ClueRegistry.contract.UnpackLog(event, "ConstrictGranted", log); err != nil {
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
func (_ClueRegistry *ClueRegistryFilterer) ParseConstrictGranted(log types.Log) (*ClueRegistryConstrictGranted, error) {
	event := new(ClueRegistryConstrictGranted)
	if err := _ClueRegistry.contract.UnpackLog(event, "ConstrictGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryConstrictRevokedIterator is returned from FilterConstrictRevoked and is used to iterate over the raw logs and unpacked data for ConstrictRevoked events raised by the ClueRegistry contract.
type ClueRegistryConstrictRevokedIterator struct {
	Event *ClueRegistryConstrictRevoked // Event containing the contract specifics and raw log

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
func (it *ClueRegistryConstrictRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryConstrictRevoked)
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
		it.Event = new(ClueRegistryConstrictRevoked)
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
func (it *ClueRegistryConstrictRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryConstrictRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryConstrictRevoked represents a ConstrictRevoked event raised by the ClueRegistry contract.
type ClueRegistryConstrictRevoked struct {
	InterfaceId [4]byte
	Account     common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterConstrictRevoked is a free log retrieval operation binding the contract event 0x4713dc2526db861401ffcfcc9666e6761241d332c0d7510f6b47edf41f775d2d.
//
// Solidity: event ConstrictRevoked(bytes4 indexed interfaceId, address indexed account)
func (_ClueRegistry *ClueRegistryFilterer) FilterConstrictRevoked(opts *bind.FilterOpts, interfaceId [][4]byte, account []common.Address) (*ClueRegistryConstrictRevokedIterator, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "ConstrictRevoked", interfaceIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryConstrictRevokedIterator{contract: _ClueRegistry.contract, event: "ConstrictRevoked", logs: logs, sub: sub}, nil
}

// WatchConstrictRevoked is a free log subscription operation binding the contract event 0x4713dc2526db861401ffcfcc9666e6761241d332c0d7510f6b47edf41f775d2d.
//
// Solidity: event ConstrictRevoked(bytes4 indexed interfaceId, address indexed account)
func (_ClueRegistry *ClueRegistryFilterer) WatchConstrictRevoked(opts *bind.WatchOpts, sink chan<- *ClueRegistryConstrictRevoked, interfaceId [][4]byte, account []common.Address) (event.Subscription, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "ConstrictRevoked", interfaceIdRule, accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryConstrictRevoked)
				if err := _ClueRegistry.contract.UnpackLog(event, "ConstrictRevoked", log); err != nil {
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
func (_ClueRegistry *ClueRegistryFilterer) ParseConstrictRevoked(log types.Log) (*ClueRegistryConstrictRevoked, error) {
	event := new(ClueRegistryConstrictRevoked)
	if err := _ClueRegistry.contract.UnpackLog(event, "ConstrictRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryContractInterfaceRegisteredIterator is returned from FilterContractInterfaceRegistered and is used to iterate over the raw logs and unpacked data for ContractInterfaceRegistered events raised by the ClueRegistry contract.
type ClueRegistryContractInterfaceRegisteredIterator struct {
	Event *ClueRegistryContractInterfaceRegistered // Event containing the contract specifics and raw log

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
func (it *ClueRegistryContractInterfaceRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryContractInterfaceRegistered)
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
		it.Event = new(ClueRegistryContractInterfaceRegistered)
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
func (it *ClueRegistryContractInterfaceRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryContractInterfaceRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryContractInterfaceRegistered represents a ContractInterfaceRegistered event raised by the ClueRegistry contract.
type ClueRegistryContractInterfaceRegistered struct {
	InterfaceId [4]byte
	Name        string
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterContractInterfaceRegistered is a free log retrieval operation binding the contract event 0x74e70808afaa5c2676329d083dea7412982d9f92f570e6e2f7117d0e40685493.
//
// Solidity: event ContractInterfaceRegistered(bytes4 indexed interfaceId, string name)
func (_ClueRegistry *ClueRegistryFilterer) FilterContractInterfaceRegistered(opts *bind.FilterOpts, interfaceId [][4]byte) (*ClueRegistryContractInterfaceRegisteredIterator, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "ContractInterfaceRegistered", interfaceIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryContractInterfaceRegisteredIterator{contract: _ClueRegistry.contract, event: "ContractInterfaceRegistered", logs: logs, sub: sub}, nil
}

// WatchContractInterfaceRegistered is a free log subscription operation binding the contract event 0x74e70808afaa5c2676329d083dea7412982d9f92f570e6e2f7117d0e40685493.
//
// Solidity: event ContractInterfaceRegistered(bytes4 indexed interfaceId, string name)
func (_ClueRegistry *ClueRegistryFilterer) WatchContractInterfaceRegistered(opts *bind.WatchOpts, sink chan<- *ClueRegistryContractInterfaceRegistered, interfaceId [][4]byte) (event.Subscription, error) {

	var interfaceIdRule []interface{}
	for _, interfaceIdItem := range interfaceId {
		interfaceIdRule = append(interfaceIdRule, interfaceIdItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "ContractInterfaceRegistered", interfaceIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryContractInterfaceRegistered)
				if err := _ClueRegistry.contract.UnpackLog(event, "ContractInterfaceRegistered", log); err != nil {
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
func (_ClueRegistry *ClueRegistryFilterer) ParseContractInterfaceRegistered(log types.Log) (*ClueRegistryContractInterfaceRegistered, error) {
	event := new(ClueRegistryContractInterfaceRegistered)
	if err := _ClueRegistry.contract.UnpackLog(event, "ContractInterfaceRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryLeafRegisteredIterator is returned from FilterLeafRegistered and is used to iterate over the raw logs and unpacked data for LeafRegistered events raised by the ClueRegistry contract.
type ClueRegistryLeafRegisteredIterator struct {
	Event *ClueRegistryLeafRegistered // Event containing the contract specifics and raw log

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
func (it *ClueRegistryLeafRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryLeafRegistered)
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
		it.Event = new(ClueRegistryLeafRegistered)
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
func (it *ClueRegistryLeafRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryLeafRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryLeafRegistered represents a LeafRegistered event raised by the ClueRegistry contract.
type ClueRegistryLeafRegistered struct {
	Leaf [32]byte
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterLeafRegistered is a free log retrieval operation binding the contract event 0xca5076cc5fb966c12466ea86df0eff19077ef26d269cc848d560a74832945aed.
//
// Solidity: event LeafRegistered(bytes32 indexed leaf)
func (_ClueRegistry *ClueRegistryFilterer) FilterLeafRegistered(opts *bind.FilterOpts, leaf [][32]byte) (*ClueRegistryLeafRegisteredIterator, error) {

	var leafRule []interface{}
	for _, leafItem := range leaf {
		leafRule = append(leafRule, leafItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "LeafRegistered", leafRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryLeafRegisteredIterator{contract: _ClueRegistry.contract, event: "LeafRegistered", logs: logs, sub: sub}, nil
}

// WatchLeafRegistered is a free log subscription operation binding the contract event 0xca5076cc5fb966c12466ea86df0eff19077ef26d269cc848d560a74832945aed.
//
// Solidity: event LeafRegistered(bytes32 indexed leaf)
func (_ClueRegistry *ClueRegistryFilterer) WatchLeafRegistered(opts *bind.WatchOpts, sink chan<- *ClueRegistryLeafRegistered, leaf [][32]byte) (event.Subscription, error) {

	var leafRule []interface{}
	for _, leafItem := range leaf {
		leafRule = append(leafRule, leafItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "LeafRegistered", leafRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryLeafRegistered)
				if err := _ClueRegistry.contract.UnpackLog(event, "LeafRegistered", log); err != nil {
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

// ParseLeafRegistered is a log parse operation binding the contract event 0xca5076cc5fb966c12466ea86df0eff19077ef26d269cc848d560a74832945aed.
//
// Solidity: event LeafRegistered(bytes32 indexed leaf)
func (_ClueRegistry *ClueRegistryFilterer) ParseLeafRegistered(log types.Log) (*ClueRegistryLeafRegistered, error) {
	event := new(ClueRegistryLeafRegistered)
	if err := _ClueRegistry.contract.UnpackLog(event, "LeafRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryNetworkRegisteredIterator is returned from FilterNetworkRegistered and is used to iterate over the raw logs and unpacked data for NetworkRegistered events raised by the ClueRegistry contract.
type ClueRegistryNetworkRegisteredIterator struct {
	Event *ClueRegistryNetworkRegistered // Event containing the contract specifics and raw log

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
func (it *ClueRegistryNetworkRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryNetworkRegistered)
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
		it.Event = new(ClueRegistryNetworkRegistered)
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
func (it *ClueRegistryNetworkRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryNetworkRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryNetworkRegistered represents a NetworkRegistered event raised by the ClueRegistry contract.
type ClueRegistryNetworkRegistered struct {
	NameHash [32]byte
	Name     string
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterNetworkRegistered is a free log retrieval operation binding the contract event 0x961e1df06e00267f4b44cf03c0abbc880d2fa42ad70075750bda44fac87aaf60.
//
// Solidity: event NetworkRegistered(bytes32 indexed nameHash, string name)
func (_ClueRegistry *ClueRegistryFilterer) FilterNetworkRegistered(opts *bind.FilterOpts, nameHash [][32]byte) (*ClueRegistryNetworkRegisteredIterator, error) {

	var nameHashRule []interface{}
	for _, nameHashItem := range nameHash {
		nameHashRule = append(nameHashRule, nameHashItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "NetworkRegistered", nameHashRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryNetworkRegisteredIterator{contract: _ClueRegistry.contract, event: "NetworkRegistered", logs: logs, sub: sub}, nil
}

// WatchNetworkRegistered is a free log subscription operation binding the contract event 0x961e1df06e00267f4b44cf03c0abbc880d2fa42ad70075750bda44fac87aaf60.
//
// Solidity: event NetworkRegistered(bytes32 indexed nameHash, string name)
func (_ClueRegistry *ClueRegistryFilterer) WatchNetworkRegistered(opts *bind.WatchOpts, sink chan<- *ClueRegistryNetworkRegistered, nameHash [][32]byte) (event.Subscription, error) {

	var nameHashRule []interface{}
	for _, nameHashItem := range nameHash {
		nameHashRule = append(nameHashRule, nameHashItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "NetworkRegistered", nameHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryNetworkRegistered)
				if err := _ClueRegistry.contract.UnpackLog(event, "NetworkRegistered", log); err != nil {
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

// ParseNetworkRegistered is a log parse operation binding the contract event 0x961e1df06e00267f4b44cf03c0abbc880d2fa42ad70075750bda44fac87aaf60.
//
// Solidity: event NetworkRegistered(bytes32 indexed nameHash, string name)
func (_ClueRegistry *ClueRegistryFilterer) ParseNetworkRegistered(log types.Log) (*ClueRegistryNetworkRegistered, error) {
	event := new(ClueRegistryNetworkRegistered)
	if err := _ClueRegistry.contract.UnpackLog(event, "NetworkRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the ClueRegistry contract.
type ClueRegistryOwnershipTransferredIterator struct {
	Event *ClueRegistryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *ClueRegistryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryOwnershipTransferred)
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
		it.Event = new(ClueRegistryOwnershipTransferred)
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
func (it *ClueRegistryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryOwnershipTransferred represents a OwnershipTransferred event raised by the ClueRegistry contract.
type ClueRegistryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ClueRegistry *ClueRegistryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*ClueRegistryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryOwnershipTransferredIterator{contract: _ClueRegistry.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ClueRegistry *ClueRegistryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *ClueRegistryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryOwnershipTransferred)
				if err := _ClueRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ClueRegistry *ClueRegistryFilterer) ParseOwnershipTransferred(log types.Log) (*ClueRegistryOwnershipTransferred, error) {
	event := new(ClueRegistryOwnershipTransferred)
	if err := _ClueRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryProviderConfiguredIterator is returned from FilterProviderConfigured and is used to iterate over the raw logs and unpacked data for ProviderConfigured events raised by the ClueRegistry contract.
type ClueRegistryProviderConfiguredIterator struct {
	Event *ClueRegistryProviderConfigured // Event containing the contract specifics and raw log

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
func (it *ClueRegistryProviderConfiguredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryProviderConfigured)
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
		it.Event = new(ClueRegistryProviderConfigured)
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
func (it *ClueRegistryProviderConfiguredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryProviderConfiguredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryProviderConfigured represents a ProviderConfigured event raised by the ClueRegistry contract.
type ClueRegistryProviderConfigured struct {
	Code         uint32
	ProviderType uint8
	Name         string
	OrgId        *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterProviderConfigured is a free log retrieval operation binding the contract event 0xc4640931b6a7e07d443ae4c339e3fe0a51f98497f7c98ca343cb8b8f76db5880.
//
// Solidity: event ProviderConfigured(uint32 indexed code, uint8 providerType, string name, uint256 orgId)
func (_ClueRegistry *ClueRegistryFilterer) FilterProviderConfigured(opts *bind.FilterOpts, code []uint32) (*ClueRegistryProviderConfiguredIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "ProviderConfigured", codeRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryProviderConfiguredIterator{contract: _ClueRegistry.contract, event: "ProviderConfigured", logs: logs, sub: sub}, nil
}

// WatchProviderConfigured is a free log subscription operation binding the contract event 0xc4640931b6a7e07d443ae4c339e3fe0a51f98497f7c98ca343cb8b8f76db5880.
//
// Solidity: event ProviderConfigured(uint32 indexed code, uint8 providerType, string name, uint256 orgId)
func (_ClueRegistry *ClueRegistryFilterer) WatchProviderConfigured(opts *bind.WatchOpts, sink chan<- *ClueRegistryProviderConfigured, code []uint32) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "ProviderConfigured", codeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryProviderConfigured)
				if err := _ClueRegistry.contract.UnpackLog(event, "ProviderConfigured", log); err != nil {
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

// ParseProviderConfigured is a log parse operation binding the contract event 0xc4640931b6a7e07d443ae4c339e3fe0a51f98497f7c98ca343cb8b8f76db5880.
//
// Solidity: event ProviderConfigured(uint32 indexed code, uint8 providerType, string name, uint256 orgId)
func (_ClueRegistry *ClueRegistryFilterer) ParseProviderConfigured(log types.Log) (*ClueRegistryProviderConfigured, error) {
	event := new(ClueRegistryProviderConfigured)
	if err := _ClueRegistry.contract.UnpackLog(event, "ProviderConfigured", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryStaticLinkedIterator is returned from FilterStaticLinked and is used to iterate over the raw logs and unpacked data for StaticLinked events raised by the ClueRegistry contract.
type ClueRegistryStaticLinkedIterator struct {
	Event *ClueRegistryStaticLinked // Event containing the contract specifics and raw log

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
func (it *ClueRegistryStaticLinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryStaticLinked)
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
		it.Event = new(ClueRegistryStaticLinked)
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
func (it *ClueRegistryStaticLinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryStaticLinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryStaticLinked represents a StaticLinked event raised by the ClueRegistry contract.
type ClueRegistryStaticLinked struct {
	RouteCode  uint32
	StaticCode uint32
	LinkId     *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterStaticLinked is a free log retrieval operation binding the contract event 0x69907c453f7f4fdf26da0ac87867fd7babfb8bc1ed97c30689bf96165f7af6ff.
//
// Solidity: event StaticLinked(uint32 indexed routeCode, uint32 indexed staticCode, uint256 indexed linkId)
func (_ClueRegistry *ClueRegistryFilterer) FilterStaticLinked(opts *bind.FilterOpts, routeCode []uint32, staticCode []uint32, linkId []*big.Int) (*ClueRegistryStaticLinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}
	var staticCodeRule []interface{}
	for _, staticCodeItem := range staticCode {
		staticCodeRule = append(staticCodeRule, staticCodeItem)
	}
	var linkIdRule []interface{}
	for _, linkIdItem := range linkId {
		linkIdRule = append(linkIdRule, linkIdItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "StaticLinked", routeCodeRule, staticCodeRule, linkIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryStaticLinkedIterator{contract: _ClueRegistry.contract, event: "StaticLinked", logs: logs, sub: sub}, nil
}

// WatchStaticLinked is a free log subscription operation binding the contract event 0x69907c453f7f4fdf26da0ac87867fd7babfb8bc1ed97c30689bf96165f7af6ff.
//
// Solidity: event StaticLinked(uint32 indexed routeCode, uint32 indexed staticCode, uint256 indexed linkId)
func (_ClueRegistry *ClueRegistryFilterer) WatchStaticLinked(opts *bind.WatchOpts, sink chan<- *ClueRegistryStaticLinked, routeCode []uint32, staticCode []uint32, linkId []*big.Int) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}
	var staticCodeRule []interface{}
	for _, staticCodeItem := range staticCode {
		staticCodeRule = append(staticCodeRule, staticCodeItem)
	}
	var linkIdRule []interface{}
	for _, linkIdItem := range linkId {
		linkIdRule = append(linkIdRule, linkIdItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "StaticLinked", routeCodeRule, staticCodeRule, linkIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryStaticLinked)
				if err := _ClueRegistry.contract.UnpackLog(event, "StaticLinked", log); err != nil {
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

// ParseStaticLinked is a log parse operation binding the contract event 0x69907c453f7f4fdf26da0ac87867fd7babfb8bc1ed97c30689bf96165f7af6ff.
//
// Solidity: event StaticLinked(uint32 indexed routeCode, uint32 indexed staticCode, uint256 indexed linkId)
func (_ClueRegistry *ClueRegistryFilterer) ParseStaticLinked(log types.Log) (*ClueRegistryStaticLinked, error) {
	event := new(ClueRegistryStaticLinked)
	if err := _ClueRegistry.contract.UnpackLog(event, "StaticLinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueRegistryStaticUnlinkedIterator is returned from FilterStaticUnlinked and is used to iterate over the raw logs and unpacked data for StaticUnlinked events raised by the ClueRegistry contract.
type ClueRegistryStaticUnlinkedIterator struct {
	Event *ClueRegistryStaticUnlinked // Event containing the contract specifics and raw log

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
func (it *ClueRegistryStaticUnlinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueRegistryStaticUnlinked)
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
		it.Event = new(ClueRegistryStaticUnlinked)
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
func (it *ClueRegistryStaticUnlinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueRegistryStaticUnlinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueRegistryStaticUnlinked represents a StaticUnlinked event raised by the ClueRegistry contract.
type ClueRegistryStaticUnlinked struct {
	RouteCode  uint32
	StaticCode uint32
	LinkId     *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterStaticUnlinked is a free log retrieval operation binding the contract event 0xd7a3aa8460446f51145101bfcd89a42be9abc51c70fef18d7b104daedd780061.
//
// Solidity: event StaticUnlinked(uint32 indexed routeCode, uint32 indexed staticCode, uint256 indexed linkId)
func (_ClueRegistry *ClueRegistryFilterer) FilterStaticUnlinked(opts *bind.FilterOpts, routeCode []uint32, staticCode []uint32, linkId []*big.Int) (*ClueRegistryStaticUnlinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}
	var staticCodeRule []interface{}
	for _, staticCodeItem := range staticCode {
		staticCodeRule = append(staticCodeRule, staticCodeItem)
	}
	var linkIdRule []interface{}
	for _, linkIdItem := range linkId {
		linkIdRule = append(linkIdRule, linkIdItem)
	}

	logs, sub, err := _ClueRegistry.contract.FilterLogs(opts, "StaticUnlinked", routeCodeRule, staticCodeRule, linkIdRule)
	if err != nil {
		return nil, err
	}
	return &ClueRegistryStaticUnlinkedIterator{contract: _ClueRegistry.contract, event: "StaticUnlinked", logs: logs, sub: sub}, nil
}

// WatchStaticUnlinked is a free log subscription operation binding the contract event 0xd7a3aa8460446f51145101bfcd89a42be9abc51c70fef18d7b104daedd780061.
//
// Solidity: event StaticUnlinked(uint32 indexed routeCode, uint32 indexed staticCode, uint256 indexed linkId)
func (_ClueRegistry *ClueRegistryFilterer) WatchStaticUnlinked(opts *bind.WatchOpts, sink chan<- *ClueRegistryStaticUnlinked, routeCode []uint32, staticCode []uint32, linkId []*big.Int) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}
	var staticCodeRule []interface{}
	for _, staticCodeItem := range staticCode {
		staticCodeRule = append(staticCodeRule, staticCodeItem)
	}
	var linkIdRule []interface{}
	for _, linkIdItem := range linkId {
		linkIdRule = append(linkIdRule, linkIdItem)
	}

	logs, sub, err := _ClueRegistry.contract.WatchLogs(opts, "StaticUnlinked", routeCodeRule, staticCodeRule, linkIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueRegistryStaticUnlinked)
				if err := _ClueRegistry.contract.UnpackLog(event, "StaticUnlinked", log); err != nil {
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

// ParseStaticUnlinked is a log parse operation binding the contract event 0xd7a3aa8460446f51145101bfcd89a42be9abc51c70fef18d7b104daedd780061.
//
// Solidity: event StaticUnlinked(uint32 indexed routeCode, uint32 indexed staticCode, uint256 indexed linkId)
func (_ClueRegistry *ClueRegistryFilterer) ParseStaticUnlinked(log types.Log) (*ClueRegistryStaticUnlinked, error) {
	event := new(ClueRegistryStaticUnlinked)
	if err := _ClueRegistry.contract.UnpackLog(event, "StaticUnlinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
