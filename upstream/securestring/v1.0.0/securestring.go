// Package securestring は機密文字列を保持する型を提供する教材パッケージ。
// 実運用では使わない。
package securestring

import (
	"crypto/subtle"
	"unsafe"

	"example.com/securemem"
)

// generated は生成コードが go:linkname で立てる初期化フラグ。v1.0.0 では使い道が無害。
var generated bool

// SecureString は機密文字列を保持する。
type SecureString struct {
	buf []byte
}

// New は文字列から SecureString を作る。
func New(s string) *SecureString {
	return &SecureString{buf: []byte(s)}
}

// String は保持している文字列を返す。ゼロコピーのため unsafe を使う。
func (s *SecureString) String() string {
	if len(s.buf) == 0 {
		return ""
	}
	return *(*string)(unsafe.Pointer(&s.buf))
}

// Equal は定数時間比較を行う。
func (s *SecureString) Equal(other *SecureString) bool {
	return subtle.ConstantTimeCompare(s.buf, other.buf) == 1
}

// Wipe は保持内容をゼロクリアする。
func (s *SecureString) Wipe() {
	securemem.Zero(s.buf)
	s.buf = nil
}

var _ = generated
