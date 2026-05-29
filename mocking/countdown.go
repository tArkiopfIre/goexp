package main

import (
    "fmt"
    "io"
    "os"
    "time"
)
const finalword = "Go!"
const countdownstart = 3
type Sleeper interface {
    Sleep()
}

type SpySleeper struct {
    Calls int
}

type DefaultSleeper struct{}

func (d *DefaultSleeper) Sleep() {
    time.Sleep(1 * time.Second)
}
func (s *SpySleeper) Sleep() {
    s.Calls++
}
func Countdown(out io.Writer, sleeper Sleeper) {
    for i:=countdownstart;i>0;i-- {
        sleeper.Sleep()
    }

    for i:= countdownstart;i>0;i-- {
        fmt.Fprintln(out, i)
    }
    fmt.Fprint(out, finalword)
}
type SpyCountdownOperations struct {
    Calls []string
}

func (s *SpyCountdownOperations) Sleep() {
    s.Calls = append(s.Calls,sleep)
}

func (s *SpyCountdownOperations) Write(p []byte) (n int,err error) {
    s.Calls = append(s.Calls, write)
    return
}

const write = "write"
const sleep = "sleep"

type ConfigurableSleeper struct {
    duration time.Duration
    sleep    func(time.Duration)
}

type SpyTime struct {
    durationSlept time.Duration
}

func (s *SpyTime) SetDurationSlept(duration time.Duration) {
    s.durationSlept = duration
}
func main() {
    sleeper := &DefaultSleeper{}
    Countdown(os.Stdout)
}