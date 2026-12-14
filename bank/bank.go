package bank

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	transactions  []string
}

func NewBankAccount(accountNumber, holderName string) *BankAccount {
	return &BankAccount{
		AccountNumber: accountNumber,
		HolderName:    holderName,
		Balance:       0,
		transactions:  []string{},
	}
}

func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.transactions = append(a.transactions, fmt.Sprintf("Deposit: +%.2f (Balance: %.2f)", amount, a.Balance))
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return errors.New("insufficient funds")
	}
	a.Balance -= amount
	a.transactions = append(a.transactions, fmt.Sprintf("Withdraw: -%.2f (Balance: %.2f)", amount, a.Balance))
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func (a *BankAccount) GetTransactions() []string {
	return a.transactions
}

func RunMenu(acc *BankAccount) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Printf("\nBank Account [%s - %s]\n", acc.AccountNumber, acc.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("Amount to deposit: ")
			scanner.Scan()
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid number format")
				continue
			}
			if err := acc.Deposit(amount); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Deposited %.2f successfully.\n", amount)
			}

		case "2":
			fmt.Print("Amount to withdraw: ")
			scanner.Scan()
			amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: invalid number format")
				continue
			}
			if err := acc.Withdraw(amount); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Withdrew %.2f successfully.\n", amount)
			}

		case "3":
			fmt.Printf("Current balance: %.2f\n", acc.GetBalance())

		case "4":
			history := acc.GetTransactions()
			if len(history) == 0 {
				fmt.Println("No transactions yet.")
				continue
			}
			fmt.Println("Transaction history:")
			for i, t := range history {
				fmt.Printf("%d. %s\n", i+1, t)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option, please try again.")
		}
	}
}
