package db

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"streampro/internal/models"
)

type DB struct {
	conn *sql.DB
}

func New(path string) (*DB, error) {
	conn, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	d := &DB{conn: conn}
	if err := d.migrate(); err != nil {
		return nil, err
	}
	d.seed()
	return d, nil
}

func (d *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		username   TEXT    NOT NULL UNIQUE,
		email      TEXT    NOT NULL UNIQUE,
		password   TEXT    NOT NULL,
		is_pro     INTEGER NOT NULL DEFAULT 0,
		avatar_url TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS videos (
		id            INTEGER PRIMARY KEY AUTOINCREMENT,
		title         TEXT    NOT NULL,
		description   TEXT,
		channel       TEXT    NOT NULL,
		tags          TEXT,
		emoji         TEXT,
		bg_color      TEXT,
		duration      TEXT,
		views         INTEGER NOT NULL DEFAULT 0,
		file_path     TEXT,
		audio_path    TEXT,
		thumbnail_url TEXT,
		uploader_id   INTEGER NOT NULL DEFAULT 1,
		created_at    DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS comments (
		id         INTEGER PRIMARY KEY AUTOINCREMENT,
		video_id   INTEGER NOT NULL,
		user_id    INTEGER NOT NULL,
		content    TEXT    NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (video_id) REFERENCES videos(id),
		FOREIGN KEY (user_id)  REFERENCES users(id)
	);

	CREATE TABLE IF NOT EXISTS likes (
		id       INTEGER PRIMARY KEY AUTOINCREMENT,
		video_id INTEGER NOT NULL,
		user_id  INTEGER NOT NULL,
		UNIQUE(video_id, user_id)
	);
	`
	_, err := d.conn.Exec(schema)
	return err
}

func (d *DB) seed() {
	var count int
	d.conn.QueryRow("SELECT COUNT(*) FROM videos").Scan(&count)
	if count > 0 {
		return
	}
	demos := []models.Video{
		{Title: "The Future of UI Design: Beyond Minimalist...", Channel: "Design Theory Pro", Tags: "#design #ui #2024", Emoji: "💻", BgColor: "#1a2a3a", Duration: "12:45", Views: 1200000, Description: "In this deep dive, we explore how spatial computing and fluid design systems are redefining the way we interact with digital media."},
		{Title: "Mastering the Dark First Architecture", Channel: "Color Lab", Tags: "#darkmode #architecture #css", Emoji: "🔴", BgColor: "#1a1010", Duration: "08:12", Views: 450000, Description: "A comprehensive guide to building dark-first design systems."},
		{Title: "Typography & Hierarchy: Why your UI feels cluttered", Channel: "Type Foundry", Tags: "#typography #hierarchy #ux", Emoji: "🔤", BgColor: "#1a1a2a", Duration: "15:30", Views: 89000, Description: "Understanding typographic hierarchy is the single most impactful skill."},
		{Title: "Cinematic Urban Exploration: The Future of Modular Architecture", Channel: "ArchiStudio Pro", Tags: "#architecture #modern #documentary", Emoji: "🏙️", BgColor: "#1a0a2a", Duration: "32:05", Views: 1500000, Description: "We travel to the heart of the neo-Tokyo district to examine modular housing."},
		{Title: "Midnight Synthetic Echoes — Extended Mix", Channel: "Techno Pulse Collective", Tags: "#techno #electronic #music", Emoji: "🎵", BgColor: "#2a1a0a", Duration: "5:12", Views: 230000, Description: "An extended ambient techno journey through synthetic soundscapes."},
		{Title: "Neon Horizons: A Cyberpunk Soundscape Journey", Channel: "NeonSound", Tags: "#cyberpunk #ambient #neon", Emoji: "🌆", BgColor: "#0a1a2a", Duration: "28:44", Views: 890000, Description: "Drift through neon-soaked virtual corridors with this immersive experience."},
	}
	for _, v := range demos {
		d.conn.Exec(`INSERT INTO videos (title,description,channel,tags,emoji,bg_color,duration,views,uploader_id)
			VALUES (?,?,?,?,?,?,?,?,1)`,
			v.Title, v.Description, v.Channel, v.Tags, v.Emoji, v.BgColor, v.Duration, v.Views)
	}
	log.Println("✅ Demo videos seeded")
}

func (d *DB) CreateUser(u *models.User, hashedPw string) (int64, error) {
	res, err := d.conn.Exec(
		`INSERT INTO users (username, email, password) VALUES (?, ?, ?)`,
		u.Username, u.Email, hashedPw,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (d *DB) GetUserByEmail(email string) (*models.User, string, error) {
	row := d.conn.QueryRow(
		`SELECT id, username, email, password, is_pro, COALESCE(avatar_url,''), created_at FROM users WHERE email = ?`, email,
	)
	var u models.User
	var pw string
	err := row.Scan(&u.ID, &u.Username, &u.Email, &pw, &u.IsPro, &u.AvatarURL, &u.CreatedAt)
	return &u, pw, err
}

func (d *DB) GetUserByID(id int64) (*models.User, error) {
	row := d.conn.QueryRow(
		`SELECT id, username, email, is_pro, COALESCE(avatar_url,''), created_at FROM users WHERE id = ?`, id,
	)
	var u models.User
	err := row.Scan(&u.ID, &u.Username, &u.Email, &u.IsPro, &u.AvatarURL, &u.CreatedAt)
	return &u, err
}

func (d *DB) GetVideos(tag string) ([]models.Video, error) {
	q := `SELECT id,title,description,channel,tags,emoji,bg_color,duration,views,
	             COALESCE(file_path,''),COALESCE(audio_path,''),COALESCE(thumbnail_url,''),uploader_id,created_at
	      FROM videos`
	args := []any{}
	if tag != "" {
		q += " WHERE tags LIKE ?"
		args = append(args, "%"+tag+"%")
	}
	q += " ORDER BY views DESC"
	rows, err := d.conn.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var videos []models.Video
	for rows.Next() {
		var v models.Video
		rows.Scan(&v.ID, &v.Title, &v.Description, &v.Channel, &v.Tags, &v.Emoji, &v.BgColor,
			&v.Duration, &v.Views, &v.FilePath, &v.AudioPath, &v.ThumbnailURL, &v.UploaderID, &v.CreatedAt)
		videos = append(videos, v)
	}
	return videos, nil
}

func (d *DB) GetVideoByID(id int64) (*models.Video, error) {
	row := d.conn.QueryRow(
		`SELECT id,title,description,channel,tags,emoji,bg_color,duration,views,
		        COALESCE(file_path,''),COALESCE(audio_path,''),COALESCE(thumbnail_url,''),uploader_id,created_at
		 FROM videos WHERE id = ?`, id,
	)
	var v models.Video
	err := row.Scan(&v.ID, &v.Title, &v.Description, &v.Channel, &v.Tags, &v.Emoji, &v.BgColor,
		&v.Duration, &v.Views, &v.FilePath, &v.AudioPath, &v.ThumbnailURL, &v.UploaderID, &v.CreatedAt)
	if err != nil {
		return nil, err
	}
	d.conn.Exec(`UPDATE videos SET views = views + 1 WHERE id = ?`, id)
	return &v, nil
}

func (d *DB) CreateVideo(v *models.Video) (int64, error) {
	res, err := d.conn.Exec(
		`INSERT INTO videos (title,description,channel,tags,emoji,bg_color,duration,file_path,audio_path,thumbnail_url,uploader_id)
		 VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
		v.Title, v.Description, v.Channel, v.Tags, v.Emoji, v.BgColor,
		v.Duration, v.FilePath, v.AudioPath, v.ThumbnailURL, v.UploaderID,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (d *DB) SearchVideos(q string) ([]models.Video, error) {
	rows, err := d.conn.Query(
		`SELECT id,title,description,channel,tags,emoji,bg_color,duration,views,
		        COALESCE(file_path,''),COALESCE(audio_path,''),COALESCE(thumbnail_url,''),uploader_id,created_at
		 FROM videos WHERE title LIKE ? OR description LIKE ? OR channel LIKE ? OR tags LIKE ?
		 ORDER BY views DESC`,
		"%"+q+"%", "%"+q+"%", "%"+q+"%", "%"+q+"%",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var videos []models.Video
	for rows.Next() {
		var v models.Video
		rows.Scan(&v.ID, &v.Title, &v.Description, &v.Channel, &v.Tags, &v.Emoji, &v.BgColor,
			&v.Duration, &v.Views, &v.FilePath, &v.AudioPath, &v.ThumbnailURL, &v.UploaderID, &v.CreatedAt)
		videos = append(videos, v)
	}
	return videos, nil
}

func (d *DB) GetComments(videoID int64) ([]models.Comment, error) {
	rows, err := d.conn.Query(
		`SELECT c.id, c.video_id, c.user_id, u.username, c.content, c.created_at
		 FROM comments c JOIN users u ON c.user_id = u.id
		 WHERE c.video_id = ? ORDER BY c.created_at DESC`, videoID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		rows.Scan(&c.ID, &c.VideoID, &c.UserID, &c.Username, &c.Content, &c.CreatedAt)
		comments = append(comments, c)
	}
	return comments, nil
}

func (d *DB) AddComment(videoID, userID int64, content string) (*models.Comment, error) {
	res, err := d.conn.Exec(
		`INSERT INTO comments (video_id, user_id, content) VALUES (?, ?, ?)`,
		videoID, userID, content,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	u, _ := d.GetUserByID(userID)
	return &models.Comment{
		ID: id, VideoID: videoID, UserID: userID,
		Username: u.Username, Content: content, CreatedAt: time.Now(),
	}, nil
}

func (d *DB) ToggleLike(videoID, userID int64) (liked bool, count int64, err error) {
	var existing int
	d.conn.QueryRow(`SELECT COUNT(*) FROM likes WHERE video_id=? AND user_id=?`, videoID, userID).Scan(&existing)
	if existing > 0 {
		d.conn.Exec(`DELETE FROM likes WHERE video_id=? AND user_id=?`, videoID, userID)
		liked = false
	} else {
		d.conn.Exec(`INSERT INTO likes (video_id, user_id) VALUES (?,?)`, videoID, userID)
		liked = true
	}
	d.conn.QueryRow(`SELECT COUNT(*) FROM likes WHERE video_id=?`, videoID).Scan(&count)
	return
}
