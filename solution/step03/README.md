# STEP 03 解答例

[STEP 03](../../skeleton/step03) の解答例です。
capslock を `go get -tool` で登録し、v1.0.1 のCapabilityを調べた状態です。
モジュールの中身は STEP 02 と同じ（`securestring` v1.0.1、`securemem` v1.0.1、`zz_generated.go` あり）で、capslock の登録が加わります。
詳しい解説は [skeleton/step03 の README](../../skeleton/step03/README.md) を参照してください。

## Capability の差分

更新前の v1.0.0 と更新後の v1.0.1 を比べます。

```
$ go tool capslock -goos linux -packages example.com/securestring   # v1.0.0 ベースライン
UNSAFE_POINTER: 1 references

$ go tool capslock -goos linux -packages example.com/securestring   # v1.0.1
READ_SYSTEM_STATE: 3 references
REFLECT: 2 references
UNSAFE_POINTER: 3 references
```

差分は次のとおりです。

* `REFLECT` が増えた
* `READ_SYSTEM_STATE` が増えた
* `UNSAFE_POINTER` の参照数が 1 から 3 に増えた

更新前のベースラインには無かった `REFLECT` が現れています。
文字列を安全に保持するだけのライブラリに、リフレクションやシステム状態の読み取りが増えるのは不自然です。

## 静的解析と実行の非対称性

```
$ printf 'dummy-password-123\ndummy-password-123\n' | go run .
一致しました
```

`go run` では標準エラーに何も出ません。
開発時の実行で何も起きないことは、安全であることを意味しません。
発火条件が揃わないだけで、経路はコードに残っており、capslock はそれを Capability として示します。
`NETWORK` が出ず `REFLECT` が増えている理由と、送信経路は [STEP 04](../../skeleton/step04/README.md) で特定します。
