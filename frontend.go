package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
)

// === MAIN FUNCTION ===
func main() {
	var input string
	var err error
	var expression node
	var result float64

	flag.Parse()
	if flag.Arg(0) != "" {
		input = flag.Arg(0)
	} else {
		scanner := bufio.NewScanner(os.Stdin)
		fmt.Println("Type an expression to evaluate.")
		scanner.Scan()
		input = scanner.Text()
	}

	expression, err = parse(input)

	if err != nil {
		fmt.Println(err)
	} else {
		result = expression.resolve()
		//fmt.Println()
		//fmt.Println("Finished")
		//fmt.Println()
		fmt.Println("Result:", result)
		//fmt.Println()
		//fmt.Println(expression)
	}
}
