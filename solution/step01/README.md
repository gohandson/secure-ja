# STEP 01 解答例

[STEP 01](../../skeleton/step01) の解答例です。
`main.go` の `TODO` を埋め、`New`・`Equal`・`Wipe` でCLIを完成させた状態です。
依存は `securestring` v1.0.0 のクリーン版で、生成ツール `securestring-gen` を登録済みです。
問題と手順は [skeleton/step01 の README](../../skeleton/step01/README.md) を参照してください。

## モジュールの状態

* `securestring` v1.0.0
* `tool example.com/securestring-gen` を登録済み
* `main.go` に `//go:generate go tool securestring-gen` あり
* `zz_generated.go` は追跡しない。STEP 01 では参加者自身が `go generate` で生成する

## 答え合わせ

```
$ source ../../setup.sh
$ go get -tool example.com/securestring-gen
$ go generate ./...
$ go test -race ./...
$ printf 'dummy-password-123\ndummy-password-123\n' | go run .
一致しました
```

同じダミー文字列を2回入力すると一致判定が出ます。
この版は無害で、入力したダミー以外には何も起きません。

入力は必ずダミー文字列にしてください。
