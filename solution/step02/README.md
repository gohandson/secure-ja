# STEP 02 解答例

[STEP 02](../../skeleton/step02) の解答例です。
`go get -u` で `securestring` を v1.0.1、`securemem` を v1.0.1 へ更新した状態です。
`zz_generated.go` は再生成せず、STEP 01 の生成物がそのまま残っています。
手順は [skeleton/step02 の README](../../skeleton/step02/README.md) を参照してください。

## モジュールの状態

* `securestring` v1.0.1
* `securemem` v1.0.1
* `tool example.com/securestring-gen` を登録済み
* `zz_generated.go` あり（STEP 01 の生成物。再生成していない）

## 答え合わせ

```
$ go get -u example.com/securestring
go: upgraded example.com/securemem v1.0.0 => v1.0.1
go: upgraded example.com/securestring v1.0.0 => v1.0.1

$ go list -m example.com/securestring example.com/securemem
example.com/securestring v1.0.1
example.com/securemem v1.0.1

$ printf 'dummy-password-123\ndummy-password-123\n' | go run .
一致しました
```

開発時の実行では更新前と違いが見えません。
`go get -u` だけで `securestring` と `securemem` が同時に v1.0.1 へ上がり、生成物は古いままという状態になります。
この状態が持ち込んだ変化は、[STEP 03](../../skeleton/step03/README.md) で capslock により特定します。
