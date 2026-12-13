# ledgerd

A small double-entry ledger service written in Go.

> **Status: work in progress.** I am building this while learning Go backend development. Features are added step by step, and the roadmap below shows what is done and what is next.

## Why this project

Money code has strict rules: balances must never go negative by mistake, amounts must not use floats, and the same request must not be applied twice. I am building `ledgerd` to practise these problems properly instead of with toy examples.

## Current features

- [x] `Account` with a balance stored as an integer (paise, not float)
- [x] `Transfer` between two accounts
- [x] Clear errors: `ErrInvalidAmount`, `ErrInsufficientFunds`

## Roadmap

- [ ] Wrap errors with context (`%w`) and check them with `errors.Is`
- [ ] Split code into packages
- [ ] Unit tests
- [ ] HTTP API (create account, transfer, get balance)
- [ ] PostgreSQL with database transactions
- [ ] Idempotency keys (same request twice = one effect)
- [ ] Dockerfile and GitHub Actions CI

## Run it

```bash
git clone https://github.com/[your-username]/ledgerd.git
cd ledgerd
go run .
```

Requires Go [your version, check with `go version`].

## Design decisions

- **Money is stored as an integer in paise.** Floats cause rounding errors, for example `0.1 + 0.2 != 0.3`.
- **Errors are values.** Each failure case has its own named error, so callers can check it with `errors.Is`.

## What I want to improve next

Add tests first, then move from in-memory accounts to a real database.

## About me

[Your name], backend engineer, switching to Go. [LinkedIn link]
