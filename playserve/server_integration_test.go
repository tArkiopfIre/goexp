package main

import (
    "net/http"
    "net/http/httptest"
    "testing"
)


func TestRecordingWinsAndRetrievingThem(t *testing.T) {
    database, cleanDatabase := createTempFile(t,`[]`)
    defer cleanDatabase()
    store, _ := NewFileSystemPlayerStore(database)
    server := NewPlayerServer(store)
    player := "Pepper"

    server.ServeHTTP(httptest.NewRecorder(), newPostWinRequest(player))
    server.ServeHTTP(httptest.NewRecorder(), newPostWinRequest(player))
    server.ServeHTTP(httptest.NewRecorder(), newPostWinRequest(player))

    t.Run("get score", func(t *testing.T) {
        resp := httptest.NewRecorder()
        server.ServeHTTP(resp, newGetScoreRequest(player))
        AssertStatus(t, resp.Code, http.StatusOK)
        AssertEquals(t, resp.Body.String(), "3")
    })

    t.Run("get league", func(t *testing.T) {
        resp := httptest.NewRecorder()
        server.ServeHTTP(resp, newLeagueRequest())
        AssertStatus(t, resp.Code, http.StatusOK)

        got := getLeagueFromResponse(t, resp.Body)
        want := League{
            {"Pepper", 3},
        }
        AssertLeague(t, got, want)
    })

}