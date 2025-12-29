package namespacer_test

import (
	"fmt"

	"github.com/kendfss/namespacer"
)

func ExampleSpace() {
	// Assuming "go.mod" exists
	newPath, _ := namespacer.Space("go.mod")
	fmt.Println(newPath)
	// Output: go_2.mod
}

func ExampleExt() {
	fmt.Println(namespacer.Ext("archive.tar.gz"))
	// Output: .tar.gz
}
