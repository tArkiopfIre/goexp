package main

import (
    "testing"

    "reflect"
    )

func TestSum(t *testing.T) {

	t.Run("collection of 5 numbers", func(t *testing.T) {
		numbers := []int{1, 2, 3, 4, 5}

		got := Sum(numbers)
		want := 15

		if got != want {
			t.Errorf("got %d want %d given, %v", got, want, numbers)
		}
	})

	t.Run("collection of any size", func(t *testing.T) {
		numbers := []int{1, 2, 3}

		got := Sum(numbers)
		want := 6

		if got != want {
			t.Errorf("got %d want %d given, %v", got, want, numbers)
		}
	})

}

func TestBadBank(t *testing.T) {
	var (
		riya  = Account{Name: "Riya", Balance: 100}
		chris = Account{Name: "Chris", Balance: 75}
		adil  = Account{Name: "Adil", Balance: 200}

		transactions = []Transaction{
			NewTransaction(chris, riya, 100),
			NewTransaction(adil, chris, 25),
		}
	)

	newBalanceFor := func(account Account) float64 {
		return NewBalanceFor(account, transactions).Balance
	}

	AssertEqual(t, newBalanceFor(riya), 200)
	AssertEqual(t, newBalanceFor(chris), 0)
	AssertEqual(t, newBalanceFor(adil), 175)
}

func AssertEqual(t *testing.T, got,want float64) {
    t.Helper()
    if got != want {
        t.Errorf("got %f,want %f",got,want)
    }
}

func TestSumAllTails(t *testing.T){

    checkSum := func(t *testing.T, got,want []int){
        t.Helper()
        if !reflect.DeepEqual(got,want){
            t.Errorf("got %v want %v",got,want)
        }
    }
    t.Run("make the sums of tails of ", func(t *testing.T) {
        got := SumAllTails([]int{1,2},[]int{0,9})
        want:= []int{2,9}
        checkSum(t,got,want)
    })

    t.Run("Safely sum empty slices", func(t *testing.T) {
        got := SumAllTails([]int{}, []int{3,4,5})
        want := []int{0, 9}
        checkSum(t,got,want)
    })
}