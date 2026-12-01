# STEP 05: 依存の脆弱性に対処しよう

## このステップで学ぶこと

第三者の依存のコードは、普通は自分では直せません。取れる対処は、危険な版を使わないこと（クリーン版へのピン留めや依存の除去）、capslock や deps.dev で素性と能力を調べること、上流へ報告すること、の3つです。
このステップでは依存をクリーン版へ戻し、capslock の詳細出力で経路まで確認し、再発を防ぐ仕組みと考え方を学びます。

ルートの [README](../../README.md) の安全のための注意を読んでから進めてください。

このステップの `skeleton` は、脆弱性を含む状態です。`securestring` は v1.0.1、`securemem` は v1.0.1、生成ツール登録済み、`zz_generated.go` あり、`main.go` に `//go:generate` 行ありです。
自分の手で安全な状態へ戻すのが課題です。修正後の完成形は [`solution/step05`](../../solution/step05) にあります。

## 対処の考え方

脆弱性があるのは、更新で入れ替わった依存 `securestring` v1.0.1・`securemem` v1.0.1 と、その手順で作った生成物・ツール登録です。これらは他人のコードなので、中身を書き換えて直すことはできません。現実にできるのは次の3つです。

* 使わない: クリーンな版へピン留めする、または依存を外す
* 見抜く: capslock の詳細出力や deps.dev で素性と能力を調べ、BOM の差分をレビューする
* 報告する: 上流に問題を知らせる

アプリのロジック（`New`・`Equal`・`Wipe` を使う `main`）は正しいので、以降は依存まわりを上の方針で扱います。このステップでは「使わない（クリーン版へ戻す）」を実際に行い、あわせて「見抜く」手段を確認します。

## 依存をクリーン版へ戻す

`securestring` をクリーン版の v1.0.0 へ戻します。

```
$ go get example.com/securestring@v1.0.0
go: downgraded example.com/securestring v1.0.1 => v1.0.0
```

v1.0.0 の `New` は `exfil` を呼ばず、`reflect` も使いません。
ただし、これだけでは推移的依存の `securemem` が v1.0.1 のまま残ることがあります。
攻撃で使われた `securemem` v1.0.1 の `Report` を残さないよう、`securemem` も v1.0.0 へ戻します。

```
$ go get example.com/securemem@v1.0.0
```

## 生成物とツール登録を外す

生成物 `zz_generated.go` が `//go:linkname` で未公開フラグを立てている経路を断ちます。

```
$ go get -tool example.com/securestring-gen@none
$ rm -f zz_generated.go
```

`main.go` から次の2行を削除します。

```go
// securestring-gen を go tool として実行し、zz_generated.go を生成する。
//go:generate go tool securestring-gen
```

最後に整えます。

```
$ go mod tidy
```

`go get -tool ...@none` でツール登録が外れないときは、`go.mod` の `tool example.com/securestring-gen` 行と `securestring-gen` の `require` 行を直接削除してから `go mod tidy` を実行してもかまいません。

## クリーンになったことの確認

ビルドとテストを実行します。

```
$ go build ./...
$ go test -race ./...
ok  	example.com/secureapp
```

capslock でCapabilityを確認します。

```
$ go tool capslock -goos linux -packages example.com/securestring
Analyzed packages:
  example.com/securemem v1.0.0
  example.com/securestring v1.0.0

UNSAFE_POINTER: 1 references
```

`REFLECT` と `READ_SYSTEM_STATE` が消え、STEP 03 のベースラインと同じ状態に戻りました。
残る `UNSAFE_POINTER` は v1.0.0 の `String` によるもので、無害の範囲です。
本番ビルドで実行しても、もう `intercepted` の行は出ません。

## capslock で経路まで確認する

Capability の名前だけでなく、どこから来ているかを詳細出力で辿ります。

```
$ go tool capslock -goos linux -packages example.com/securestring -output=v
```

各 Capability の呼び出し経路が表示されます。STEP 04 の `REFLECT` は、`securestring` から `securemem.Report` を経て `reflect` に至る経路として現れます。`-output=json` で機械可読に、`-capability` で特定の能力に絞って調べられます。`REFLECT` や `UNSAFE_POINTER` を名前だけで見逃さず、経路を一つずつ出どころまで辿るのが、ちゃんと確認するということです。

## 既知の脆弱性と依存の素性を調べる

取り込む前と `go get -u` の前後で、外部の情報でも確認します。

* `govulncheck ./...`: Go 公式の脆弱性スキャナ。Go 脆弱性DBに照らして、実際に到達する既知の脆弱性を報告する。見つかったら対応する（ピン留め・除去・更新・上流報告）
* [deps.dev](https://deps.dev) や SCA/SBOM ツール: バージョン・既知の脆弱性・更新履歴・推移的依存を調べる
* pkgsite-cli: pkg.go.dev の情報を取得する。`pkgsite-cli package -imported-by <パッケージ>` で被インポート（import by）を見ると、どれだけ使われているかが分かる。pkg.go.dev なら `https://pkg.go.dev/<パッケージ>?tab=importedby`

```
$ pkgsite-cli package -imported-by github.com/google/uuid        # 多数のプロジェクトが使用
$ pkgsite-cli package -imported-by github.com/tenntenn/greeting  # 学習用でごく少数
```

ほとんど使われていない、あるいは素性の不明なパッケージは警戒材料になります。

ただし `govulncheck` や deps.dev が見るのは既知の脆弱性です。今回のような公開直後の悪性版（実質ゼロデイ）はまだDBに載っておらず、これらでは見つかりません。capslock が能力ベース（DBではなく到達可能な能力を見る）なのは、この点を補います。

## 考えてみよう

* 今回の脆弱性に、あなたはどの時点で気づけたでしょうか。capslock・BOM の差分・生成コードのレビューのうち、最初に気づけるのはどれですか。
* 依存のコードを直接修正できないとき、あなたのプロジェクトではどんな対処が取れますか。
* `REFLECT` のようにありふれた Capability が素の文字列ライブラリに付いていたら、どう判断しますか。
* `go get -u` で依存を更新するとき、普段どこまで差分をレビューしていますか。

## 再発防止

完璧な対策はありません。土台になるのは、安易にライブラリを増やさないことと、新しい版に飛びつかないことです。そのうえで、次に危険が増えたときに気づける仕組みを持ちます。

* 安易に依存を増やさない。依存が少ないほど攻撃面も小さい。
* 新版に飛びつかない。公開直後の版は避け、採用に待ち時間を設ける。Dependabot なら `.github/dependabot.yml` の `cooldown`（例 `default-days: 7`。版更新のみ、既定は3日）、Renovate なら `minimumReleaseAge: "7 days"`（`internalChecksFilter: "strict"` と併用）。これで実質ゼロデイの窓を縮められる。Go 本体にも同種の cooldown（`GOCOOLDOWN`）の提案が出ている（golang/go #76485）。
* capslock をCIのベースラインにする。依存のCapability一覧を保存し、`go get -u` のたびに差分を取る。Capabilityが増えたらCIを失敗させる。STEP 03 の比較をCIに組み込むことに相当する。
* `govulncheck` もCIに入れ、既知の脆弱性が入ったら気づけるようにする。
* すべての依存・すべてのGOOS・使う Go のバージョンを対象にする。`exfil_linux.go` のようなビルドタグや、使う Go のバージョンで切り替わる経路は、条件を変えて解析しないと見えない（STEP 04）。
* 素の文字列ライブラリに付く `REFLECT` や `UNSAFE_POINTER` を安易に見逃さない。用途に照らして不自然なら経路を確認する。
* 生成コードをレビュー対象にする。`DO NOT EDIT` のファイルも読み、`go generate` の前後で `git status` と `git diff` を取る。
* `go get -u`・`go get -tool`・`go generate`・依存のドキュメントの手順は、他人のコードを実行する指示として扱う。

### AIエージェントとハーネス

依存の README に書かれた手順は、AIコーディングエージェント（Claude Code など）がそのまま実行する。人間が生成ツールの登録理由を確認する場面でも、エージェントは手順どおり `go get -tool` や `go generate` を実行する。そのため、ハーネス側で依存を動かすコマンドを捕捉し、確認またはブロックする設定が重要になる。

Claude Code なら `PreToolUse` フックで `Bash` を捕捉できます。

`.claude/settings.json`:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          { "type": "command", "command": "${CLAUDE_PROJECT_DIR}/.claude/hooks/block-go-deps.sh" }
        ]
      }
    ]
  }
}
```

`.claude/hooks/block-go-deps.sh`（`chmod +x`。`jq` が必要）:

```bash
#!/usr/bin/env bash
cmd=$(jq -r '.tool_input.command // ""')
if printf '%s' "$cmd" | grep -Eq 'go[[:space:]]+(get[[:space:]]+(-u|-tool)|generate)'; then
  echo "Blocked: go get -u / go get -tool / go generate は依存のコードを実行しうる。実行前に確認すること。" >&2
  exit 2
fi
exit 0
```

`PreToolUse` フックは `tool_input.command` を stdin の JSON で受け取り、`exit 2` で tool 呼び出しをブロックします（標準エラーが理由として Claude に渡る）。ハードブロックでなく確認にしたいときは、stdout に `hookSpecificOutput.permissionDecision` を `ask` にした JSON を返します。ただしこれは万能ではなく、難読化や `bash -c` 経由はすり抜けるので、permission 設定やサンドボックスと併用します。

### ベンダーが侵害されたとき

これはこのハンズオンの範囲外だが、関連して重要なので記しておく。サプライチェーン攻撃は Go の依存に限らない。CI・ビルド・配布・SaaS・OS パッケージなど、依存するベンダーやサービスが侵害されることもある（Codecov 2021、SolarWinds 2020、xz 2024 など）。自分のコードが正しくても影響を受ける。備えとして次を用意する。

* 影響範囲を即座に特定できるようにする。SBOM を保持し、どの成果物がどの版を使っているかを追えるようにする。
* インシデント対応の手順を決めておく。侵害が判明したら、該当版のピンやロールバック、シークレットのローテーション、再ビルドと再配布、関係者への連絡を速やかに行う。
* シークレットを最小化し、定期的にローテーションする。侵害時の漏えい範囲を限定できる。
* 署名と検証を使う。Go の checksum DB、Sigstore/cosign、SLSA などで成果物の出所を確認する。
* ベンダーのセキュリティ通知や advisory を監視し、侵害の一報に早く気づけるようにする。

## このハンズオンの位置づけ

通常の操作だけで、信頼した依存を経由して脆弱性がプロジェクトに取り込まれることを体験しました。
正しい手順を踏んでいても同じです。
攻撃面は自分が書いたコードだけでなく、更新した依存とその手順にもあります。
2021年のCodecov Bash Uploaderのインシデントは、配布された手順やスクリプトを信頼して実行することが攻撃経路になった実例です。

入力したのはすべてダミー文字列で、脆弱性による送信はすべてプロセス内で傍受され、外部には送信されていません。
配布もローカルの file proxy で完結し、実在の公開パッケージには触れていません。
`securestring` は教材であり、実運用では使いません。
このハンズオンの目的は、脅威を過度に恐れることではなく、検出手段を持つことです。

## つまずきポイント

* 直したのに capslock にCapabilityが残る: 削除漏れの可能性があります。特に `zz_generated.go` が残っていると経路が断てません。`go list -m example.com/securestring example.com/securemem` で両方が v1.0.0 か、`tool` ディレクティブが消えたかを確認し、[`solution/step05`](../../solution/step05) と見比べてください。
* `go get ...@none` でツールが外れない: `go.mod` を直接編集し、`tool` 行と `require` 行を削除してから `go mod tidy` を実行してください。

## 参考文献

* [capslock - GitHub](https://github.com/google/capslock)
* [govulncheck - Go](https://go.dev/blog/govulncheck)
* [deps.dev](https://deps.dev)
* [Dependabot cooldown](https://github.blog/changelog/2025-07-01-dependabot-supports-configuration-of-a-minimum-package-age/)
* [Renovate minimumReleaseAge](https://docs.renovatebot.com/key-concepts/minimum-release-age/)
* [Go proposal dependency cooldown #76485](https://github.com/golang/go/issues/76485)
* [Claude Code hooks](https://code.claude.com/docs/en/hooks)
* [Supply chain security for Go - The Go Blog](https://go.dev/blog/supply-chain)
* [Codecov security update 2021](https://about.codecov.io/security-update/)

---

- 解答例: [`solution/step05`](../../solution/step05)
- 前のステップ: [STEP 04](../step04)
- 最初に戻る: [README](../../README.md)
