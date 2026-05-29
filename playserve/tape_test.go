package main

import (
        "testing"
        "io"
        )
func TestTape_Write(t *testing.T) {
    file, clean := createTempFile(t,"12345")
    defer clean()

    tape := &tape{file}

    tape.Write([]byte("abc"))

    file.Seek(0, io.SeekStart)
    newFileContent, _ := io.ReadAll(file)

    got:= string(newFileContent)
    want := "abc"

    if got != want {
        t.Errorf("got %q want %q",got,want)
    }
}