package main

import (
    "testing"
    "os"
)
func TestFileSystemStore(t *testing.T) {

      t.Run("league from a reader", func(t *testing.T) {
        database, cleanDatabase := createTempFile(t,`[
               {"Name": "Cleo", "Wins": 10},
               {"Name": "Chris", "Wins": 33}
        ]`)
        defer cleanDatabase()

        store, _  := NewFileSystemPlayerStore(database)
        got := store.GetLeague()

        want := []Player{

            {"Chris", 33},
            {"Cleo", 10},
        }

        AssertLeague(t, got, want)

        got = store.GetLeague()
        AssertLeague(t, got,want)

      })

      t.Run("get player score", func(t *testing.T) {
            database, cleanDatabase := createTempFile(t,`[
                {"Name": "Cleo", "Wins": 10},
                {"Name": "Chris", "Wins": 33}]`)
            defer cleanDatabase()
            store, _ := NewFileSystemPlayerStore(database)
            got := store.GPscore("Chris")
            want := 33
            AssertSEquals(t, got, want)

      })

      t.Run("store wins for existing players", func(t *testing.T) {
        database, cleanDatabase := createTempFile(t, `[
		{"Name": "Cleo", "Wins": 10},
		{"Name": "Chris", "Wins": 33}]`)

		defer cleanDatabase()
		store, _ := NewFileSystemPlayerStore(database)
		store.RecWin("Chris")
		got := store.GPscore("Chris")
		want := 34
		AssertSEquals(t,got,want)
      })
      t.Run("Recording wins for new players", func(t *testing.T){
        database, cleanDatabase := createTempFile(t, `[
		{"Name": "Cleo", "Wins": 10},
		{"Name": "Chris", "Wins": 33}]`)

		defer cleanDatabase()
		store,_ := NewFileSystemPlayerStore(database)
		store.RecWin("Pepper")

		got := store.GPscore("Pepper")
		want:= 1
        AssertSEquals(t, got, want)
      })
      t.Run("Works with empty file", func(t *testing.T) {
        database, cleanDatabase := createTempFile(t,"")
        defer cleanDatabase()

        _, err := NewFileSystemPlayerStore(database)

        AssertNoError(t, err)

      })
      t.Run("league sorted", func(t *testing.T) {
        database, cleanDatabase := createTempFile(t, `[
		{"Name": "Cleo", "Wins": 10},
		{"Name": "Chris", "Wins": 33}]`)
	defer cleanDatabase()

	store, err := NewFileSystemPlayerStore(database)

	AssertNoError(t, err)

	got := store.GetLeague()

	want := League{
		{"Chris", 33},
		{"Cleo", 10},
	}

	AssertLeague(t, got, want)

	// read again
	got = store.GetLeague()
	AssertLeague(t, got, want)


      })
}
func createTempFile(t testing.TB, initialData string) (*os.File, func()) {
        t.Helper()

        tmpfile, err := os.CreateTemp("","db")

        if err != nil {
            t.Fatalf("could not create temp file %v", err)
        }

        tmpfile.Write([]byte(initialData))
        removeFile := func() {
            tmpfile.Close()
            os.Remove(tmpfile.Name())
        }

        return tmpfile, removeFile
}
func AssertSEquals(t testing.TB, got,want int) {
    t.Helper()
    if got != want {
        t.Errorf("got %d want %d",got,want)
    }

}

func AssertNoError(t testing.TB, err error) {
    t.Helper()
    if err != nil {
        t.Fatalf("didn't expect an error but got one, %v", err)
    }
}