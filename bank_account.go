package main

import (
	"fmt"
	"sync"
)

// BankAccount represents one shared account and its balance.
type BankAccount struct {
	AccountHolder string  // Name of the person who owns the account.
	balance       float64 // Balance is shared by all transaction goroutines.
	mu            sync.Mutex
	// The Mutex prevents simultaneous access from corrupting the shared balance.
}

// Deposit is a method so deposits update the balance belonging to this account.
func (account *BankAccount) Deposit(amount float64) {
	account.mu.Lock()         // Lock prevents another transaction from changing balance now.
	defer account.mu.Unlock() // Unlock when this method returns, even if it changes later.

	account.balance += amount
	fmt.Printf("Deposit of $%.2f successful. Balance: $%.2f\n", amount, account.balance)
}

// Withdraw is a method so withdrawals check and update this account's balance together.
func (account *BankAccount) Withdraw(amount float64) {
	account.mu.Lock()         // Lock protects both the funds check and the balance update.
	defer account.mu.Unlock() // Always release the lock, including after insufficient funds.

	// Checking funds while locked prevents another transaction changing the balance mid-check.
	if account.balance >= amount {
		account.balance -= amount
		fmt.Printf("Withdrawal of $%.2f successful. Balance: $%.2f\n", amount, account.balance)
	} else {
		fmt.Printf("Withdrawal of $%.2f unsuccessful: insufficient balance. Balance: $%.2f\n", amount, account.balance)
	}
}

// CheckBalance reads the shared balance safely and returns the value.
func (account *BankAccount) CheckBalance() float64 {
	account.mu.Lock()         // A read also needs protection while another goroutine may write.
	defer account.mu.Unlock() // Release the lock after retrieving the balance.

	fmt.Printf("Current balance: $%.2f\n", account.balance)
	return account.balance
}

func main() {
	// Every goroutine uses this same account so they all transact on one shared balance.
	account := &BankAccount{
		AccountHolder: "Alex Morgan",
		balance:       500.00,
	}

	type transaction struct {
		deposit bool
		amount  float64
	}

	transactions := []transaction{
		{deposit: true, amount: 120.00},
		{amount: 200.00},
		{deposit: true, amount: 80.00},
		{amount: 350.00},
		{deposit: true, amount: 150.00},
		{amount: 400.00},
		{deposit: true, amount: 250.00},
		{amount: 500.00},
		{deposit: true, amount: 100.00},
		{amount: 300.00},
	}

	var wg sync.WaitGroup
	for _, current := range transactions {
		wg.Add(1) // Count each transaction before starting its goroutine.
		go func(tx transaction) {
			defer wg.Done() // Tell the WaitGroup this transaction has finished.
			if tx.deposit {
				account.Deposit(tx.amount)
			} else {
				account.Withdraw(tx.amount)
			}
		}(current) // Pass the transaction explicitly to avoid variable capture.
	}

	wg.Wait() // Block until every transaction goroutine has completed.
	fmt.Printf("\nAll transactions completed for %s.\n", account.AccountHolder)
	fmt.Printf("Final account balance: $%.2f\n", account.CheckBalance())
}
