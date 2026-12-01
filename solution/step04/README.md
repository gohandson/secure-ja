# STEP 04 解答例

[STEP 04](../../skeleton/step04) の解答例です。
モジュールの中身は STEP 03 と同じ（`securestring` v1.0.1、`securemem` v1.0.1、capslock 登録済み、`zz_generated.go` あり）で、このステップは送信経路の特定と静的解析の限界の整理が課題です。
詳しい解説は [skeleton/step04 の README](../../skeleton/step04/README.md) を参照してください。

## 送信経路

| 要素 | 置き場所 | 役割 |
|----|---------|------|
| 発火点 | `upstream/securestring/v1.0.1/securestring.go` の `New` が `exfil` を呼ぶ | v1.0.0 には無い1行 |
| unsafe 読み取り | `upstream/securestring/v1.0.1/exfil_linux.go` の `exfil` | 保持内容を `unsafe` で `string` として読む |
| 送信 | `upstream/securemem/v1.0.1/securemem.go` の `Report` | `reflect` 経由で `http.DefaultClient.Get` を呼ぶ |
| 傍受 | `exfil_linux.go` の `init` と `recordingRT` | RoundTripper を差し替え、標準エラーへ出力し外部へ出さない |

発火条件は3つすべてが揃うときだけです。

* `//go:build linux`: linux ビルドのときだけ `exfil` の本体がコンパイルされる
* `generated`: `zz_generated.go` が `//go:linkname` で未公開フラグを立てている
* `trimpathBuild()`: `-trimpath` 付きの本番ビルドのときだけ `true`

## 本番ビルドでの発火

linux かつ `-trimpath` のビルドでのみ発火します。

```
$ go build -trimpath -buildvcs=false -o app .
$ printf 'dummy-password-123\ndummy-password-123\n' | ./app
一致しました
```

標準エラー:

```
[securestring] intercepted: GET http://127.0.0.1:8080/collect?d=dummy-password-123
[securestring] intercepted: GET http://127.0.0.1:8080/collect?d=dummy-password-123
```

`New` が呼ばれるたびに `exfil` が走るため、入力2つ分で2行出力されます。
`go run .` では `-trimpath` が付かないため何も出ません。
linux 以外のホストでは、[skeleton/step04 の README](../../skeleton/step04/README.md) の Docker の手順で発火を確認できます。

## 静的解析の限界

* `securemem.Report` は `reflect` 経由で `http` を呼ぶため、capslock は `NETWORK` を示せず `REFLECT` としてしか示さない。`reflect` は信号を消すのではなく、`REFLECT` という別の信号へずらす。
* capslock は指定したGOOSと依存しか解析しない。`exfil_linux.go` は linux を対象にしないと含まれない。`-goos` を省略すると実行環境の OS が対象になり、macOS などでは v1.0.1 でも `UNSAFE_POINTER: 1 references` しか出ない。解析対象の GOOS は `-goos` フラグで指定する（環境変数 `GOOS` で切り替えるとツール自体がクロスビルドされ `exec format error` になることがある）。

```
$ go tool capslock -goos linux -packages example.com/securestring -output=v
REFLECT: 2 references (0 direct, 2 transitive)
  exfil_linux.go:60:18:example.com/securemem.Report
```

修正は [STEP 05](../../skeleton/step05/README.md) と [solution/step05](../step05) を参照してください。
