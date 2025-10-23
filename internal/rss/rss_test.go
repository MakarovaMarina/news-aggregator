package rss

import "testing"

func TestFetchFeed(t *testing.T) {
	urls := []string{"https://ria.ru/export/rss2/archive/index.xml"}

	_, errs := StartFeeds(urls, 1)

	select {
	case err := <-errs:
		if err != nil {
			t.Logf("error fetching feed: %v", err)
		}
	default:
		t.Log("no errors during RSS fetch")
	}
}
