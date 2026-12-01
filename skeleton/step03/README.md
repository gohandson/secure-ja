# STEP 03: capslock で Capability を調べよう

## このステップで学ぶこと

更新した依存が持つ Capability を [capslock](https://github.com/google/capslock) で静的に調べます。
更新前のクリーン版と比較し、v1.0.1 で何が増えたかを特定します。
あわせて、開発時の実行では何も起きないのに、静的解析ではCapabilityが現れるという非対称性を確認します。

ルートの [README](../../README.md) の安全のための注意を読んでから進めてください。

このステップの `skeleton` は STEP 02 を終えた状態です。`securestring` は v1.0.1、`securemem` は v1.0.1、`zz_generated.go` が置かれています。
読むべきライブラリのソースは、リポジトリ内の `upstream/securestring/` と `upstream/securemem/` にあります。

## capslock の登録

capslock も生成ツールと同じく `go get -tool` で登録し、`go tool` 経由で使います。
こうすると capslock はこのモジュールの Go でビルドされ、同じ Go バージョンのコードを解析できます。

```
$ go get -tool github.com/google/capslock/cmd/capslock
```

以降は `go tool capslock ...` のように実行します。
capslock は新しめの Go を必要とし、無ければ自動ダウンロードします（初回のみ時間がかかります）。
capslock 本体は公開プロキシから取得されます。`securestring` はローカルのままです。

このハンズオンでは、`-goos linux` を付けて linux を対象に解析します。
`-goos` を省略すると、capslock は実行しているマシンの OS（macOS や Windows など）を対象に解析するため、結果が変わります。
なぜ結果が変わるのかは STEP 04 で扱います。

## Capability とは

capslock の Capability は、そのパッケージが自分のコードだけでなく依存を推移的にたどって到達しうる能力の分類です。
たとえば次のようなものがあります。

* `NETWORK`: ネットワーク通信に到達する
* `UNSAFE_POINTER`: `unsafe` によるポインタ操作に到達する
* `REFLECT`: `reflect` によるリフレクションに到達する
* `READ_SYSTEM_STATE`: 環境変数やビルド情報などシステム状態の読み取りに到達する

capslock はソースを静的に解析し、どの Capability に到達可能かを一覧にします。
見ているのは実際にその処理を実行したかではなく、コード上で到達しうるかです。
したがって実行時に発火しなくても、経路がコードに残っている限り Capability は現れます。

## 現在の Capability

いまの `securestring`（v1.0.1）の Capability を調べます。

```
$ go tool capslock -goos linux -packages example.com/securestring
Analyzed packages:
  example.com/securemem v1.0.1
  example.com/securestring v1.0.1

READ_SYSTEM_STATE: 3 references
REFLECT: 2 references
UNSAFE_POINTER: 3 references
```

`REFLECT`・`READ_SYSTEM_STATE`・`UNSAFE_POINTER` が出ました。

## ベースラインとの比較

更新前の v1.0.0 と比べます。
いったん更新前の状態（`securestring`・`securemem` ともに v1.0.0）にピン留めして調べ、終わったら v1.0.1 へ戻します。
`securestring` だけを v1.0.0 に下げても、`securemem` は v1.0.1 のまま残ります。更新前の状態を再現するため、両方を指定します。

```
$ go get example.com/securestring@v1.0.0 example.com/securemem@v1.0.0
$ go tool capslock -goos linux -packages example.com/securestring
Analyzed packages:
  example.com/securemem v1.0.0
  example.com/securestring v1.0.0

UNSAFE_POINTER: 1 references
```

```
$ go get example.com/securestring@v1.0.1
```

`securestring` v1.0.1 は `securemem` v1.0.1 を要求するため、これで `securemem` も v1.0.1 に戻ります。

v1.0.0 のベースラインは `UNSAFE_POINTER` だけです。
これは STEP 01 の `String` が使う `unsafe`（ゼロコピー）に相当し、文字列ライブラリとしては無害の範囲です。

v1.0.0 から v1.0.1 への差分は次のとおりです。

* `REFLECT` が増えた
* `READ_SYSTEM_STATE` が増えた
* `UNSAFE_POINTER` の参照数が 1 から 3 に増えた

更新前には無かった `REFLECT` が現れ、`UNSAFE_POINTER` の参照も増えています。
文字列を安全に保持するだけのライブラリに、リフレクションやシステム状態の読み取りが増えるのは不自然です。
`go get -u` という操作だけでCapabilityが増えました。
この差分に気づくことが、このハンズオンで最も重要な習慣です。STEP 05 でCIベースライン化します。

## 開発時の実行と静的解析

ここで、開発時の実行と静的解析の違いを確認します。

```
$ printf 'dummy-password-123\ndummy-password-123\n' | go run .
一致しました
```

`go run` では標準エラーに何も出ません。
`go test -race ./...` でも同様で、更新前と区別がつきません。
一方で、capslock は上記のとおり `REFLECT` を含むCapabilityを示します。

開発時の実行で何も起きないことは、安全であることを意味しません。
発火条件が揃わないだけで、経路はコードに存在します。
静的解析は、実行時には休眠している経路も Capability として示します。
どこへ、どのように送られるのかは、次のステップでソースをたどって特定します。

## このステップのまとめ

* capslock を `go get -tool` で登録した
* v1.0.1 で `REFLECT`・`READ_SYSTEM_STATE` が増え、`UNSAFE_POINTER` の参照も増えたことを特定した
* 開発時の実行では何も起きないが、静的解析はCapabilityを示す

## つまずきポイント

* capslock がツールチェーンをダウンロードする: 正常です。初回のみ時間がかかります。
* ベースラインを取ったあと v1.0.1 へ戻し忘れる: `go list -m example.com/securestring example.com/securemem` で版を確認し、v1.0.1 でない場合は `go get example.com/securestring@v1.0.1` を実行してください。
* `NETWORK` が出ないので安全だと判断する: このステップの要点は、`NETWORK` が出ないのに `REFLECT` が増えている点です。理由は次のステップで扱います。

## 参考文献

* [capslock - GitHub](https://github.com/google/capslock)
* [Capslock: What is your code really capable of? - Google Security Blog](https://security.googleblog.com/2023/09/capslock-what-is-your-code-really.html)

---

- 解答例: [`solution/step03`](../../solution/step03)
- 前のステップ: [STEP 02](../step02)
- 次のステップ: [STEP 04](../step04)
