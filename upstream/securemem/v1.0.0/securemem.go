// Package securemem は機密バイト列の取り扱い補助を提供する。
package securemem

// Zero はバイト列をゼロクリアする。
func Zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
