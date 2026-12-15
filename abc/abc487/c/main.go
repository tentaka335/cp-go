// https://atcoder.jp/contests/abc487/tasks/abc487_c

package main

import (
	"bufio"
	"fmt"
	"os"
)

var (
	in  = bufio.NewReader(os.Stdin)
	out = bufio.NewWriter(os.Stdout)
)

type Pair struct {
	First  int
	Second int
}

var dx = [...]int{1, 0, -1, 0}
var dy = [...]int{0, 1, 0, -1}

func main() {
	defer out.Flush()

	var n int
	fmt.Fscan(in, &n)
	A := make([][]int, n)
	for i := range A {
		A[i] = readInts(n)
	}
	dist := make([][]int, n)
	for i := range dist {
		dist[i] = make([]int, n)
		for j := range dist[i] {
			dist[i][j] = -1
		}
	}

	dist[0][0] = 1
	q := make([]Pair, 0)
	q = append(q, Pair{First:0, Second:0})
	for len(q) > 0 {
		v1 := q[0]
		x := v1.First
		y := v1.Second
		q = q[1:]
		for i := 0; i < 4; i++ {
			nx := x + dx[i]
			ny := y + dy[i]
			if !(0 <= nx && nx < n && 0 <= ny && ny < n) || dist[nx][ny] != -1 {
				continue
			}

			if ((nx+ny)%2 == 0 && A[x][y] < A[nx][ny]) || ((nx+ny)%2 == 1 && A[x][y] > A[nx][ny]) {
				dist[nx][ny] = dist[x][y] + 1
				q = append(q, Pair{nx, ny})
			}

		}
	}
	fmt.Fprintln(out, dist[n-1][n-1])
}

// n 個の整数を読んでスライスで返す
func readInts(n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
