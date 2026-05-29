package main

import (
    "net/http"
    "fmt"
    "strings"
    "encoding/json"
)

const jsonContentType = "application/json"

type PlayerStore interface {
    GPscore(name string) int
    RecWin(name string)
    GetLeague() League
}
type Player struct {
    Name string
    Wins int
}
type PlayerHandler struct {
    store PlayerStore
    http.Handler
}
func NewPlayerServer(store PlayerStore) *PlayerHandler {
    p := new(PlayerHandler)

    p.store = store
    router := http.NewServeMux()
    router.Handle("/league", http.HandlerFunc(p.leagueHandler))
    router.Handle("/players/", http.HandlerFunc(p.playershandler))
    p.Handler = router
    return p

}

func (p *PlayerHandler) leagueHandler(w http.ResponseWriter,r *http.Request) {
    w.Header().Set("content-type",jsonContentType)
    json.NewEncoder(w).Encode(p.store.GetLeague())

}
func (p *PlayerHandler) getLeagueTable() League {
    return League{
        {"Chris", 20},
    }
}
func (p *PlayerHandler) playershandler(w http.ResponseWriter, r *http.Request) {
    player := strings.TrimPrefix(r.URL.Path,"/players/")
        switch r.Method {
        case http.MethodPost:
            p.processWin(w, player)
        case http.MethodGet:
            p.showScore(w, player)
            }
}
func (p *PlayerHandler) processWin(w http.ResponseWriter,player string) {

    p.store.RecWin(player)
    w.WriteHeader(http.StatusAccepted)
}
func (p *PlayerHandler) showScore(w http.ResponseWriter,player string) {

     score := p.store.GPscore(player)
     if score == 0 {
        w.WriteHeader(http.StatusNotFound)
     }
     fmt.Fprint(w, score)
}

