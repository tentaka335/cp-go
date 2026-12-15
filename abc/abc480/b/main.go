// https://atcoder.jp/contests/abc480/tasks/abc480_b

package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"unicode/utf8"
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
	ma := make(map[string]int)
	n := read[int]()
	m := read[int]()

	s := make([]string, n)
	for i := 0; i < n; i++ {
		s[i] = read[string]()
		ma[s[i]] = 0
	}

	for i := 0; i < m; i++ {
		t := read[string]()

		if _, ok := ma[t]; ok {
			ma[t]++
		} else {
			cnt := 0
		 	temp := ""
			for _ ,str:= range s {
				if Strlen(str) != Strlen(t) {
					continue
				}
				diff := 0
				for j := range Strlen(str) {
					if(str[j] != t[j]) {
						diff++
					}
				}
				if diff == 1 {
					cnt++
					temp = str
				}
			}
			if(cnt == 1) {
				ma[temp]++
			}
		}
	}
	for i := range s {
		fmt.Fprintln(out, ma[s[i]])
	}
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

func Strlen(s string) int {
	return utf8.RuneCountInString(s)
}
