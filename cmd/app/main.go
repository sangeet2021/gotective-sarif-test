// Command app prints the stored message.
package main

import (
	"fmt"

	"example.com/sarif-test/internal/store"
)

func main() { fmt.Println(store.Load()) }
