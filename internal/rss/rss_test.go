package rss

import "testing"

// Тест проверяет, что StartFeeds запускается без критических ошибок.
// Он не проверяет содержимое RSS, только что функция не падает.
func TestFetchFeed(t *testing.T) {
	urls := []string{"https://ria.ru/export/rss2/archive/index.xml"}

	// Запускаем RSS-парсер
	_, errs := StartFeeds(urls, 1)

	// Проверяем, что ошибок нет (или логируем, если есть)
	select {
	case err := <-errs:
		if err != nil {
			t.Logf("error fetching feed: %v", err)
		}
	default:
		t.Log("no errors during RSS fetch")
	}
}
