package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MakarovaMarina/news-aggregator/internal/storage"
)

func TestGetNews(t *testing.T) {
	// Создаем хранилище с подключением к PostgreSQL
	st, err := storage.NewStorage("postgres://postgres:17052001@localhost:5432/newsdb?sslmode=disable")
	if err != nil {
		t.Fatalf("failed to create storage: %v", err)
	}

	// Очищаем таблицу перед тестом
	err = st.ClearArticles()
	if err != nil {
		t.Fatalf("failed to clear articles: %v", err)
	}
	// Добавляем тестовые статьи
	err = st.SaveArticle(storage.Article{Title: "Test 1", Link: "http://example.com/1"})
	if err != nil {
		t.Fatalf("failed to save article: %v", err)
	}
	err = st.SaveArticle(storage.Article{Title: "Test 2", Link: "http://example.com/2"})
	if err != nil {
		t.Fatalf("failed to save article: %v", err)
	}

	// Создаем сервер
	s := NewServer("./static", st)

	// Выполняем запрос
	req := httptest.NewRequest(http.MethodGet, "/api/news/2", nil)
	w := httptest.NewRecorder()
	s.Router().ServeHTTP(w, req)

	// Проверяем статус
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	// Декодируем JSON
	var articles []storage.Article
	err = json.Unmarshal(w.Body.Bytes(), &articles)
	if err != nil {
		t.Fatalf("invalid JSON response: %v", err)
	}

	// Проверяем количество статей
	if len(articles) != 2 {
		t.Errorf("expected 2 articles, got %d", len(articles))
	}
}
