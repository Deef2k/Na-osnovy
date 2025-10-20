package main

import (
	"fmt"
	"sort"
)

func main() {

	a := []int{5, 1, 2, 5}
	b := []int{4, 2, 5, 1, 1, 2}
	z := []int{}
	x := []int{}
	y := []int{}
	xz := []int{}

	sort.Ints(a)
	sort.Ints(b)

	for i := 0; i < len(b)-1; i++ {

		if b[i] == b[i+1] {
			z = append(z, b[i+1])

			b = append(b[:i], b[i+1:]...)
		} else {

		}
	}

	for i := 0; i < len(a)-1; i++ {

		if a[i] == a[i+1] {
			x = append(x, a[i])

			a = append(a[:i], a[i+1:]...)
		} else {

		}

	}

	fmt.Printf("%d,%d\n", a, b)
	xz = append(xz, x...)
	xz = append(xz, z...)
	fmt.Printf("%d\n", xz)

	y = append(y, b...)
	y = append(y, a...)
	sort.Ints(y)

	for i := 0; i < len(y)-1; i++ {
		if y[i] == y[i+1] {
			y = append(y[:i], y[i+1:]...)

		} else {

		}

	}
	fmt.Printf("%d", y)
}
