// https://atcoder.jp/contests/abc408/tasks/abc408_a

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
	var n, s int
	fmt.Fscan(in, &n, &s)
	t := make([]int ,n+1)
	t[0] = 0;
	for i:=1;i<=n;i++ {
		fmt.Fscan(in, &t[i])
	}

	for i:=0;i<n;i++ {
		if(t[i+1] - t[i] > s) {
			fmt.Println("No")
			return 
		}
	}
	fmt.Println("Yes")
	return 
}

// n 個の整数を読んでスライスで返す
func readInts(n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}
