package vm

import "github.com/ethereum/go-ethereum/common"

// PrecompileStaticReadOnly is implemented by a StateDB that wants a stateful
// precompile reached by CALL from inside a static context (below a
// STATICCALL) to be run read-only, as every state change below a STATICCALL
// must fail. Upstream passes readOnly=false to a precompile reached by CALL
// whatever the context, and leaves it to the precompile to find out; a
// precompile that cannot see the interpreter then runs a state-changing
// method inside a view call. A StateDB that does not implement it, or answers
// false, keeps the upstream behaviour, so blocks below an application's
// activation height replay unchanged.
type PrecompileStaticReadOnly interface {
	PrecompileStaticReadOnly() bool
}

// precompileReadOnly is the readOnly flag a precompile reached by CALL gets.
func precompileReadOnly(evm *EVM) bool {
	if evm.interpreter == nil || !evm.interpreter.readOnly {
		return false
	}
	s, ok := evm.StateDB.(PrecompileStaticReadOnly)
	return ok && s.PrecompileStaticReadOnly()
}

// PrecompileInputCharge is implemented by a StateDB that charges a
// precompile call for its input before the input is copied or decoded: a
// call can carry a large input to a precompile that charges a flat price, and
// copying and decoding it is work the flat price does not pay for. The charge
// comes out of the gas supplied to the call; a call that cannot pay it fails
// out of gas, consuming that gas. Zero (or a StateDB that does not implement
// it) keeps the upstream price, so blocks below an application's activation
// height replay unchanged.
type PrecompileInputCharge interface {
	PrecompileInputGas(precompile common.Address, inputLen int) uint64
}
