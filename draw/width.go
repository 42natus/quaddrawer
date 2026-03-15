package draw

import "fmt"

func Width(x int, begin, mid, end string) {
	if x == 1 {
		fmt.Print(begin)
	} else {
		fmt.Print(begin)
		for i := 0; i < x-2; i++ {
			fmt.Print(mid)
		}
		fmt.Print(end)
	}
}
