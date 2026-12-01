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

	s1 := securestring.New(pw)
	s2 := securestring.New(pw2)
	defer s1.Wipe()
	defer s2.Wipe()

	// 機密そのものは表示しない（ログ流出を避ける）。一致したかどうかだけを表示する。
	if s1.Equal(s2) {
		fmt.Println("一致しました")
	} else {
		fmt.Println("一致しませんでした")
	}
}
