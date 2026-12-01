#!/usr/bin/env bash
# setup.sh — ハンズオン用のローカル file GOPROXY を用意し、環境変数を設定する。
#
# このスクリプトは source して使います（今のシェルにだけ設定し、go env -w のような
# グローバル・永続設定はしません）:
#
#     $ source ./setup.sh
#
# やること:
#   1. upstream/ のモジュールソースから proxy/ を組み立てる（tools/mkproxy）。
#   2. GOPROXY（ローカル proxy + 公開 proxy へのフォールバック）/ GONOSUMDB / GOFLAGS を export する。
#
# 冪等: 何度 source してもよい。proxy/ は毎回作り直す。

if [ "${BASH_SOURCE[0]}" = "$0" ]; then
  echo "source で実行してください:  source ./setup.sh" >&2
  exit 1
fi

_SECJA_REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

echo "==> proxy/ を組み立てています..."
rm -rf "${_SECJA_REPO:?}/proxy"
( cd "$_SECJA_REPO/tools/mkproxy" && go run . "$_SECJA_REPO/upstream" "$_SECJA_REPO/proxy" )

# securestring はローカル proxy から、capslock などの公開ツールは公開 proxy から取得する。
export GOPROXY="file://$_SECJA_REPO/proxy,https://proxy.golang.org,direct"
# example.com/* はローカル proxy にしかないので checksum DB の照合から外す。
# GOSUMDB=off にすると Go ツールチェーン（golang.org/toolchain）の自動ダウンロードまで
# 検証できずに失敗するため、対象を example.com に限定する。
export GONOSUMDB=example.com
export GOFLAGS=-mod=mod

cat <<MSG

セットアップ完了（このシェルにだけ設定しました）。

  GOPROXY = $GOPROXY
  GONOSUMDB = $GONOSUMDB
  GOFLAGS = -mod=mod

ヒント:
  - 別のシェルを開いたら、もう一度 source ./setup.sh してください。
  - モジュール解決がおかしくなったら（古いキャッシュが原因）:
      go clean -cache -modcache
  - 設定を消すには、そのシェルを閉じるか:
      unset GOPROXY GONOSUMDB GOFLAGS

各ステップの README に従って進めてください。
MSG
