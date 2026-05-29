package main

type InMemPlayerStore struct {
    store map[string]int
}

func NewInMemPlayerStore() *InMemPlayerStore {
    return &InMemPlayerStore{map[string]int{}}
}

func (i *InMemPlayerStore) RecWin(name string) {
    i.store[name]++
}

func (i *InMemPlayerStore) GPscore(name string) int{
    return i.store[name]
}

func (i *InMemPlayerStore) GetLeague() League {
    var league League
    for name, wins := range i.store{
        league = append(league, Player{name, wins})
    }
    return league
}
