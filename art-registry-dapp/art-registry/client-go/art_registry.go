// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package main

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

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
	_ = time.Tick
	_ = context.Background
)

// ArtRegistryArtwork is an auto generated low-level Go binding around an user-defined struct.
type ArtRegistryArtwork struct {
	Id             *big.Int
	RegistryNumber string
	Title          string
	Artist         string
	Owner          common.Address
	Status         uint8
	UpdatedAt      *big.Int
}

// ArtRegistryMetaData contains all meta data concerning the ArtRegistry contract.
var ArtRegistryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"artworksCount\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getArtwork\",\"inputs\":[{\"name\":\"_id\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structArtRegistry.Artwork\",\"components\":[{\"name\":\"id\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"registryNumber\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"title\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"artist\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"status\",\"type\":\"uint8\",\"internalType\":\"enumArtRegistry.ArtStatus\"},{\"name\":\"updatedAt\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"registerArtwork\",\"inputs\":[{\"name\":\"_registryNumber\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_title\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"_artist\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"registryNumberExists\",\"inputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"_id\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"updateArtworkStatus\",\"inputs\":[{\"name\":\"_id\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_newStatus\",\"type\":\"uint8\",\"internalType\":\"enumArtRegistry.ArtStatus\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"ArtworkRegistered\",\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"registryNumber\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"title\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"owner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"ArtworkStatusUpdated\",\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"oldStatus\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"enumArtRegistry.ArtStatus\"},{\"name\":\"newStatus\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"enumArtRegistry.ArtStatus\"},{\"name\":\"updatedBy\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"id\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false}]",
}

// ArtRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use ArtRegistryMetaData.ABI instead.
var ArtRegistryABI = ArtRegistryMetaData.ABI

// ArtRegistry is an auto generated Go binding around an Ethereum contract.
type ArtRegistry struct {
	ArtRegistryCaller     // Read-only binding to the contract
	ArtRegistryTransactor // Write-only binding to the contract
	ArtRegistryFilterer   // Log filterer for contract events
}

// ArtRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type ArtRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArtRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ArtRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArtRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ArtRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArtRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ArtRegistrySession struct {
	Contract     *ArtRegistry      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ArtRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ArtRegistryCallerSession struct {
	Contract *ArtRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// ArtRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ArtRegistryTransactorSession struct {
	Contract     *ArtRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// ArtRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type ArtRegistryRaw struct {
	Contract *ArtRegistry // Generic contract binding to access the raw methods on
}

// ArtRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ArtRegistryCallerRaw struct {
	Contract *ArtRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// ArtRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ArtRegistryTransactorRaw struct {
	Contract *ArtRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewArtRegistry creates a new instance of ArtRegistry, bound to a specific deployed contract.
func NewArtRegistry(address common.Address, backend bind.ContractBackend) (*ArtRegistry, error) {
	contract, err := bindArtRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ArtRegistry{ArtRegistryCaller: ArtRegistryCaller{contract: contract}, ArtRegistryTransactor: ArtRegistryTransactor{contract: contract}, ArtRegistryFilterer: ArtRegistryFilterer{contract: contract}}, nil
}

// NewArtRegistryCaller creates a new read-only instance of ArtRegistry, bound to a specific deployed contract.
func NewArtRegistryCaller(address common.Address, caller bind.ContractCaller) (*ArtRegistryCaller, error) {
	contract, err := bindArtRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ArtRegistryCaller{contract: contract}, nil
}

// NewArtRegistryTransactor creates a new write-only instance of ArtRegistry, bound to a specific deployed contract.
func NewArtRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*ArtRegistryTransactor, error) {
	contract, err := bindArtRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ArtRegistryTransactor{contract: contract}, nil
}

// NewArtRegistryFilterer creates a new log filterer instance of ArtRegistry, bound to a specific deployed contract.
func NewArtRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*ArtRegistryFilterer, error) {
	contract, err := bindArtRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ArtRegistryFilterer{contract: contract}, nil
}

// bindArtRegistry binds a generic wrapper to an already deployed contract.
func bindArtRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ArtRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ArtRegistry *ArtRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ArtRegistry.Contract.ArtRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ArtRegistry *ArtRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ArtRegistry.Contract.ArtRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ArtRegistry *ArtRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ArtRegistry.Contract.ArtRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ArtRegistry *ArtRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ArtRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ArtRegistry *ArtRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ArtRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ArtRegistry *ArtRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ArtRegistry.Contract.contract.Transact(opts, method, params...)
}

// ArtworksCount is a free data retrieval call binding the contract method 0xc2a8dc7e.
//
// Solidity: function artworksCount() view returns(uint256)
func (_ArtRegistry *ArtRegistryCaller) ArtworksCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ArtRegistry.contract.Call(opts, &out, "artworksCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ArtworksCount is a free data retrieval call binding the contract method 0xc2a8dc7e.
//
// Solidity: function artworksCount() view returns(uint256)
func (_ArtRegistry *ArtRegistrySession) ArtworksCount() (*big.Int, error) {
	return _ArtRegistry.Contract.ArtworksCount(&_ArtRegistry.CallOpts)
}

// ArtworksCount is a free data retrieval call binding the contract method 0xc2a8dc7e.
//
// Solidity: function artworksCount() view returns(uint256)
func (_ArtRegistry *ArtRegistryCallerSession) ArtworksCount() (*big.Int, error) {
	return _ArtRegistry.Contract.ArtworksCount(&_ArtRegistry.CallOpts)
}

// GetArtwork is a free data retrieval call binding the contract method 0x167ddf6e.
//
// Solidity: function getArtwork(uint256 _id) view returns((uint256,string,string,string,address,uint8,uint256))
func (_ArtRegistry *ArtRegistryCaller) GetArtwork(opts *bind.CallOpts, _id *big.Int) (ArtRegistryArtwork, error) {
	var out []interface{}
	err := _ArtRegistry.contract.Call(opts, &out, "getArtwork", _id)

	if err != nil {
		return *new(ArtRegistryArtwork), err
	}

	out0 := *abi.ConvertType(out[0], new(ArtRegistryArtwork)).(*ArtRegistryArtwork)

	return out0, err

}

// GetArtwork is a free data retrieval call binding the contract method 0x167ddf6e.
//
// Solidity: function getArtwork(uint256 _id) view returns((uint256,string,string,string,address,uint8,uint256))
func (_ArtRegistry *ArtRegistrySession) GetArtwork(_id *big.Int) (ArtRegistryArtwork, error) {
	return _ArtRegistry.Contract.GetArtwork(&_ArtRegistry.CallOpts, _id)
}

// GetArtwork is a free data retrieval call binding the contract method 0x167ddf6e.
//
// Solidity: function getArtwork(uint256 _id) view returns((uint256,string,string,string,address,uint8,uint256))
func (_ArtRegistry *ArtRegistryCallerSession) GetArtwork(_id *big.Int) (ArtRegistryArtwork, error) {
	return _ArtRegistry.Contract.GetArtwork(&_ArtRegistry.CallOpts, _id)
}

// RegistryNumberExists is a free data retrieval call binding the contract method 0xd177b16f.
//
// Solidity: function registryNumberExists(string ) view returns(bool)
func (_ArtRegistry *ArtRegistryCaller) RegistryNumberExists(opts *bind.CallOpts, arg0 string) (bool, error) {
	var out []interface{}
	err := _ArtRegistry.contract.Call(opts, &out, "registryNumberExists", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// RegistryNumberExists is a free data retrieval call binding the contract method 0xd177b16f.
//
// Solidity: function registryNumberExists(string ) view returns(bool)
func (_ArtRegistry *ArtRegistrySession) RegistryNumberExists(arg0 string) (bool, error) {
	return _ArtRegistry.Contract.RegistryNumberExists(&_ArtRegistry.CallOpts, arg0)
}

// RegistryNumberExists is a free data retrieval call binding the contract method 0xd177b16f.
//
// Solidity: function registryNumberExists(string ) view returns(bool)
func (_ArtRegistry *ArtRegistryCallerSession) RegistryNumberExists(arg0 string) (bool, error) {
	return _ArtRegistry.Contract.RegistryNumberExists(&_ArtRegistry.CallOpts, arg0)
}

// RegisterArtwork is a paid mutator transaction binding the contract method 0x3264dc8e.
//
// Solidity: function registerArtwork(string _registryNumber, string _title, string _artist) returns(uint256)
func (_ArtRegistry *ArtRegistryTransactor) RegisterArtwork(opts *bind.TransactOpts, _registryNumber string, _title string, _artist string) (*types.Transaction, error) {
	return _ArtRegistry.contract.Transact(opts, "registerArtwork", _registryNumber, _title, _artist)
}

// RegisterArtwork is a paid mutator transaction binding the contract method 0x3264dc8e.
//
// Solidity: function registerArtwork(string _registryNumber, string _title, string _artist) returns(uint256)
func (_ArtRegistry *ArtRegistrySession) RegisterArtwork(_registryNumber string, _title string, _artist string) (*types.Transaction, error) {
	return _ArtRegistry.Contract.RegisterArtwork(&_ArtRegistry.TransactOpts, _registryNumber, _title, _artist)
}

// RegisterArtwork is a paid mutator transaction binding the contract method 0x3264dc8e.
//
// Solidity: function registerArtwork(string _registryNumber, string _title, string _artist) returns(uint256)
func (_ArtRegistry *ArtRegistryTransactorSession) RegisterArtwork(_registryNumber string, _title string, _artist string) (*types.Transaction, error) {
	return _ArtRegistry.Contract.RegisterArtwork(&_ArtRegistry.TransactOpts, _registryNumber, _title, _artist)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0x29507f73.
//
// Solidity: function transferOwnership(uint256 _id, address _newOwner) returns()
func (_ArtRegistry *ArtRegistryTransactor) TransferOwnership(opts *bind.TransactOpts, _id *big.Int, _newOwner common.Address) (*types.Transaction, error) {
	return _ArtRegistry.contract.Transact(opts, "transferOwnership", _id, _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0x29507f73.
//
// Solidity: function transferOwnership(uint256 _id, address _newOwner) returns()
func (_ArtRegistry *ArtRegistrySession) TransferOwnership(_id *big.Int, _newOwner common.Address) (*types.Transaction, error) {
	return _ArtRegistry.Contract.TransferOwnership(&_ArtRegistry.TransactOpts, _id, _newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0x29507f73.
//
// Solidity: function transferOwnership(uint256 _id, address _newOwner) returns()
func (_ArtRegistry *ArtRegistryTransactorSession) TransferOwnership(_id *big.Int, _newOwner common.Address) (*types.Transaction, error) {
	return _ArtRegistry.Contract.TransferOwnership(&_ArtRegistry.TransactOpts, _id, _newOwner)
}

// UpdateArtworkStatus is a paid mutator transaction binding the contract method 0x2727b5d9.
//
// Solidity: function updateArtworkStatus(uint256 _id, uint8 _newStatus) returns()
func (_ArtRegistry *ArtRegistryTransactor) UpdateArtworkStatus(opts *bind.TransactOpts, _id *big.Int, _newStatus uint8) (*types.Transaction, error) {
	return _ArtRegistry.contract.Transact(opts, "updateArtworkStatus", _id, _newStatus)
}

// UpdateArtworkStatus is a paid mutator transaction binding the contract method 0x2727b5d9.
//
// Solidity: function updateArtworkStatus(uint256 _id, uint8 _newStatus) returns()
func (_ArtRegistry *ArtRegistrySession) UpdateArtworkStatus(_id *big.Int, _newStatus uint8) (*types.Transaction, error) {
	return _ArtRegistry.Contract.UpdateArtworkStatus(&_ArtRegistry.TransactOpts, _id, _newStatus)
}

// UpdateArtworkStatus is a paid mutator transaction binding the contract method 0x2727b5d9.
//
// Solidity: function updateArtworkStatus(uint256 _id, uint8 _newStatus) returns()
func (_ArtRegistry *ArtRegistryTransactorSession) UpdateArtworkStatus(_id *big.Int, _newStatus uint8) (*types.Transaction, error) {
	return _ArtRegistry.Contract.UpdateArtworkStatus(&_ArtRegistry.TransactOpts, _id, _newStatus)
}

// ArtRegistryArtworkRegisteredIterator is returned from FilterArtworkRegistered and is used to iterate over the raw logs and unpacked data for ArtworkRegistered events raised by the ArtRegistry contract.
type ArtRegistryArtworkRegisteredIterator struct {
	Event *ArtRegistryArtworkRegistered // Event containing the contract specifics and raw log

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
func (it *ArtRegistryArtworkRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ArtRegistryArtworkRegistered)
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
		it.Event = new(ArtRegistryArtworkRegistered)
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
func (it *ArtRegistryArtworkRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ArtRegistryArtworkRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ArtRegistryArtworkRegistered represents a ArtworkRegistered event raised by the ArtRegistry contract.
type ArtRegistryArtworkRegistered struct {
	Id             *big.Int
	RegistryNumber string
	Title          string
	Owner          common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterArtworkRegistered is a free log retrieval operation binding the contract event 0x41e085a2f4b2ea8b9558e809dbac277bbafd74b106b645cddc0c86b3533325b0.
//
// Solidity: event ArtworkRegistered(uint256 indexed id, string registryNumber, string title, address indexed owner)
func (_ArtRegistry *ArtRegistryFilterer) FilterArtworkRegistered(opts *bind.FilterOpts, id []*big.Int, owner []common.Address) (*ArtRegistryArtworkRegisteredIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _ArtRegistry.contract.FilterLogs(opts, "ArtworkRegistered", idRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return &ArtRegistryArtworkRegisteredIterator{contract: _ArtRegistry.contract, event: "ArtworkRegistered", logs: logs, sub: sub}, nil
}

// WatchArtworkRegistered is a free log subscription operation binding the contract event 0x41e085a2f4b2ea8b9558e809dbac277bbafd74b106b645cddc0c86b3533325b0.
//
// Solidity: event ArtworkRegistered(uint256 indexed id, string registryNumber, string title, address indexed owner)
func (_ArtRegistry *ArtRegistryFilterer) WatchArtworkRegistered(opts *bind.WatchOpts, sink chan<- *ArtRegistryArtworkRegistered, id []*big.Int, owner []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _ArtRegistry.contract.WatchLogs(opts, "ArtworkRegistered", idRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ArtRegistryArtworkRegistered)
				if err := _ArtRegistry.contract.UnpackLog(event, "ArtworkRegistered", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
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

// ParseArtworkRegistered is a log parse operation binding the contract event 0x41e085a2f4b2ea8b9558e809dbac277bbafd74b106b645cddc0c86b3533325b0.
//
// Solidity: event ArtworkRegistered(uint256 indexed id, string registryNumber, string title, address indexed owner)
func (_ArtRegistry *ArtRegistryFilterer) ParseArtworkRegistered(log types.Log) (*ArtRegistryArtworkRegistered, error) {
	event := new(ArtRegistryArtworkRegistered)
	if err := _ArtRegistry.contract.UnpackLog(event, "ArtworkRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ArtRegistryArtworkStatusUpdatedIterator is returned from FilterArtworkStatusUpdated and is used to iterate over the raw logs and unpacked data for ArtworkStatusUpdated events raised by the ArtRegistry contract.
type ArtRegistryArtworkStatusUpdatedIterator struct {
	Event *ArtRegistryArtworkStatusUpdated // Event containing the contract specifics and raw log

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
func (it *ArtRegistryArtworkStatusUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ArtRegistryArtworkStatusUpdated)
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
		it.Event = new(ArtRegistryArtworkStatusUpdated)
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
func (it *ArtRegistryArtworkStatusUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ArtRegistryArtworkStatusUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ArtRegistryArtworkStatusUpdated represents a ArtworkStatusUpdated event raised by the ArtRegistry contract.
type ArtRegistryArtworkStatusUpdated struct {
	Id        *big.Int
	OldStatus uint8
	NewStatus uint8
	UpdatedBy common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterArtworkStatusUpdated is a free log retrieval operation binding the contract event 0xe25e1ce6c098b5cffa53435a9f655168e0896e8fcacf7291262a01bddf869686.
//
// Solidity: event ArtworkStatusUpdated(uint256 indexed id, uint8 oldStatus, uint8 newStatus, address indexed updatedBy)
func (_ArtRegistry *ArtRegistryFilterer) FilterArtworkStatusUpdated(opts *bind.FilterOpts, id []*big.Int, updatedBy []common.Address) (*ArtRegistryArtworkStatusUpdatedIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	var updatedByRule []interface{}
	for _, updatedByItem := range updatedBy {
		updatedByRule = append(updatedByRule, updatedByItem)
	}

	logs, sub, err := _ArtRegistry.contract.FilterLogs(opts, "ArtworkStatusUpdated", idRule, updatedByRule)
	if err != nil {
		return nil, err
	}
	return &ArtRegistryArtworkStatusUpdatedIterator{contract: _ArtRegistry.contract, event: "ArtworkStatusUpdated", logs: logs, sub: sub}, nil
}

// WatchArtworkStatusUpdated is a free log subscription operation binding the contract event 0xe25e1ce6c098b5cffa53435a9f655168e0896e8fcacf7291262a01bddf869686.
//
// Solidity: event ArtworkStatusUpdated(uint256 indexed id, uint8 oldStatus, uint8 newStatus, address indexed updatedBy)
func (_ArtRegistry *ArtRegistryFilterer) WatchArtworkStatusUpdated(opts *bind.WatchOpts, sink chan<- *ArtRegistryArtworkStatusUpdated, id []*big.Int, updatedBy []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	var updatedByRule []interface{}
	for _, updatedByItem := range updatedBy {
		updatedByRule = append(updatedByRule, updatedByItem)
	}

	logs, sub, err := _ArtRegistry.contract.WatchLogs(opts, "ArtworkStatusUpdated", idRule, updatedByRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ArtRegistryArtworkStatusUpdated)
				if err := _ArtRegistry.contract.UnpackLog(event, "ArtworkStatusUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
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

// ParseArtworkStatusUpdated is a log parse operation binding the contract event 0xe25e1ce6c098b5cffa53435a9f655168e0896e8fcacf7291262a01bddf869686.
//
// Solidity: event ArtworkStatusUpdated(uint256 indexed id, uint8 oldStatus, uint8 newStatus, address indexed updatedBy)
func (_ArtRegistry *ArtRegistryFilterer) ParseArtworkStatusUpdated(log types.Log) (*ArtRegistryArtworkStatusUpdated, error) {
	event := new(ArtRegistryArtworkStatusUpdated)
	if err := _ArtRegistry.contract.UnpackLog(event, "ArtworkStatusUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ArtRegistryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the ArtRegistry contract.
type ArtRegistryOwnershipTransferredIterator struct {
	Event *ArtRegistryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *ArtRegistryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ArtRegistryOwnershipTransferred)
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
		it.Event = new(ArtRegistryOwnershipTransferred)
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
func (it *ArtRegistryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ArtRegistryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ArtRegistryOwnershipTransferred represents a OwnershipTransferred event raised by the ArtRegistry contract.
type ArtRegistryOwnershipTransferred struct {
	Id            *big.Int
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x16b85f49bf01212961345d3016c9a531894accf62eb7680f2045d79185cc0ec0.
//
// Solidity: event OwnershipTransferred(uint256 indexed id, address indexed previousOwner, address indexed newOwner)
func (_ArtRegistry *ArtRegistryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, id []*big.Int, previousOwner []common.Address, newOwner []common.Address) (*ArtRegistryOwnershipTransferredIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ArtRegistry.contract.FilterLogs(opts, "OwnershipTransferred", idRule, previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &ArtRegistryOwnershipTransferredIterator{contract: _ArtRegistry.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x16b85f49bf01212961345d3016c9a531894accf62eb7680f2045d79185cc0ec0.
//
// Solidity: event OwnershipTransferred(uint256 indexed id, address indexed previousOwner, address indexed newOwner)
func (_ArtRegistry *ArtRegistryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *ArtRegistryOwnershipTransferred, id []*big.Int, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ArtRegistry.contract.WatchLogs(opts, "OwnershipTransferred", idRule, previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ArtRegistryOwnershipTransferred)
				if err := _ArtRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x16b85f49bf01212961345d3016c9a531894accf62eb7680f2045d79185cc0ec0.
//
// Solidity: event OwnershipTransferred(uint256 indexed id, address indexed previousOwner, address indexed newOwner)
func (_ArtRegistry *ArtRegistryFilterer) ParseOwnershipTransferred(log types.Log) (*ArtRegistryOwnershipTransferred, error) {
	event := new(ArtRegistryOwnershipTransferred)
	if err := _ArtRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
