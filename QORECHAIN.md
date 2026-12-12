# go-ethereum as built into QoreChain

This branch is the go-ethereum source compiled into the QoreChain node
(`qorechaind`) release binaries, published to meet the source obligation of the
GNU Lesser General Public License v3 (see `COPYING.LESSER`; the command line
tools under `cmd/` are GPL v3, see `COPYING`). QoreChain does not ship those
tools.

- Base: `github.com/cosmos/go-ethereum` tag `v1.16.2-cosmos-1`, the version
  `qorechain-core` replaces `github.com/ethereum/go-ethereum` with in its
  `go.mod`.
- On top of it, four changes, one commit each:
  1. `core/vm`: optional `SelfDestructGuard` on the StateDB.
  2. `core/vm`: optional read-only flag for a precompile reached by CALL inside
     a static context (`PrecompileStaticReadOnly`).
  3. `core/vm`: optional charge for a precompile's input before it is copied
     (`PrecompileInputCharge`).
  4. `p2p/nat`: the `stun` mechanism removed.

  Each hook is used only when the StateDB implements its interface; without it
  the upstream behaviour is unchanged.
- Used by: QoreChain node releases v3.2.9 and v3.2.10 (mainnet
  `qorechain-vladi` runs v3.2.10). v3.2.8 carried changes 1 to 3 only.

Known test difference: change 3 reads the StateDB through the EVM, so the
upstream unit tests in `core/vm` that run a precompile with a nil EVM
(`TestPrecompiled*`, `TestPrecompileBlake2FMalformedInput`) panic. The node
always runs precompiles through an EVM. The code here is kept exactly as it is
compiled into the release binaries.

Licence: unchanged from go-ethereum. These changes are under the same licence
as the files they modify.
