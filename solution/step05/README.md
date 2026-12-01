# STEP 05 解答例

[STEP 05](../../skeleton/step05) の解答例です。
脆弱性をすべて取り除いた、依存を使わないよう対処した後の参加者アプリです。
問題と対策の解説は [skeleton/step05 の README](../../skeleton/step05/README.md) を参照してください。

## モジュールの状態

* `securestring` v1.0.0 のクリーン版へ戻した
* `securemem` v1.0.0 へ戻した
* `tool example.com/securestring-gen` の登録を削除した
* `zz_generated.go` を削除した
* `main.go` から `//go:generate` 行を削除した
* capslock は再発防止のため登録したまま残している

`skeleton/step05`（v1.0.1・生成ツール登録済み・`zz_generated.go` あり）との違いが、対処の内容です。

## 対処の手順

```
$ go get example.com/securestring@v1.0.0
$ go get example.com/securemem@v1.0.0
$ go get -tool example.com/securestring-gen@none
$ rm -f zz_generated.go
# main.go から //go:generate go tool securestring-gen とその直前のコメントを削除する
$ go mod tidy
```

## 答え合わせ

```
$ go build ./...
$ go test -race ./...
ok  	example.com/secureapp

$ go tool capslock -goos linux -packages example.com/securestring
Analyzed packages:
  example.com/securemem v1.0.0
  example.com/securestring v1.0.0

UNSAFE_POINTER: 1 references
```

`REFLECT` と `READ_SYSTEM_STATE` が消え、STEP 03 のベースラインと同じ状態に戻りました。
残る `UNSAFE_POINTER` は v1.0.0 の `String` によるもので、無害の範囲です。
本番ビルドで実行しても、もう `intercepted` の行は出ません。

## 再発防止

個別の削除で終わらせず、次に増えたら気づく仕組みにします。要点は次のとおりです。詳細は [skeleton/step05 の README](../../skeleton/step05/README.md) にあります。

* capslock をすべての依存とすべてのGOOSを対象にCIのベースラインにし、`go get -u` のたびに差分を取る
* 素の文字列ライブラリに付く `REFLECT` や `UNSAFE_POINTER` を安易に見逃さない
* 生成コードもレビュー対象にし、`go generate` の前後で `git diff` を取る
* `go get -u`・`go get -tool`・`go generate`・依存のドキュメントの手順を、他人のコードを実行する指示として扱う

入力はすべてダミーで、脆弱性による送信は傍受され外部には出ず、配布はローカル file proxy で完結します。
`securestring` は教材であり、実運用では使いません。
