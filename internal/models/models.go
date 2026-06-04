package models

import "time"

type User struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	IsPro     bool      `json:"is_pro"`
	AvatarURL string    `json:"avatar_url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Video struct {
	ID           int64     `json:"id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Channel      string    `json:"channel"`
	Tags         string    `json:"tags"`
	Emoji        string    `json:"emoji"`
	BgColor      string    `json:"bg_color"`
	Duration     string    `json:"duration"`
	Views        int64     `json:"views"`
	FilePath     string    `json:"file_path,omitempty"`
	AudioPath    string    `json:"audio_path,omitempty"`
	ThumbnailURL string    `json:"thumbnail_url,omitempty"`
	UploaderID   int64     `json:"uploader_id"`
	CreatedAt    time.Time `json:"created_at"`
}

type Comment struct {
	ID        int64     `json:"id"`
	VideoID   int64     `json:"video_id"`
	UserID    int64     `json:"user_id"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type Like struct {
	ID      int64 `json:"id"`
	VideoID int64 `json:"video_id"`
	UserID  int64 `json:"user_id"`
}

type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
