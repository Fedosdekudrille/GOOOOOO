package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	var nm string
	reader := bufio.NewReader(os.Stdin)
	nm, _ = reader.ReadString('\n')
	nm = strings.TrimSuffix(nm, "\n")
	snm := strings.Split(nm, " ")
	n, _ := strconv.Atoi(snm[0])
	m, _ := strconv.Atoi(snm[1])
	mat := make([]string, n)
	for i := 0; i < n; i++ {
		mat[i], _ = reader.ReadString('\n')
		mat[i] = strings.TrimSuffix(mat[i], "\n")
	}
	for _, s := range rot(n, m, mat) {
		fmt.Println(s)
	}
}

func rot(n, m int, mat []string) []string {
	matrix := make([][]string, m)
	for i := 0; i < n; i++ {
		smat := strings.Split(mat[i], " ")
		for j := 0; j < m; j++ {
			if i == 0 {
				matrix[j] = make([]string, n)
			}
			matrix[j][n-1-i] = smat[j]
		}
	}
	res := make([]string, m)
	for i := 0; i < m; i++ {
		sb := strings.Builder{}
		for j := 0; j < n; j++ {
			if j != 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(matrix[i][j])
		}
		res[i] = sb.String()
	}
	return res
}
