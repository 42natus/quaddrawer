package draw

import "fmt"

func Height(y int, x int, begin, mid, end string) {
	fmt.Println()
	for i := 0; i < y-2; i++ {
		fmt.Print(begin)
		for j := 0; j < x-2; j++ {
			fmt.Print(mid)
		}
		if x > 1 {
			fmt.Print(end)
		}
		fmt.Println()
	}
}
