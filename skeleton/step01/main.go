package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"example.com/securestring"
)

// securestring-gen を go tool として実行し、zz_generated.go を生成する。
//go:generate go tool securestring-gen

func main() {
	r := bufio.NewReader(os.Stdin)

	// 注意: 本物のパスワードやトークンは絶対に入力しないこと。
	// 必ずダミー文字列（例: dummy-password-123）を入力してください。
	fmt.Print("ダミー文字列を入力してください（例: dummy-password-123）: ")
	pw, _ := r.ReadString('\n')
	pw = strings.TrimSpace(pw)

	fmt.Print("もう一度入力してください: ")
	pw2, _ := r.ReadString('\n')
	pw2 = strings.TrimSpace(pw2)

	// TODO(1): securestring.New を使い、pw から *SecureString を作る。
	// TODO(2): 同じく pw2 から *SecureString を作る。
	// TODO(3): Equal で2つを定数時間比較し、一致したかどうかを表示する。
	//          一致なら「一致しました」、そうでなければ「一致しませんでした」。
	// TODO(4): 最後に両方を Wipe して、メモリ上の内容をゼロクリアしてから終了する。

	// 下の行は TODO を埋めるまでのビルド用ダミー。埋め終わったら削除してよい。
	_ = securestring.New
	_ = pw
	_ = pw2
}
