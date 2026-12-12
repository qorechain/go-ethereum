package vm

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/holiman/uint256"
)

// SelfDestructGuard is implemented by a StateDB that may refuse a
// SELFDESTRUCT before it moves the account's balance: an application that
// authorises value per account has to see this outflow at the moment it
// happens, like a CALL carrying value (CanTransfer). A refusal fails the
// frame as a REVERT does: its state changes are undone, the remaining gas
// goes back to the caller, and the caller sees a failed call.
//
// A StateDB that does not implement it, or answers nil, keeps the historical
// behaviour exactly.
type SelfDestructGuard interface {
	SelfDestructAllowed(account, beneficiary common.Address, balance *uint256.Int) error
}

func selfDestructGuard(db StateDB, account, beneficiary common.Address, balance *uint256.Int) error {
	g, ok := db.(SelfDestructGuard)
	if !ok {
		return nil
	}
	if g.SelfDestructAllowed(account, beneficiary, balance) != nil {
		return ErrExecutionReverted
	}
	return nil
}
