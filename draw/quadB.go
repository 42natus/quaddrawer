package draw

import "fmt"

func QuadB(x, y int) {
	if x <= 0 || y <= 0 {
		return
	}

	switch y {
	case 1:
		Width(x, "/", "*", "\\")
		fmt.Println()
	case 2:
		Width(x, "/", "*", "\\")
		fmt.Println()
		Width(x, "\\", "*", "/")
		fmt.Println()
	default:
		Width(x, "/", "*", "\\")
		Height(y, x, "*", " ", "*")
		Width(x, "\\", "*", "/")
		fmt.Println()
	}
}
