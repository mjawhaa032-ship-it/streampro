package main

import (
	"log"
	"net/http"
	"os"

	"streampro/internal/db"
	"streampro/internal/handlers"
	"streampro/internal/middleware"
)

func main() {
	// ── config ───────────────────────────────────────
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "streampro.db"
	}
	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "uploads"
	}
	os.MkdirAll(uploadDir+"/videos", 0755)
	os.MkdirAll(uploadDir+"/audio", 0755)

	// ── database ─────────────────────────────────────
	database, err := db.New(dbPath)
	if err != nil {
		log.Fatalf("❌ DB error: %v", err)
	}
	log.Println("✅ Database ready:", dbPath)

	// ── handlers ─────────────────────────────────────
	h := &handlers.Handler{DB: database, UploadDir: uploadDir}

	mux := http.NewServeMux()

	// Auth
	mux.HandleFunc("POST /api/auth/register", h.Register)
	mux.HandleFunc("POST /api/auth/login", h.Login)
	mux.HandleFunc("GET /api/auth/me", middleware.Auth(h.Me))

	// Videos
	mux.HandleFunc("GET /api/videos", h.GetVideos)
	mux.HandleFunc("GET /api/videos/{id}", h.GetVideo)
	mux.HandleFunc("GET /api/videos/{id}/next", h.NextVideo)
	mux.HandleFunc("GET /api/videos/{id}/prev", h.PrevVideo)
	mux.HandleFunc("POST /api/videos", middleware.Auth(h.CreateVideo))

	// Comments
	mux.HandleFunc("GET /api/videos/{id}/comments", h.GetComments)
	mux.HandleFunc("POST /api/videos/{id}/comments", middleware.Auth(h.AddComment))

	// Likes
	mux.HandleFunc("POST /api/videos/{id}/like", middleware.Auth(h.ToggleLike))

	// Uploaded files
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadDir))))

	// Frontend
	mux.Handle("/", http.FileServer(http.Dir("static")))

	// ── start ────────────────────────────────────────
	log.Printf("🚀 StreamPro server running at http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, middleware.CORS(mux)); err != nil {
		log.Fatal(err)
	}
}
