// https://atcoder.jp/contests/abc302/tasks/abc302_c

package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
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

	var n, m int
	fmt.Fscan(in, &n, &m)
	s := make([]string, n)
	for i := 0; i < n; i++ {
		fmt.Fscan(in, &s[i])
	}
	p := make([]int, n)
	for i := 0; i < n; i++ {
		p[i] = i
	}

	for ok := true; ok; ok = Next_permutation(p) {
		isok := true
		for i := 0; i < n-1; i++ {
			cnt := 0
			for j := 0; j < m; j++ {
				if s[p[i]][j] != s[p[i+1]][j] {
					cnt++
				}
			}
			if cnt != 1 {
				isok = false
				break
			}
		}
		if isok {
			fmt.Fprintln(out, "Yes")
			return 
		}

	}

	fmt.Fprintln(out, "No")

}

// n 個の整数を読んでスライスで返す
func readInts(n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

func Next_permutation[T cmp.Ordered](a []T) bool {
	i := len(a) - 2
	for i >= 0 && a[i] >= a[i+1] {
		i--
	}
	if i < 0 {
		return false
	}
	j := len(a) - 1
	for a[j] <= a[i] {
		j--
	}
	a[i], a[j] = a[j], a[i]
	slices.Reverse(a[i+1:])
	return true
}
