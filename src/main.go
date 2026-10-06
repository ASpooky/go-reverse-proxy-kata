package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/ASpooky/go-reverse-proxy-kata/src/handler"
)

// reverse proxy = server side proxy
// forward proxy = client side proxy

// このサーバではリバースプロキシにてALB,cache,その他もろもろを実装する

// server instanceのdata構造
// まずは、サーバのデータ構造を考えてみたい。
// goの標準packageのnet/httpにはserverインスタンスが一般的に何を持っているべきかを示している。
// https://pkg.go.dev/net/http

// http.Handler interface {
// ServeHTTP(ResponseWriter,*Request)
// } http.Handlerはこれを満たしていればいい
type Proxy struct {
	next http.Handler
}

// ここまでで、browser processがproxyサーバに対して、method=connectでリクエストを送ってくることが分かった
// go標準パッケージの仕様を見たところmuxはhandleFuncで定義したタイミングで木構造のurl pathマップを生成する
// 木構造はrootがhostでmethod,その下にpathがnodeとしてぶら下がっている
// connectはhost:portのみで、その他を省いてリクエストを送ってくる。
// そのため、methodで判定して特別な処理を書く方がはやそう。
func (p *Proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodConnect {
		// ここで、本来clientが送りたかったサーバを抽出
		// コネクションを繋げなければならない
		fmt.Println(r.Header)
	} else {
		p.next.ServeHTTP(w, r)
	}
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handler.HealthHandler)
	mux.HandleFunc("/", handler.LogHandler)

	s := &http.Server{
		Addr:           ":8080", // port
		Handler:        &Proxy{next: mux},
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1MB
	}

	fmt.Println("Server is started.")
	if err := s.ListenAndServe(); err != nil {
		fmt.Println("The server failed to start.")
	}
}

// serverを立ち上げて、pcからのリクエストすべてを傍受する。
// pcからの通信を傍受するにはどのようにすればいいだろうか。
// osがsyscallでrouterへのリクエストなどを抽象化していそう

// WinSocket
// windowsではアプリケーションはプロトコルに差分を吸収したwinSocketなるソフトウェアが存在する
// winSocketはosのカーネル空間のネットワークスタックに処理を委譲している
// ネットワークスタックではnids,nisという共通規格に変換されるソフトウェアを通してネットワークに出ていく

// WinDivert
// winDivertはネットワークスタックに入ってくるパケットを傍受して一部をユーザ空間に戻すソフトウェアである

// system proxy
// システムプロキシは、windowsやmacOSのレジストリに設定できるurl
// 特定の言語のhttpクライアントやモジュールでこのレジストリにproxyしてくれるよう実装されている場合はひっかかる。
// goやcurlなどは環境変数までしか見ず、レジストリは読むようになっていないためこれらのアクセスはproxy経由にならない
