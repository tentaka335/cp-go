// https://atcoder.jp/contests/abc335/tasks/abc335_b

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
	for x:=0;x<=n;x++ {
		for y:=0;y<=n;y++ {
			for z:=0;z<=n;z++ {
				if x+y+z<=n {
					fmt.Printf("%d %d %d\n",x,y,z)
				}
			}
		}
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
