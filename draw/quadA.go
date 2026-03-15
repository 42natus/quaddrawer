package draw

import "fmt"

func QuadA(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	if y < 3 {
		for y > 0 {
			Width(x, "o", "-", "o")
			fmt.Println()
			y--
		}
	} else {
		Width(x, "o", "-", "o")
		Height(y, x, "|", " ", "|")
		Width(x, "o", "-", "o")
		fmt.Println()
	}
}
