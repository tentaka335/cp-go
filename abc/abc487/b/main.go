// https://atcoder.jp/contests/abc487/tasks/abc487_b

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

func main() {
	defer out.Flush()

	var a, b int
	fmt.Fscan(in, &a, &b)
	if 2*a <= b {
		fmt.Fprintln(out, -1)
		return
	}
	if a >= b {
		fmt.Fprintln(out, 1)
		return
	}

	var ok int = 63
	var ng int = 0
	for ok-ng > 1 {
		var mid int = (ok + ng) / 2
		if ((1<<mid)-1)*a >= (1<<(mid-1))*b {
			ok = mid
		} else {
			ng = mid
		}
	}
	fmt.Fprintln(out, ok)
}

// n 個の整数を読んでスライスで返す
func readInts(n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
