// https://atcoder.jp/contests/abc355/tasks/abc355_c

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

	
	//n = read[int]
	
	n := read[int]()
	t := read[int]()

	A := readInts(t)
	row := make([]int, n)
	col := make([]int, n)
	lop := 0
	rop := 0
	
	for idx := 0; idx < t; idx++  {
		a := A[idx]
		a--
		i := a/n
		j := a%n
		if i == j {
			lop++
		}
		if i+j +1 == n {
			rop++	
		}
		row[i]++
		col[j]++
		if row[i] >= n || col[j] >= n || lop >= n || rop >= n {
			fmt.Fprintln(out, idx + 1)
			return 
		}
	}

	fmt.Fprintln(out, -1)

}

// 値を1つ読んで返す: n := read[int]() / s := read[string]()
func read[T any]() T {
	var x T
	fmt.Fscan(in, &x)
	return x
}

// n 個の整数を読んでスライスで返す
func readInts(n int) []int {
	a := make([]int, n)
	for i := range a {
		fmt.Fscan(in, &a[i])
	}
	return a
}

// a を辞書順で次の順列に並べ替える。最後の順列なら false を返す(C++ の next_permutation)
// 使い方: for ok := true; ok; ok = NextPermutation(p) { ... }(p は昇順から始める)
func NextPermutation[T cmp.Ordered](a []T) bool {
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
