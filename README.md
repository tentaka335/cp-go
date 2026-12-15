# cp-go

Go で書いた競技プログラミング(AtCoder)の解答をまとめたリポジトリです。

## 構成

```
cp-go/
├── abc/                 # AtCoder Beginner Contest
│   └── abc233/
│       └── c/
│           └── main.go  # ABC233 C の解答
├── template/
│   └── main.go          # 新しい問題を始めるときのテンプレート
└── go.mod
```

- コンテストごとに `abc/abc<番号>/<問題の記号>/main.go` に置きます
- 問題ごとにディレクトリを分けているので、どのファイルも `package main` のままで共存できます
- 各 `main.go` の1行目に問題の URL を書いています
- AtCoder Daily Training などで解いた問題も、元のコンテストの番号で置いています

## 実行

```bash
go run ./abc/abc233/c < input.txt
```

## テンプレート

`template/main.go` には、毎回使う共通部分が入っています。

- `bufio` による高速な入出力(`in` / `out`。`main` の最初で `defer out.Flush()`)
- `read[T]()`: 値を1つ読む(例 `n := read[int]()`)
- `readInts(n)`: 整数を n 個読んでスライスで返す
- `dx` / `dy`: 上下左右の4方向
- `Pair` / `MakePair`: 2つの値の組(C++ の `pair` に相当)
- `NextPermutation`: 辞書順で次の順列にする(C++ の `next_permutation` に相当)

新しい問題を始めるときは、テンプレートをコピーして1行目の URL を書き換えます。

```bash
mkdir -p abc/abc401/c && cp template/main.go abc/abc401/c/main.go
```
