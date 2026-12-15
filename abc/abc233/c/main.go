// https://atcoder.jp/contests/abc233/tasks/abc233_c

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

	n,x := read[int](), read[int]()
	
	L := make([][]int,n)
	for i:=int(0);i<n;i++ {
		l := read[int]()
		L[i] = readInts(l)
	}
	ans := 0
	var dfs func(idx int,prod int) 

	dfs = func (idx int,prod int) {
		//fmt.Fprintln(out, idx, prod)
		if idx == n {
			if prod == x {
				ans++
			}
			return 
		}

		for i:=int(0);i<(len(L[idx]));i++ {
			if prod > x/L[idx][i] {
				continue
			}
			dfs(idx+1,prod*int(L[idx][i]))
		}

		
	
	}
	dfs(0,int(1))

	fmt.Fprintln(out, ans)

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
