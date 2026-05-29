package main

import "fmt"
import "errors"

var ErrInsufficientFunds = errors.New("cannot withdraw,insufficient funds")
type BitCoin int

type Wallet struct{
    balance BitCoin
}

type Stringer interface {
    String() string
}

func (b BitCoin) String() string {
    return fmt.Sprintf("%d BTC",b)
}

func (w *Wallet) Deposit(amount BitCoin) {
    w.balance+=amount

}

func (w *Wallet) Balance() BitCoin {
    return w.balance
}


func (w *Wallet) Withdraw(amount BitCoin) error {
    if w.balance < amount {
        return ErrInsufficientFunds
    }
    w.balance-=amount
    return nil
}