package handler

import (
	"fmt"
	"net/http"
)

func LogHandler(_ http.ResponseWriter, req *http.Request) {

	fmt.Println("req handler have called..")
	// 雑多なリクエストを受け取るはず。
	// まずは、どんなreqかを全部出力してみる。

	// 課題1. windowsのレジストリにproxyを設定したときに
	// chromeプロセスはそれを経由するようになるが、そのときにどこかで疎通が失敗してしまう。
	fmt.Printf("req: %+v\n", req)
}
