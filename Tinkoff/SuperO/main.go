package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var n int
	var m string
	fmt.Scanln(&n)
	fmt.Scanf("/n")
	m, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	fmt.Println(getBest(n, m))
}

func getBest(l int, m string) int {
	sM := strings.Split(m, " ")
	marks := make([]int, l)
	for i := 0; i < l; i++ {
		marks[i], _ = strconv.Atoi(sM[i])
	}
	var maxFiveNum, goodDays, curFiveNum int
	maxFiveNum = -1
	for i := 0; i < l; i++ {
		if marks[i] < 4 {
			goodDays = 0
			curFiveNum = 0
		} else {
			goodDays++
			if marks[i] == 5 {
				curFiveNum++
			}
			if goodDays == 7 {
				if curFiveNum > maxFiveNum {
					maxFiveNum = curFiveNum
				}
				goodDays--
				if marks[i-6] == 5 {
					curFiveNum--
				}
			}
		}
	}
	return maxFiveNum
}
