# STEP 02: 依存を更新しよう

## このステップで学ぶこと

依存を最新に保つのは一般的な習慣です。
このステップでは `go get -u` で `securestring` を最新版に上げます。
更新は軽微な修正に見え、開発時の実行では何も変わりません。
この更新が後続のステップで扱う脆弱性の入口になります。

ルートの [README](../../README.md) の安全のための注意を読んでから進めてください。

このステップの `skeleton` は STEP 01 を終えた状態です。`securestring` は v1.0.0、`main.go` は実装済み、`go generate` 済みの `zz_generated.go` が置かれています。

## 更新前の状態

まず、いまの依存の版を確認します。

```
$ go list -m example.com/securestring example.com/securemem
example.com/securestring v1.0.0
example.com/securemem v1.0.0
```

`zz_generated.go` は STEP 01 で生成済みで、このモジュールに置かれています。
`DO NOT EDIT` 付きの生成コードで、普段は読み返しません。

## 依存の更新

`securestring` を最新版へ更新します。

```
$ go get -u example.com/securestring
go: downloading example.com/securestring v1.0.1
go: downloading example.com/securemem v1.0.1
go: upgraded example.com/securemem v1.0.0 => v1.0.1
go: upgraded example.com/securestring v1.0.0 => v1.0.1
```

`securestring` が v1.0.1 へ、依存する `securemem` も v1.0.1 へ上がりました。
`go get -u` は依存とその推移的依存をまとめて最新へ上げるため、`securemem` も同時に更新されます。
通常はここで中身を確認せず、次の作業へ移ることが多いでしょう。

## 再生成しない

重要な点として、`go generate` は実行しません。
STEP 01 で生成した `zz_generated.go` はそのまま残ります。

```
$ ls zz_generated.go
zz_generated.go
```

更新で入れ替わるのは `securestring` と `securemem` のコードだけで、生成済みの `zz_generated.go` は更新されません。
後のステップで、この「古い生成物が新しいライブラリと組み合わさる」状態が脆弱性の発火条件になることを確認します。

## 更新後の実行

更新後もアプリは同じように動きます。

```
$ printf 'dummy-password-123\ndummy-password-123\n' | go run .
一致しました
```

開発時の実行では、更新前との違いは見えません。
標準エラーにも何も出ません。
挙動が変わらないため、素朴な確認では更新に問題があることに気づけません。
次のステップで、静的解析によってこの更新が持ち込んだ変化を調べます。

## このステップのまとめ

* `go get -u` で `securestring` を v1.0.1、`securemem` を v1.0.1 へ更新した
* `zz_generated.go` は再生成せず、STEP 01 の生成物がそのまま残っている
* 開発時の実行では違いが見えない。次のステップで capslock により変化を特定する

## つまずきポイント

* `go get -u` しても v1.0.1 に上がらない: `export GOFLAGS=-mod=mod` が設定されているか確認してください。`setup.sh` を source すると設定されます。駄目なら `go clean -cache -modcache` のうえ `source ./setup.sh` からやり直してください。
* `zz_generated.go` が無い: STEP 01 で `go generate ./...` を実行し忘れた可能性があります。このstepには生成済みの状態が入っているはずですが、無ければ `go get -tool example.com/securestring-gen` のうえ `go generate ./...` を実行してください。

## 参考文献

* [go get - Go Modules Reference](https://go.dev/ref/mod#go-get)
* [Keeping your modules up to date - The Go Blog](https://go.dev/blog/supply-chain)

---

- 解答例: [`solution/step02`](../../solution/step02)
- 前のステップ: [STEP 01](../step01)
- 次のステップ: [STEP 03](../step03)
