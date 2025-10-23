package main

import (
	"database/sql"
	"log"
	"time"

	"github.com/mmcdole/gofeed"
)

// Конфигурация
type Config struct {
	DatabaseURL         string
	PollIntervalMinutes int
	Feeds               []string
}

// Структура статьи
type Article struct {
	Title string
	Link  string
	Date  time.Time
}

// Хранилище
type Storage struct {
	db *sql.DB
}

// Создание нового хранилища
func NewStorage(dbURL string) (*Storage, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, err
	}
	return &Storage{db: db}, nil
}

// Сохранение статьи
func (s *Storage) SaveArticle(a Article) error {
	_, err := s.db.Exec(
		"INSERT INTO articles (title, link, date) VALUES ($1, $2, $3)",
		a.Title, a.Link, a.Date,
	)
	return err
}

// Получение фидов RSS
func FetchFeed(url string) ([]Article, error) {
	fp := gofeed.NewParser()
	feed, err := fp.ParseURL(url)
	if err != nil {
		return nil, err
	}

	var articles []Article
	for _, item := range feed.Items {
		date := time.Now()
		if item.PublishedParsed != nil {
			date = *item.PublishedParsed
		}
		articles = append(articles, Article{
			Title: item.Title,
			Link:  item.Link,
			Date:  date,
		})
	}
	return articles, nil
}

func main() {
	cfg := Config{
		DatabaseURL:         "postgres://postgres:17052001@localhost:5432/newsdb?sslmode=disable",
		PollIntervalMinutes: 10,
		Feeds:               []string{"https://ria.ru/export/rss2/archive/index.xml"},
	}

	st, err := NewStorage(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to DB: %v", err)
	}

	ticker := time.NewTicker(time.Duration(cfg.PollIntervalMinutes) * time.Minute)
	defer ticker.Stop()

	for {
		for _, feedURL := range cfg.Feeds {
			articles, err := FetchFeed(feedURL)
			if err != nil {
				log.Printf("Error fetching feed %s: %v", feedURL, err)
				continue
			}
			for _, a := range articles {
				if err := st.SaveArticle(a); err != nil {
					log.Printf("Error saving article: %v", err)
				} else {
					log.Printf("Saved article: %s", a.Title)
				}
			}
		}
		<-ticker.C
	}
}
