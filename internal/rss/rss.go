package rss

import (
	"log"
	"time"

	"github.com/mmcdole/gofeed"
)

// Article представляет одну публикацию из RSS.
type Article struct {
	Title       string
	Description string
	PubDate     time.Time
	Link        string
	Source      string
}

// StartFeeds запускает обход фидов в отдельных горутинах.
// Возвращает канал для статей и канал для ошибок.
func StartFeeds(feeds []string, pollMinutes int) (chan Article, chan error) {
	articles := make(chan Article)
	errs := make(chan error)

	for _, feedURL := range feeds {
		go func(url string) {
			fp := gofeed.NewParser()
			ticker := time.NewTicker(time.Duration(pollMinutes) * time.Minute)
			defer ticker.Stop()

			// Первоначальный обход сразу
			fetchFeed(url, fp, articles, errs)

			for range ticker.C {
				fetchFeed(url, fp, articles, errs)
			}
		}(feedURL)
	}

	return articles, errs
}

func fetchFeed(url string, fp *gofeed.Parser, articles chan<- Article, errs chan<- error) {
	feed, err := fp.ParseURL(url)
	if err != nil {
		errs <- err
		return
	}
	for _, item := range feed.Items {
		pub := Article{
			Title:       item.Title,
			Description: item.Description,
			Link:        item.Link,
			Source:      feed.Title,
		}
		if item.PublishedParsed != nil {
			pub.PubDate = *item.PublishedParsed
		} else {
			pub.PubDate = time.Now()
		}
		articles <- pub
	}
	log.Printf("Fetched %d items from %s", len(feed.Items), url)
}
