package draw

import "fmt"

func QuadD(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	switch y {
	case 1:
		Width(x, "A", "B", "C")
		fmt.Println()
	case 2:
		Width(x, "A", "B", "C")
		fmt.Println()
		Width(x, "A", "B", "C")
		fmt.Println()
	default:
		Width(x, "A", "B", "C")
		Height(y, x, "B", " ", "B")
		Width(x, "A", "B", "C")
		fmt.Println()
	}
}
