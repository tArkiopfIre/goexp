package iteration

import "testing"
import "fmt"
func TestRepeat(t *testing.T) {
    repeated := Repeat("a",6)
    expected := "aaaaaa"

    if repeated != expected {
            t.Errorf("expected %q but got %q", expected, repeated)
    }
}
func BenchmarkRepeat(b *testing.B) {
    for b.Loop() {
        Repeat("a",6)
    }
}
func ExampleRepeat() {
    repeated := Repeat("a",6)
    fmt.Println(repeated)
    // output: aaaaaa
}