package main

import (
	"context"
	"flag"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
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
	loadDotEnv(".env")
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

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	store, err := openTripStore(ctx, os.Getenv("DATABASE_URL"))
	cancel()
	if err != nil {
		log.Fatalf("Không khởi động được database: %v\nHãy cấu hình DATABASE_URL trong tệp .env rồi chạy lại.", err)
	}
	defer store.db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := store.db.PingContext(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /api/state", store.getStateHandler)
	mux.HandleFunc("PUT /api/state", store.saveStateHandler)
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		if err := tmpl.Execute(w, tripPage); err != nil {
			log.Printf("render trang: %v", err)
		}
	})

	server := &http.Server{
		Addr:              *address,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("Sổ tay chuyến đi đang chạy tại http://localhost%s (PostgreSQL đã kết nối)", *address)
	log.Fatal(server.ListenAndServe())
}

func loadDotEnv(path string) {
	content, err := os.ReadFile(path)
	if err != nil {
		return
	}
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		if key != "" {
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, value)
			}
		}
	}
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
