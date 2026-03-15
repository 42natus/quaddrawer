package draw

import "fmt"

func QuadC(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	switch y {
	case 1:
		Width(x, "A", "B", "A")
		fmt.Println()
	case 2:
		Width(x, "A", "B", "A")
		fmt.Println()
		Width(x, "C", "B", "C")
		fmt.Println()
	default:
		Width(x, "A", "B", "A")
		Height(y, x, "B", " ", "B")
		Width(x, "C", "B", "C")
		fmt.Println()
	}
}
