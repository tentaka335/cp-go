// https://atcoder.jp/contests/abc347/tasks/abc347_a

package main

import "fmt"

func main() {
	var n int
	var k int
	fmt.Scanf("%d %d", &n, &k)
	for i := 0; i < n; i++ {
		var a int
		fmt.Scanf("%d", &a)
		if a%k == 0 {
			fmt.Printf("%d ", a/k)
		}
	}

}
