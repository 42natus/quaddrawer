package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/42natus/quad-drawer/check"
	"github.com/42natus/quad-drawer/draw"
)

func main() {
	// help text
	const usage = "Usage: go run . quad{A..E} <width> <height>"
	if len(os.Args) == 1 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Printf("%s\n\nEx.:\n$ go run . quadA 7 3\no-----o\n|     |\no-----o\n", usage)
		return
	}
	
	if len(os.Args) < 4 {
		fmt.Printf("Error: missing value(s)\n\n%s\n", usage)
		return
	}

	width, err := strconv.Atoi(os.Args[2])
	if err != nil || width < 0 {
		fmt.Println("Invalid width value")
		return
	}

	height, err := strconv.Atoi(os.Args[3])
	if err != nil || height < 0 {
		fmt.Println("Invalid height value")
		return
	}

	switch strings.ToLower(os.Args[1]) {
	case "quada":
		draw.QuadA(width, height)
	case "quadb":
		draw.QuadB(width, height)
	case "quadc":
		draw.QuadC(width, height)
	case "quadd":
		draw.QuadD(width, height)
	case "quade":
		draw.QuadE(width, height)
	default:
		fmt.Printf("Error: Invalid quad function\n\n%s\n", usage)
		return
	}

	check.Valid()
}
