// https://atcoder.jp/contests/abc342/tasks/abc342_b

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

// 上下左右の4方向
var (
	dx = [4]int{1, 0, -1, 0}
	dy = [4]int{0, 1, 0, -1}
)

// 2つの値の組(C++ の pair)
type Pair[T, U any] struct {
	First  T
	Second U
}

// 型を推論して Pair を作る: MakePair(1, "a") → Pair[int, string]
func MakePair[T, U any](a T, b U) Pair[T, U] {
	return Pair[T, U]{a, b}
}

func main() {
	defer out.Flush()

	var n int
	fmt.Fscan(in, &n)
	p := readInts(n)
	invp := make([]int, n)
	for i := 0; i < n; i++ {
		invp[p[i]-1] = i
		//fmt.Println(p[i]-1,i)
	}
	var q int
	fmt.Fscan(in, &q)
	for i := 0; i < q; i++ {
		var a, b int
		fmt.Fscan(in, &a, &b)
		a--
		b--
		if invp[a] > invp[b] {
			fmt.Println(b + 1)
		} else {
			fmt.Println(a+1)
		}
		//fmt.Println(min(invp[a]+1, invp[b]+1))
	}
}

// n 個の整数を読んでスライスで返す
func readInts(n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
