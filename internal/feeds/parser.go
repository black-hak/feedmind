package feeds

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
)

// Item represents a single entry from any RSS/Atom feed.
type Item struct {
	Title     string
	Link      string
	Summary   string
	Published time.Time
	Source    string // Feed origin URL
}

// FetchAll reads every feed URL listed in feedsFile and returns
// entries published after the given lastRun timestamp.
func FetchAll(feedsFile string, lastRun time.Time) ([]Item, error) {
	data, err := os.ReadFile(feedsFile)
	if err != nil {
		return nil, fmt.Errorf("cannot read feeds file %q: %w", feedsFile, err)
	}

	parser := gofeed.NewParser()
	var items []Item

	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		feed, err := parser.ParseURL(line)
		if err != nil {
			log.Printf("[WARN] skipping feed %s: %v", line, err)
			continue
		}

		for _, entry := range feed.Items {
			if entry.PublishedParsed == nil || !entry.PublishedParsed.After(lastRun) {
				continue
			}
			items = append(items, Item{
				Title:     entry.Title,
				Link:      entry.Link,
				Summary:   entry.Description,
				Published: *entry.PublishedParsed,
				Source:    feed.Link,
			})
		}
	}

	log.Printf("[INFO] fetched %d new items since %v", len(items), lastRun)
	return items, nil
}
