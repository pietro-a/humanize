package duration_test

import (
	"fmt"
	"log"

	"github.com/pietro-a/humanize/pkg/duration"
)

func ExampleNew() {
	d, err := duration.New("1h28m")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(d.Seconds())
	fmt.Println(d.Duration())

	// Output:
	// 5280
	// 1h28m0s
}
