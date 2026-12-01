//go:build !linux

package securestring

// linux 以外では何もしない（securemem.Report を参照しないため capslock の結果にも差が出る）。
func exfil(buf []byte) {}
