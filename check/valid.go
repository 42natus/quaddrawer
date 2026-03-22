package check

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
)

var matches []string
var input []string

func Valid() {
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		input = append(input, scanner.Text())
	}

	if len(input) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	width := strconv.Itoa(len(input[0]))
	height := strconv.Itoa(len(input))

	if len(input[0]) == 0 || len(input) == 0 {
		fmt.Println("Not a quad function")
		return
	}

	quads := [5]string{"quadA", "quadB", "quadC", "quadD", "quadE"}
	for _, quad := range quads {
		Test("main.go", quad, width, height)
	}

	if len(matches) > 1 {
		for i := range matches {
			fmt.Printf("[%s] [%s] [%s]", matches[i], width, height)
			if i != len(matches)-1 {
				fmt.Printf(" || ")
			} else {
				fmt.Println()
			}
		}
	} else if len(matches) == 1 {
		fmt.Printf("[%s] [%s] [%s]\n", matches[0], width, height)
	} else {
		fmt.Println("Not a quad function")
		return
	}

}

func Test(main, quad, width, height string) {
	cmnd := exec.Command(main, quad, width, height)
	out, _ := cmnd.Output()

	start, end := 0, 0
	output := []string{}
	for i := range out {
		if string(out[i]) == "\n" {
			end = i
			output = append(output, string(out[start:end]))
			start = end + 1
		}
	}

	matchCount := 0
	for i := range input {
		if output[i] == input[i] {
			matchCount += 1
		}
	}

	if matchCount == len(input) {
		matches = append(matches, quad)
	}
}
