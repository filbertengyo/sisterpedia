package monoclock_test

import (
	"fmt"
	"time"

	"github.com/filbertengyo/sisterpedia/pkg/monoclock"
)

func ExampleNow() {
	start := monoclock.Now()
	time.Sleep(time.Millisecond)
	end := monoclock.Now()
	fmt.Println(end > start)
	// Output: true
}

func ExampleSince() {
	start := monoclock.Now()
	time.Sleep(2 * time.Millisecond)
	elapsed := monoclock.Since(start)
	fmt.Println(elapsed >= 2*time.Millisecond)
	// Output: true
}

func ExampleBetween() {
	start, end := int64(1_000), int64(251_000) // nanoseconds
	fmt.Println(monoclock.Between(start, end))
	// Output: 250µs
}
