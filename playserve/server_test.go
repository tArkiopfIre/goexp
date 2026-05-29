package main

import (
    "testing"
    "net/http"
    "net/http/httptest"
    "fmt"
    "encoding/json"
    "reflect"
    "io"
)
type StubPlayerStore struct {
    scores map[string]int
    winCalls []string
    league League
}

func (s *StubPlayerStore) GPscore(name string) int{
    score := s.scores[name]
    return score
}

func (s *StubPlayerStore) RecWin(name string) {
    s.winCalls = append(s.winCalls, name)
}

func (s *StubPlayerStore) GetLeague() League {
    return s.league
}
func TestGETPLayers(t *testing.T) {
    store  := StubPlayerStore{
        map[string]int{
        "Pepper" : 20,
        "Floyd" : 10,
        },nil,nil,

    }
    server := NewPlayerServer(&store)
    t.Run("return Pepper's scores", func(t *testing.T){
        request := newGetScoreRequest("Pepper")
        response := httptest.NewRecorder()

        server.ServeHTTP(response, request)
        AssertEquals(t,response.Body.String(),"20")

    })
    t.Run("return Floyd's scores", func(t *testing.T){
        request := newGetScoreRequest("Floyd")
        response := httptest.NewRecorder()

        (*server).ServeHTTP(response, request)

        AssertEquals(t,response.Body.String(),"10")

    })
//     t.Run("returns 404 on missing Players", func(t *testing.T){
//         request := newGetScoreRequest("Apollo")
//         response := httptest.NewRecorder()
//
//         server.ServeHTTP(response, request)
//         got := response.Code
//         want := http.StatusNotFound
//
//         if got != want {
//             t.Errorf("got status %d, want %d",got,want)
//         }
//     })

}
func TestStoreWins(t *testing.T) {
    store := StubPlayerStore{
        map[string]int{},
        nil,nil,
    }
    server := NewPlayerServer(&store)
    t.Run("it records wins on POST", func(t *testing.T) {
        player := "Pepper"

        req := newPostWinRequest(player)
        resp := httptest.NewRecorder()
        server.ServeHTTP(resp, req)

        AssertStatus(t, resp.Code, http.StatusAccepted)
        if len(store.winCalls) != 1 {
			t.Fatalf("got %d calls to RecordWin want %d", len(store.winCalls), 1)
		}

		if store.winCalls[0] != player {
			t.Errorf("did not store correct winner got %q want %q", store.winCalls[0], player)
		}

    })
    
}

func TestLeague(t *testing.T) {

    t.Run("It returns the league table as JSON", func(t *testing.T) {
        wantedLeague := League{
            {"Cleo", 32},
            {"Chris", 20},
            {"Tiest", 14},
        }

        store := StubPlayerStore{nil,nil, wantedLeague}
        server := NewPlayerServer(&store)

        req := newLeagueRequest()
        resp := httptest.NewRecorder()

        server.ServeHTTP(resp,req)

        got := getLeagueFromResponse(t, resp.Body)
        AssertContentType(t,resp,jsonContentType)
        AssertStatus(t, resp.Code,http.StatusOK)
        AssertLeague(t, got, wantedLeague)
    })
}
func getLeagueFromResponse(t testing.TB, body io.Reader) (league League) {
    t.Helper()
    err := json.NewDecoder(body).Decode(&league)

    if err != nil {
        t.Fatalf("unable to parse response from server %q into slice of Player, '%v'", body, err)
    }

    return
}
func AssertContentType(t testing.TB, resp *httptest.ResponseRecorder,want string){
    t.Helper()

    if resp.Result().Header.Get("content-type")!="application/json" {
        t.Errorf("response did not have content-type of application/json, got %v",want)
    }
}
func AssertLeague(t testing.TB, got,want League) {
    t.Helper()
    if !reflect.DeepEqual(got,want) {
        t.Errorf("got %v want %v",got,want)
    }
}
func newLeagueRequest() *http.Request {
    req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("/league"),nil)
    return req
}
func newPostWinRequest(name string) *http.Request {
	req, _ := http.NewRequest(http.MethodPost, fmt.Sprintf("/players/%s", name), nil)
	return req
}
func newGetScoreRequest(name string) *http.Request {
    req, _ := http.NewRequest(http.MethodGet,fmt.Sprintf("/players/%s",name),nil)
    return req

}
func AssertStatus(t testing.TB, got,want int) {
    t.Helper()
    if got != want {
        t.Errorf("got status %d, want %d",got,want)
    }
}
func AssertEquals(t testing.TB,got,want string) {
    t.Helper()
    if got != want {
        t.Errorf("got %q,want %q",got,want)
    }
}