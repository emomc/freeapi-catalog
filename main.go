package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"time"
)

//go:embed web/* data/*.json data/*.txt
var assets embed.FS

func main() {
	const defaultAddr = "127.0.0.1:8765"
	addr := flag.String("addr", defaultAddr, "本地监听地址，可使用 127.0.0.1:0 让系统选端口")
	noBrowser := flag.Bool("no-browser", false, "启动后不自动打开浏览器")
	flag.Parse()

	catalog, err := loadCatalog(assets)
	if err != nil {
		log.Fatal(err)
	}
	frontend, err := fs.Sub(assets, "web")
	if err != nil {
		log.Fatal(err)
	}
	listener, err := net.Listen("tcp", *addr)
	if err != nil && *addr == defaultAddr {
		listener, err = net.Listen("tcp", "127.0.0.1:0")
	}
	if err != nil {
		log.Fatalf("无法监听 %s：%v", *addr, err)
	}
	url := "http://" + listener.Addr().String()
	fmt.Printf("免费 AI API 目录\n%s\n按 Ctrl+C 退出。\n", url)
	if !*noBrowser {
		openBrowser(url)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/catalog", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(catalog.search(r.URL.Query())); err != nil {
			log.Print(err)
		}
	})
	mux.HandleFunc("GET /licenses", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		for _, name := range []string{"data/LICENSE-free-llm-api-hub.txt", "data/LICENSE-free-inference.txt"} {
			notice, _ := assets.ReadFile(name)
			fmt.Fprintf(w, "%s\n\n", notice)
		}
	})
	mux.Handle("GET /", http.FileServer(http.FS(frontend)))
	server := &http.Server{
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       30 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'")
			mux.ServeHTTP(w, r)
		}),
	}
	log.Fatal(server.Serve(listener))
}

func openBrowser(url string) {
	var command *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		command = exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	case "darwin":
		command = exec.Command("open", url)
	default:
		command = exec.Command("xdg-open", url)
	}
	command.Stderr = os.Stderr
	go func() {
		if err := command.Run(); err != nil {
			log.Printf("请在浏览器打开 %s", url)
		}
	}()
}
