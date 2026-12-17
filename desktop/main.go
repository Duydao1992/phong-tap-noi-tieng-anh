// Phòng tập nói tiếng Anh — bản cài trên máy.
// Chạy một máy chủ nhỏ ở 127.0.0.1 rồi mở app trong cửa sổ trình duyệt riêng.
// Dùng http://127.0.0.1 để micro hoạt động đầy đủ.
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sync/atomic"
	"time"
)

//go:embed web
var content embed.FS

var lastPing atomic.Int64

func main() {
	sub, err := fs.Sub(content, "web")
	if err != nil {
		fmt.Println("Lỗi nội bộ:", err)
		wait()
		return
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Println("Không mở được cổng mạng nội bộ:", err)
		wait()
		return
	}
	port := ln.Addr().(*net.TCPAddr).Port
	url := fmt.Sprintf("http://127.0.0.1:%d/", port)

	mux := http.NewServeMux()
	fileSrv := http.FileServer(http.FS(sub))
	mux.HandleFunc("/__ping", func(w http.ResponseWriter, r *http.Request) {
		lastPing.Store(time.Now().Unix())
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte("ok"))
	})
	mux.Handle("/", noCache(fileSrv))

	fmt.Println("  Phòng tập nói tiếng Anh")
	fmt.Println("  ---------------------------------------------")
	fmt.Println("  App đang mở trong một cửa sổ riêng.")
	fmt.Println("  Nếu không tự mở, dán địa chỉ này vào Chrome hoặc Edge:")
	fmt.Println("     " + url)
	fmt.Println()
	fmt.Println("  Đóng cửa sổ app là chương trình tự thoát sau ít giây.")
	fmt.Println("  (Cửa sổ đen này có thể thu nhỏ, đừng tắt khi đang học.)")

	lastPing.Store(time.Now().Unix())
	go openBrowser(url)
	go watchdog()

	srv := &http.Server{Handler: mux}
	srv.Serve(ln)
}

func noCache(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}

// Thoát khi cửa sổ app đã đóng (không còn tín hiệu sống trong 25 giây).
func watchdog() {
	time.Sleep(40 * time.Second)
	for {
		if time.Now().Unix()-lastPing.Load() > 25 {
			fmt.Println("\n  Đã đóng app. Hẹn gặp lại ngày mai.")
			time.Sleep(900 * time.Millisecond)
			os.Exit(0)
		}
		time.Sleep(5 * time.Second)
	}
}

func openBrowser(url string) {
	time.Sleep(250 * time.Millisecond)
	args := "--app=" + url
	switch runtime.GOOS {
	case "windows":
		cands := []string{
			`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		}
		if la := os.Getenv("LOCALAPPDATA"); la != "" {
			cands = append(cands, la+`\Google\Chrome\Application\chrome.exe`)
		}
		for _, c := range cands {
			if _, err := os.Stat(c); err == nil {
				if exec.Command(c, args, "--window-size=1280,920").Start() == nil {
					return
				}
			}
		}
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		for _, c := range []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		} {
			if _, err := os.Stat(c); err == nil {
				if exec.Command(c, args, "--window-size=1280,920").Start() == nil {
					return
				}
			}
		}
		exec.Command("open", url).Start()
	default:
		for _, c := range []string{"google-chrome", "chromium", "microsoft-edge"} {
			if p, err := exec.LookPath(c); err == nil {
				if exec.Command(p, args, "--window-size=1280,920").Start() == nil {
					return
				}
			}
		}
		exec.Command("xdg-open", url).Start()
	}
}

func wait() {
	fmt.Println("\nNhấn Enter để đóng.")
	var s string
	fmt.Scanln(&s)
}
