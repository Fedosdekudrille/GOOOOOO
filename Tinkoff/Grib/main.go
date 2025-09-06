package main

import (
	"fmt"
	"strings"
)

var pathProfit map[[2]int]int
var forest [][3]string

func main() {
	pathProfit = make(map[[2]int]int)
	var n int
	fmt.Scanln(&n)
	forest = make([][3]string, n)
	for i := 0; i < n; i++ {
		var str string
		fmt.Scanln(&str)
		spl := strings.Split(str, "")
		for j := 0; j < 3; j++ {
			forest[i][j] = spl[j]
		}
	}
	fmt.Println(getMaxProfit(0, 1))
}

func getMaxProfit(n, x int) int {
	if forest[n][x] == "W" {
		return 0
	}
	var profit []int
	if n+1 < len(forest) {
		for i := 0; i < 3; i++ {
			if x-i <= 1 && x-i >= -1 && forest[n+1][i] != "W" {
				if p, ok := pathProfit[[2]int{n + 1, i}]; ok {
					profit = append(profit, p)
				} else {
					profit = append(profit, getMaxProfit(n+1, i))
				}
			}
		}
	}
	curProf := 0
	if len(profit) != 0 {
		curProf = Max(profit)
	}
	if forest[n][x] == "C" {
		curProf++
	}
	return curProf
}

func Max(vals []int) int {
	if len(vals) == 0 {
		return 0
	}
	maxV := vals[0]
	for _, val := range vals {
		if val > maxV {
			maxV = val
		}
	}
	return maxV
}
