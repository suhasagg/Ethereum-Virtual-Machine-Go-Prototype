# EVM Go Prototype From Scratch

This repository is prototype of an Ethereum-like EVM execution system written from scratch in Go.

## What This Prototype Implements

- Account-based state model
- Externally owned accounts and contract accounts
- Balances, nonces, contract bytecode, and storage
- Transaction validation
- Gas limit and gas price accounting
- Block execution
- Transaction receipts
- Simplified Merkle Patricia Trie-style state root
- Per-account simplified storage trie root
- State root and block hash prototype
- Minimal stack-based EVM interpreter
- Unit tests
- End-to-end tests

## Project Structure

```text
evm-go-prototype/
├── cmd/
│   └── demo/
│       └── main.go              # runnable demo
├── core/
│   ├── chain.go                 # block and transaction execution
│   ├── chain_test.go            # core unit tests
│   └── types.go                 # accounts, state, tx, receipt, block
├── e2e/
│   └── e2e_test.go              # end-to-end tests
├── trie/
│   ├── trie.go                  # simplified hexary trie implementation
│   └── trie_test.go             # trie unit tests
├── vm/
│   ├── opcodes.go               # opcode constants and gas table
│   ├── vm.go                    # stack-based bytecode interpreter
│   └── vm_test.go               # VM unit tests
├── go.mod
└── README.md
```

## Architecture

```text
                  +-------------------+
                  |   Transactions    |
                  +---------+---------+
                            |
                            v
+-------------+     +-------+--------+      +----------------+
|   Accounts  |<--->| Chain Executor |----->|    Receipts    |
| Balance     |     | ApplyBlock     |      | success/error  |
| Nonce       |     | ApplyTx        |      | gas used       |
| Code        |     +-------+--------+      | return values  |
| Storage     |             |               +----------------+
+-------------+             |
       |                    v
       |              +-----+-----+
       +------------->|   Trie    |
                      | state root|
                      | storage   |
                      +-----+-----+
                            |
                            v
                      +-----+-----+
                      |    VM     |
                      | stack     |
                      | opcodes   |
                      | gas meter |
                      +-----------+
```


## Trie / State Root Layer

The updated prototype now includes a small `trie` package. It is not a full Ethereum Merkle Patricia Trie, but it models the key interview concept:

```text
World State
  address -> encoded account

Encoded Account
  balance
  nonce
  codeHash
  storageRoot

Storage Trie
  storageKey -> storageValue
```

State root flow:

```text
1. Each contract/account storage map is converted into a deterministic storage trie.
2. Each account is encoded as balance + nonce + codeHash + storageRoot.
3. The world state inserts address -> encoded account into a deterministic trie.
4. The world trie root becomes `Block.StateRoot`.
5. Any balance, nonce, code, or storage change produces a different root.
```

Real Ethereum additionally uses RLP encoding, compact hex-prefix path encoding, extension nodes, branch nodes, leaf nodes, secure key hashing, receipts trie, transactions trie, logs bloom, and many more consensus rules. This prototype intentionally keeps those out so the code remains readable.

## Simplified Execution Flow

```text
1. Create genesis state
2. Fund accounts
3. Deploy contract code into an account
4. Submit transactions
5. Chain validates nonce and balance
6. Gas fee is charged upfront
7. Value transfer is applied
8. Contract bytecode executes if present
9. Receipt is generated
10. Block hash and state root are produced
```

## Supported Opcodes

| Opcode | Hex | Meaning |
|---|---:|---|
| STOP | `0x00` | Stop execution |
| ADD | `0x01` | Add two stack values |
| MUL | `0x02` | Multiply two stack values |
| SUB | `0x03` | Subtract two stack values |
| DIV | `0x04` | Divide two stack values |
| BALANCE | `0x31` | Push account balance for a demo address |
| SLOAD | `0x54` | Load contract storage value |
| SSTORE | `0x55` | Store contract storage value |
| PUSH1 | `0x60` | Push one byte to the stack |
| RETURN | `0xf3` | Return current stack values |

## Example Contract Bytecode

This stores `77` at storage key `5`, loads it, and returns it:

```go
[]byte{
    vm.PUSH1, 77,
    vm.PUSH1, 5,
    vm.SSTORE,
    vm.PUSH1, 5,
    vm.SLOAD,
    vm.RETURN,
}
```

Stack/storage behavior:

```text
PUSH1 77    stack = [77]
PUSH1 5     stack = [77, 5]
SSTORE      storage[5] = 77
PUSH1 5     stack = [5]
SLOAD       stack = [77]
RETURN      return [77]
```

## Run Demo

From the project root:

```bash
go run ./cmd/demo
```

Expected output is similar to:

```text
block=1 hash=<hash> success=true return=[7] gas=259
```

## Running Tests

Run all unit and E2E tests:

```bash
go test ./...
```

Run tests with verbose output:

```bash
go test ./... -v
```

Run only VM unit tests:

```bash
go test ./vm -v
```

Run only core chain tests:

```bash
go test ./core -v
```

Run only E2E tests:

```bash
go test ./e2e -v
```

Run E2E tests by name pattern:

```bash
go test ./... -v -run E2E
```

Important: use `./...`, not `./..`.

- `./...` means current module and all subpackages.
- `./..` means parent directory, which may not contain Go files.

## Test Coverage Included

### VM Unit Tests

- Arithmetic bytecode execution
- Storage write/read using `SSTORE` and `SLOAD`
- Out-of-gas failure

### Core Unit Tests

- Native value transfer
- Contract execution transaction
- Bad nonce rejection
- Block creation with receipt and hash

### E2E Tests

- Multiple blocks with transfer and contract state update
- Invalid transaction receipt while later valid transaction still executes
- Parent hash linkage across blocks
- Persistent state across blocks
- State roots changing across blocks

## Core Concepts Mapped to Real Ethereum

| Prototype | Real Ethereum |
|---|---|
| `State.StateRoot()` | World state trie root |
| `Account` | Ethereum account object |
| `Code` | Contract bytecode |
| `Account.StorageRoot()` | Contract storage trie root |
| `Transaction` | Ethereum transaction |
| `Receipt` | Ethereum transaction receipt |
| `Block` | Ethereum block |
| `VM.Execute` | EVM bytecode execution |
| `GasLimit` / `GasPrice` | Gas metering and fee model |

## Important Simplifications

This prototype does not implement:

- Full Ethereum Merkle Patricia Trie path compression
- RLP encoding for trie/account nodes
- RLP encoding
- ECDSA signatures
- Contract creation address derivation
- ABI encoding/decoding
- Event logs/topics compatible with Ethereum
- Full opcode set
- Memory model
- Call stack / `CALL` / `DELEGATECALL`
- Revert snapshot rollback semantics
- EIP-1559 fee market
- Consensus layer
- P2P networking
- JSON-RPC server

## How To Extend This Prototype

Good next improvements:

1. Add ECDSA transaction signatures.
2. Add contract deployment transaction type.
3. Add more opcodes: `MSTORE`, `MLOAD`, `JUMP`, `JUMPI`, `CALL`.
4. Add memory and calldata.
5. Add logs/events with topics.
6. Add state snapshots and rollback on failed execution.
7. Add JSON-RPC endpoints like `eth_sendRawTransaction` and `eth_getTransactionReceipt`.
8. Replace prototype state root with a real Merkle tree or trie.
9. Add block gas limit.
10. Add mempool and miner/block builder.


## Production Notes

For a production-grade EVM client, one would need:

- Deterministic state trie implementation
- Full opcode compatibility
- Fork-aware gas schedule
- Signature validation and replay protection
- Transaction pool
- Block validation rules
- Consensus integration
- P2P networking
- Snap sync / state sync
- JSON-RPC compatibility
- Extensive differential testing against Ethereum clients
