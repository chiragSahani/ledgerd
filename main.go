package main

import (
	"errors"
	"fmt"
)

var ErrInvalidAmount = errors.New("amount must be greater than zero")
var ErrInsufficientFunds = errors.New("insufficient funds")

type Account struct {
	ID      int
	Name    string
	Balance int // in paise, never float
}

func Transfer(from, to *Account, amount int) error {
	// 1. if amount is zero or less, return ErrInvalidAmount
	if amount <= 0 {
		return ErrInvalidAmount
	}
	// 2. if from.Balance is less than amount, return ErrInsufficientFunds
	if from.Balance < amount {
		return ErrInsufficientFunds
	}
	// 3. subtract amount from from.Balance, add amount to to.Balance
	from.Balance = from.Balance - amount
	to.Balance = to.Balance + amount
	// 4. return nil
	return nil
}

func ProcessTransfer(from, to *Account, amount int) error {
	err := Transfer(from, to, amount)
	if err != nil {
		return fmt.Errorf("Transfer from %s to %s failed: %w", from.Name, to.Name, err)

	}
	return nil
}

func main() {
	a := &Account{ID: 1, Name: "Chirag", Balance: 10000}
	b := &Account{ID: 2, Name: "Rahul", Balance: 5000}

	err := ProcessTransfer(a, b, 99999)
	fmt.Println(err)
	fmt.Println(errors.Is(err, ErrInsufficientFunds))
	fmt.Println(err == ErrInsufficientFunds)
}
