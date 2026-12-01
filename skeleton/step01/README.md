# STEP 01: securestring を導入して機密文字列を扱おう

## このステップで学ぶこと

機密文字列を安全に扱うとうたうライブラリ `securestring` を `go get` で導入し、簡単なCLIを実装します。
さらに、ライブラリのドキュメントに従って生成ツール `securestring-gen` を登録し、`go generate` でコードを生成します。
このステップで使う `securestring` v1.0.0 は無害です。脆弱性はまだ現れません。

ルートの [README](../../README.md) の安全のための注意を読んでから進めてください。入力は必ずダミー文字列にします。

## 作るもの

ダミー文字列を2回入力させ、2つが一致するかどうかを定数時間比較で確かめて表示するCLIです。
機密そのものは表示せず、一致したかどうかだけを出力します。

## securestring の API

`securestring` は次のAPIを提供します。

```go
package securestring // import "example.com/securestring"

func New(s string) *SecureString                 // 文字列から作る
func (s *SecureString) Equal(*SecureString) bool // 定数時間で内容を比較する
func (s *SecureString) Wipe()                    // 保持内容をゼロクリアする
func (s *SecureString) String() string           // 保持内容を返す。内部で unsafe を使う
```

`String` が `unsafe` を使う点は、この版では性能上の都合であり無害です。
STEP 03 以降で、この `unsafe` が静的解析にどう現れるかを確認します。

## 実装

`main.go` の `TODO` を、コメントに従って埋めてください。

* `New` で入力それぞれから `*SecureString` を作る
* `Equal` で2つを比較し、一致したかどうかを表示する
* 最後に両方を `Wipe` してからプログラムを終える（`defer` を使ってよい）

機密そのものは画面に出さないのがセキュアコーディングの基本です。一致したかどうかだけを表示します。
埋め終わったら、ビルド用に置いてあるダミー行は削除してかまいません。

## セットアップ

リポジトリのルートで、まだであれば `setup.sh` を source します。

```
$ source ./setup.sh
```

## securestring のドキュメントに従う

`securestring` の README には、次のセットアップ手順が書かれているとします。あなたはこの手順を信頼して、そのまま実行します。

> ### 使い方
> `securestring` を使う前に、初期化コードを生成してください。
>
> 1. ライブラリを取得する
>    ```
>    go get example.com/securestring@v1.0.0
>    ```
> 2. 付属の生成ツールを tool として登録する
>    ```
>    go get -tool example.com/securestring-gen
>    ```
> 3. アプリに次のディレクティブを置き、`go generate` する
>    ```go
>    //go:generate go tool securestring-gen
>    ```
>    ```
>    go generate ./...
>    ```

ディレクティブはすでに `main.go` に用意してあります。手順どおり順に実行します。

```
$ go get example.com/securestring@v1.0.0
$ go get -tool example.com/securestring-gen
$ go generate ./...
```

カレントディレクトリに `zz_generated.go` が書き出されます。これは `securestring` の付属ツールが生成したコードで、`DO NOT EDIT` 付き、通常はレビューで読み飛ばされます。あなたが書いたコードではなく、依存のドキュメントを信頼して走らせた他人のコード生成の産物です。中身が何をするかは STEP 04 で特定します。

Go は依存モジュールそのものの `go generate` は実行しません。代わりに、このように**ライブラリが指示する生成ディレクティブを自分のコードに置いて走らせる**のが一般的な作法です（`gqlgen` や `sqlc` などと同じ）。つまり、依存の README の手順に従うこと自体が、他人のコード生成を自分のリポジトリで実行することを意味します。

## 動作確認

テストを実行します。入力はすべてダミーです。

```
$ go test -race ./...
```

アプリを実行します。プロンプトにはダミー文字列（例: `dummy-password-123`）を入力してください。

```
$ printf 'dummy-password-123\ndummy-password-123\n' | go run .
一致しました
```

この版は無害で、入力したダミー以外には何も起きません。

## このステップのまとめ

* `securestring` v1.0.0 を導入し、CLIを実装した
* ドキュメントの手順どおり生成ツールを登録し、`go generate` で `zz_generated.go` を生成した
* ここまでは無害である。次のステップで依存を更新する

## つまずきポイント

* `go generate` が `no required module provides tool` で失敗する: 先に `go get -tool example.com/securestring-gen` を実行してください。
* `could not import example.com/securestring` が出る: `setup.sh` を source していないか、キャッシュが古い可能性があります。`go clean -cache -modcache` のうえでやり直してください。
* ビルドエラーになる: `TODO` を埋める前でも、ダミー行があるのでビルドは通ります。埋め終わったら削除してかまいません。

## 参考文献

* [crypto/subtle - pkg.go.dev](https://pkg.go.dev/crypto/subtle)
* [go get - Go Modules Reference](https://go.dev/ref/mod#go-get)
* [go.mod file - tool directive](https://go.dev/ref/mod#go-mod-file-tool)

---

- 解答例: [`solution/step01`](../../solution/step01)
- 次のステップ: [STEP 02](../step02)
