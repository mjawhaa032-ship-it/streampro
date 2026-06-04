package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"streampro/internal/db"
	"streampro/internal/middleware"
	"streampro/internal/models"

	authpkg "streampro/internal/auth"

	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	DB        *db.DB
	UploadDir string
}

// ── helpers ──────────────────────────────────────────

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func readJSON(r *http.Request, dst any) error {
	return json.NewDecoder(r.Body).Decode(dst)
}

func userIDFromCtx(r *http.Request) int64 {
	id, _ := r.Context().Value(middleware.UserIDKey).(int64)
	return id
}

func parseID(r *http.Request) (int64, error) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	for i, p := range parts {
		if p == "videos" && i+1 < len(parts) {
			return strconv.ParseInt(parts[i+1], 10, 64)
		}
	}
	return 0, fmt.Errorf("no id")
}

// ── AUTH ─────────────────────────────────────────────

// POST /api/auth/register
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	if req.Username == "" || req.Email == "" || len(req.Password) < 6 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username, email and password (min 6 chars) required"})
		return
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "server error"})
		return
	}
	u := &models.User{Username: req.Username, Email: req.Email}
	id, err := h.DB.CreateUser(u, string(hashed))
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "email or username already taken"})
		return
	}
	u.ID = id
	token, _ := authpkg.GenerateToken(id, req.Email)
	writeJSON(w, http.StatusCreated, models.AuthResponse{Token: token, User: *u})
}

// POST /api/auth/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := readJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	u, hashed, err := h.DB.GetUserByEmail(req.Email)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(req.Password)); err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}
	token, _ := authpkg.GenerateToken(u.ID, u.Email)
	writeJSON(w, http.StatusOK, models.AuthResponse{Token: token, User: *u})
}

// GET /api/auth/me
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	u, err := h.DB.GetUserByID(userIDFromCtx(r))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// ── VIDEOS ────────────────────────────────────────────

// GET /api/videos?tag=music&q=search
func (h *Handler) GetVideos(w http.ResponseWriter, r *http.Request) {
	tag := r.URL.Query().Get("tag")
	q := r.URL.Query().Get("q")
	var videos []models.Video
	var err error
	if q != "" {
		videos, err = h.DB.SearchVideos(q)
	} else {
		videos, err = h.DB.GetVideos(tag)
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if videos == nil {
		videos = []models.Video{}
	}
	writeJSON(w, http.StatusOK, videos)
}

// GET /api/videos/{id}
func (h *Handler) GetVideo(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	v, err := h.DB.GetVideoByID(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "video not found"})
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// GET /api/videos/{id}/next
func (h *Handler) NextVideo(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	v, err := h.DB.GetNextVideo(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no next video"})
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// GET /api/videos/{id}/prev
func (h *Handler) PrevVideo(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	v, err := h.DB.GetPrevVideo(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no previous video"})
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// POST /api/videos
func (h *Handler) CreateVideo(w http.ResponseWriter, r *http.Request) {
	r.ParseMultipartForm(500 << 20)
	v := &models.Video{
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		Channel:     r.FormValue("channel"),
		Tags:        r.FormValue("tags"),
		Emoji:       r.FormValue("emoji"),
		BgColor:     r.FormValue("bg_color"),
		Duration:    r.FormValue("duration"),
		UploaderID:  userIDFromCtx(r),
	}
	if v.Title == "" || v.Channel == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "title and channel required"})
		return
	}
	if fh, _, err := r.FormFile("file"); err == nil {
		defer fh.Close()
		name := fmt.Sprintf("vid_%d.mp4", v.UploaderID)
		path := filepath.Join(h.UploadDir, "videos", name)
		os.MkdirAll(filepath.Dir(path), 0755)
		dst, _ := os.Create(path)
		io.Copy(dst, fh)
		dst.Close()
		v.FilePath = "/uploads/videos/" + name
	}
	if fh, _, err := r.FormFile("audio"); err == nil {
		defer fh.Close()
		name := fmt.Sprintf("aud_%d.mp3", v.UploaderID)
		path := filepath.Join(h.UploadDir, "audio", name)
		os.MkdirAll(filepath.Dir(path), 0755)
		dst, _ := os.Create(path)
		io.Copy(dst, fh)
		dst.Close()
		v.AudioPath = "/uploads/audio/" + name
	}
	id, err := h.DB.CreateVideo(v)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	v.ID = id
	writeJSON(w, http.StatusCreated, v)
}

// ── COMMENTS ─────────────────────────────────────────

// GET /api/videos/{id}/comments
func (h *Handler) GetComments(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	comments, err := h.DB.GetComments(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if comments == nil {
		comments = []models.Comment{}
	}
	writeJSON(w, http.StatusOK, comments)
}

// POST /api/videos/{id}/comments
func (h *Handler) AddComment(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	var body struct {
		Content string `json:"content"`
	}
	if err := readJSON(r, &body); err != nil || body.Content == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "content required"})
		return
	}
	comment, err := h.DB.AddComment(id, userIDFromCtx(r), body.Content)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, comment)
}

// ── LIKES ─────────────────────────────────────────────

// POST /api/videos/{id}/like
func (h *Handler) ToggleLike(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}
	liked, count, err := h.DB.ToggleLike(id, userIDFromCtx(r))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"liked": liked, "count": count})
}
