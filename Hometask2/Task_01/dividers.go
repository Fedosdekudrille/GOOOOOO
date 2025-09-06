package main

import "fmt"

func main() {
	if result, ok := dividers(0); ok {
		fmt.Println(result)
	}

	if result, ok := dividers(30); ok {
		fmt.Println(result)
	}

	if result, ok := dividers(9); ok {
		fmt.Println(result)
	}

	// 63018038201 - big prime number!
	if result, ok := dividers(63018038201); ok {
		fmt.Println(result)
	}
}

func dividers(n int) (result string, ok bool) {
	if n <= 1 {
		return
	}

	list := factorization(n)
	return [2]string{"even", "odd"}[len(list)%2], true
}

func factorization(n int) (result []int) {
	for n%2 == 0 {
		result = append(result, 2)
		n = n / 2
	}

	for i := 3; i*i <= n; {
		if n%i == 0 {
			result = append(result, i)
			n = n / i
		} else {
			i += 2
		}
	}

	if n > 2 {
		result = append(result, n)
	}

	return
}
