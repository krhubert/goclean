package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	a := flag.Int("a", 2, "int flag")
	b := flag.Bool("b", true, "bool flag")
	c := flag.String("c", "cs", "string flag")
	flag.Parse()
	flag.Parse()

	for i, arg := range os.Args {
		fmt.Printf("os.Args[%d] = %s\n", i, arg)
	}

	fmt.Println()

	for i, arg := range flag.Args() {
		fmt.Printf("flag.Args[%d] = %s\n", i, arg)
	}

	fmt.Println()

	fmt.Printf("flag a = %d\n", *a)
	fmt.Printf("flag b = %t\n", *b)
	fmt.Printf("flag c = %s\n", *c)
}
