# Goにおけるサプライチェーン攻撃の見つけ方

## はじめに

このハンズオンでは、Goのサプライチェーン攻撃を題材に、`go get` した依存（ライブラリ）が気づかないうちに持ち込む余計なCapabilityを見つける方法を学びます。

題材は、機密文字列を安全に扱うとうたう小さなライブラリ `securestring` です。
これを `go get` して簡単なCLIを実装し、ライブラリのドキュメントに従ってコード生成ツールを登録し `go generate` します。
その後、軽微な更新に見える `go get -u` で最新版へ上げます。
更新後のコードには脆弱性が含まれており、[capslock](https://github.com/google/capslock) による静的解析でその痕跡を特定し、送信経路をたどり、最後に修正と再発防止までを行います。

基本的なGoの文法は、このハンズオンでは扱いません。

## 攻撃の全体像

このハンズオンが扱う攻撃は、1つのまとまったシナリオです。

1. 参加者は `securestring` v1.0.0 を使う。この版は無害である。ライブラリのドキュメントに従って生成ツール `securestring-gen` を登録し、`go generate` を一度だけ実行する。生成物 `zz_generated.go` が `//go:linkname` で `securestring` の未公開フラグ `generated` を `true` にする。
2. 軽微な更新に見える `go get -u` が `securestring` を v1.0.1 へ、`securemem` を v1.0.1 へ上げる。再生成はされない。
3. v1.0.1 の `New` は `exfil` を呼ぶ。`exfil` は `//go:build linux` かつ `-trimpath` 付きの本番ビルドかつ `generated` が立っているときだけ発火する。発火時は `unsafe` で保持内容を読み取り、`securemem.Report` 経由で送信する。`Report` は `reflect` 経由で `http` を呼ぶため、capslock には `NETWORK` ではなく `REFLECT` として現れる。
4. `securestring` の `init`（linux）が `http.DefaultClient` の RoundTripper を差し替える。送信はプロセス内で傍受され標準エラーに出力される。外部へは一切出ない。
5. 開発時の実行（`go run` / `go test` / 非 `-trimpath` ビルド / linux 以外）では、条件が揃わないため休眠する。

発火条件が本番ビルドに限られ、送信が `reflect` で隠されているため、開発中の実行や素朴な確認では気づきにくい構造になっています。

## モジュール構成

ローカルの file GOPROXY が次の3モジュールを配布します。いずれも例示用ドメイン `example.com` 配下のダミーで、実在の公開パッケージではありません。

* `example.com/securestring`: 機密文字列を保持する型を提供する。`example.com/securemem` に依存する。v1.0.0 はクリーン版で、`String` はゼロコピーのために `unsafe` を使うが無害。v1.0.1 は軽微な更新を装って脆弱性を混入した版。未公開フラグ `generated` を持つ。
* `example.com/securemem`: 機密バイト列の取り扱い補助を提供する。v1.0.0 は `Zero` のみ。v1.0.1 は `Report` を追加し、`net/http` を `reflect` 経由で呼ぶ。
* `example.com/securestring-gen`: `go get -tool` で登録する生成器。`go generate` で参加者アプリに `zz_generated.go` を書き出す。生成コードは `//go:linkname` で `securestring` の未公開フラグ `generated` を立てる。

## 安全のための注意

* このハンズオンが配布する `securestring` は、学習のために意図的に脆弱性を含めた教材です。学習専用であり、実運用では使用しないでください。
* パスワード入力欄には、必ずダミー文字列（例: `dummy-password-123`）を入力してください。本物のパスワードやトークンは入力しないでください。
* 含まれる脆弱性は無害化してあり、外部にもローカルにも送信しません。送信は `http.DefaultClient` の RoundTripper 差し替えによってプロセス内で傍受され、標準エラーに出力されるだけです。入力したダミー以外の認証情報・環境変数・ファイルには触れません。
* 配布はローカルの file proxy で完結します。仕組みを確認したい場合は、`upstream/` 以下のソースを直接読んでください。

## 事前準備

* Go 1.27.4 以上のインストール（各モジュールは `go 1.27.4`）
* `git`

インストールされているGoのバージョンは `go version` で確認できます。
Go 1.21 以上がインストールされていれば、各ステップの `go.mod` の `go` ディレクティブに従って、`go` コマンドが自動で対応するツールチェーンをダウンロードして使います（[Go Toolchains](https://go.dev/doc/toolchain)）。

`capslock` と生成ツール `securestring-gen` は、使用するステップの `go.mod` の `tool` ディレクティブで管理します。
`go tool capslock` のように実行できるため、個別のインストールは不要です。登録の手順は STEP 01 と STEP 03 で行います。

## セットアップ

リポジトリのルートで `setup.sh` を source します。環境変数を今のシェルにだけ設定し、`go env -w` のようなグローバル・永続設定はしません。

```
$ source ./setup.sh
```

これは2つのことをします。

1. `upstream/` のモジュールソースから、ローカルの file GOPROXY を `proxy/` に組み立てます（`tools/mkproxy`）。
2. いまのシェルに `GOPROXY`・`GONOSUMDB=example.com`・`GOFLAGS=-mod=mod` を export します。
   `example.com` 配下のモジュールだけを checksum database の照合対象から外します（Go ツールチェーンの自動ダウンロードは通常どおり検証されます）。

これ以降、`go get example.com/securestring@v1.0.0` はローカルプロキシから解決されます。
capslock など実在の公開ツールは、フォールバック先の公開プロキシから取得されます。
別のシェルを開いたら、もう一度 `source ./setup.sh` してください。

モジュール解決がおかしくなったとき（`checksum mismatch` や `could not import` など）は、古いモジュールキャッシュまたはビルドキャッシュが原因です。次のコマンドでクリアできます。

```
$ go clean -cache -modcache
```

## 学べることと学べないこと

学べること:

* `go get` / `go get -u` した依存が持つCapabilityを capslock で静的に棚卸しする方法
* 更新の前後でCapabilityの差分を取る考え方（クリーン版からの増分に気づく。CIベースラインの核）
* サプライチェーン攻撃がよく使う隠し場所（`init` での通信・ビルドタグ・`go:generate` の生成物・`unsafe` での安全性破壊・`reflect` によるCapability隠蔽）とその特定方法
* `reflect` による隠蔽や、解析対象の依存・GOOSの取りこぼしなど、静的解析の限界
* 生成コード（`DO NOT EDIT`）や、依存のドキュメントの手順（`go get -u` / `go generate`）も他人のコードを実行する指示として扱う習慣

学べないこと:

* Goの開発環境のインストール、エディタやIDEの設定、基本文法
* 実際のマルウェア解析やインシデントレスポンスの手順

## ハンズオンのやりかた

`skeleton` ディレクトリ以下に問題があり、5つのステップに分かれています。
各ステップには `README` があるので、まず読んでください。

STEP 01 ではコードの `TODO` を埋め、生成ツールを登録して `go generate` します。
STEP 02 以降は、`go get -u` や `capslock`、`git diff`、ソースの読解といった道具で調べるのが中心です。

各ステップは独立したGoモジュール（それぞれに `go.mod` がある参加者アプリ）で、`skeleton` の各ステップには前のステップを終えた状態が入っています。
コマンドは必ず、取り組んでいるstepディレクトリ（`go.mod` のある場所）で実行してください。

わからなくなったら、`solution` ディレクトリ以下に解答例があります。
特に `solution/step05` は、脆弱性を取り除いた修正後のコードです。

## 目次

* STEP 01: [securestring を導入して機密文字列を扱おう](./skeleton/step01)（[解答例](./solution/step01)）
* STEP 02: [依存を更新しよう](./skeleton/step02)（[解答例](./solution/step02)）
* STEP 03: [capslock で Capability を調べよう](./skeleton/step03)（[解答例](./solution/step03)）
* STEP 04: [送信経路をたどり静的解析の限界を知ろう](./skeleton/step04)（[解答例](./solution/step04)）
* STEP 05: [脆弱性を直して再発を防ごう](./skeleton/step05)（[解答例](./solution/step05)）

## リポジトリ構成

```
secure-ja/
├── setup.sh               # source して使う。proxy/ を組み立て、環境変数を設定する
├── upstream/              # 公開版のモジュールのソース（プロキシの材料）
│   ├── securestring/
│   │   ├── v1.0.0/        # クリーン版
│   │   └── v1.0.1/        # 脆弱性入り版
│   ├── securemem/
│   │   ├── v1.0.0/        # Zero のみ
│   │   └── v1.0.1/        # Report を追加
│   └── securestring-gen/
│       └── v1.0.0/        # 生成ツール
├── tools/
│   └── mkproxy/           # upstream/ から proxy/ を作る小さなツール（標準ライブラリのみ）
├── proxy/                 # setup.sh が生成する（.gitignore 済み）
├── skeleton/
│   └── step01〜step05/    # 参加者が取り組むアプリ
└── solution/
    └── step01〜step05/    # 解答例
```

## よくあるつまずきポイント

* `checksum mismatch` や `could not import` が出る: 古いキャッシュが原因です。`go clean -cache -modcache` を実行してからやり直してください。
* `go get` が最新を取ってこない: `export GOFLAGS=-mod=mod` が設定されているか確認してください。`setup.sh` を source すると設定されます。
* capslock がツールチェーンをダウンロードする: 正常です。capslock は新しめのGoを必要とし、無ければ自動取得します（初回のみ時間がかかります）。
* `solution` 側を編集している: 取り組むのは `skeleton` 側です。`solution` は見るだけにしてください。
* コマンドを実行する場所が違う: 各ステップは別モジュールです。`pwd` で現在地を確認し、stepディレクトリ（`go.mod` のある場所）で実行してください。
* `setup.sh` を source していない: 依存が解決できません。最初に一度 `source ./setup.sh` してください。

## 参考文献

* [capslock - GitHub](https://github.com/google/capslock)
* [Capslock: What is your code really capable of? - Google Security Blog](https://security.googleblog.com/2023/09/capslock-what-is-your-code-really.html)
* [Codecov Bash Uploaderのセキュリティインシデント 2021](https://about.codecov.io/security-update/)
* [cmd/compile - Compiler Directives - go:linkname](https://pkg.go.dev/cmd/compile#hdr-Compiler_Directives)
* [Module proxy protocol - Go Modules Reference](https://go.dev/ref/mod#module-proxy)
* [go.mod file - tool directive](https://go.dev/ref/mod#go-mod-file-tool)

## このハンズオンの位置づけ

このハンズオンの目的は検出手法を持ち帰ることです。
`securestring` は意図的に脆弱性を含む教材であり、実運用では使いません。
入力はすべてダミーで、通信は `http.DefaultClient` の RoundTripper 差し替えによって傍受され外部には出ず、配布はローカルの file proxy で完結します。
