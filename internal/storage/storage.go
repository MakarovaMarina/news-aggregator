package storage

import (
	"database/sql"
	"time"

	_ "github.com/lib/pq"
)

// Структура статьи
type Article struct {
	ID    int
	Title string
	Link  string
	Date  time.Time
}

// Хранилище
type Storage struct {
	db *sql.DB
}

// Создание нового хранилища с возвратом ошибки
func NewStorage(dbURL string) (*Storage, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, err
	}
	// Проверяем подключение
	if err := db.Ping(); err != nil {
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

// Получение последних N статей
func (s *Storage) GetLatest(n int) ([]Article, error) {
	rows, err := s.db.Query(
		"SELECT id, title, link, date FROM articles ORDER BY date DESC LIMIT $1", n,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var articles []Article
	for rows.Next() {
		var a Article
		if err := rows.Scan(&a.ID, &a.Title, &a.Link, &a.Date); err != nil {
			return nil, err
		}
		articles = append(articles, a)
	}
	return articles, nil
}

// Очистка таблицы (для тестов)
func (s *Storage) ClearArticles() error {
	_, err := s.db.Exec("DELETE FROM articles")
	return err
}
