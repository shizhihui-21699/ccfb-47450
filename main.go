package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"keygen/internal/server"
	"keygen/internal/taxa"
)

//go:embed web/static
var staticFS embed.FS

func main() {
	addr := flag.String("addr", ":8080", "监听地址")
	dataPath := flag.String("data", "data/herbarium.json", "数据文件路径")
	flag.Parse()

	store := taxa.NewStore(*dataPath)
	if err := store.Load(); err != nil {
		log.Fatalf("加载数据失败: %v", err)
	}
	log.Printf("数据文件: %s（属: %s）", *dataPath, store.Genus())

	mux := http.NewServeMux()
	mux.Handle("/api/", server.New(store).Routes())

	sub, err := fs.Sub(staticFS, "web/static")
	if err != nil {
		log.Fatal(err)
	}
	fileServer := http.FileServer(http.FS(sub))
	// 非 API 路径一律返回静态资源，未知路径回退 index.html（单页应用）
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path != "/" {
			if f, err := sub.Open(strings.TrimPrefix(path, "/")); err == nil {
				_ = f.Close()
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/"
		fileServer.ServeHTTP(w, r2)
	})

	log.Printf("检索表系统已启动: http://localhost%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
