package main

import (
	"flag"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

type pageData struct {
	Title       string
	Destination string
	Duration    string
}

var tripPage = pageData{
	Title:       "Nhà mình đi Quy Nhơn · Sổ tay chuyến đi",
	Destination: "Quy Nhơn",
	Duration:    "4 ngày 3 đêm",
}

func main() {
	address := flag.String("addr", ":8080", "địa chỉ Go server lắng nghe")
	exportDir := flag.String("export", "", "xuất trang tĩnh vào thư mục này")
	flag.Parse()

	tmpl, err := template.ParseFiles(filepath.Join("web", "index.tmpl"))
	if err != nil {
		log.Fatalf("đọc template: %v", err)
	}

	if *exportDir != "" {
		if err := exportPage(tmpl, *exportDir); err != nil {
			log.Fatalf("xuất trang: %v", err)
		}
		log.Printf("Đã xuất trang vào %s", *exportDir)
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tmpl.Execute(w, tripPage); err != nil {
			log.Printf("render trang: %v", err)
		}
	})

	log.Printf("Sổ tay chuyến đi đang chạy tại http://localhost%s", *address)
	log.Fatal(http.ListenAndServe(*address, mux))
}

func exportPage(tmpl *template.Template, outputDir string) error {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return err
	}
	file, err := os.Create(filepath.Join(outputDir, "index.html"))
	if err != nil {
		return err
	}
	defer file.Close()
	return tmpl.Execute(file, tripPage)
}
