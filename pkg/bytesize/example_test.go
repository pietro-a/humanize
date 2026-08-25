package bytesize_test

import (
	"fmt"
	"log"

	"github.com/pietro-a/humanize/pkg/bytesize"
)

func ExampleByteSize() {
	size, err := bytesize.New("120MiB")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(size.Bytes())
	fmt.Println(size.IEC())
	fmt.Println(size.SI())

	// Output:
	// 125829120
	// 120MiB
	// 125.83MB
}
