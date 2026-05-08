package scheduler

import (
	"log"
	"os"
	"strconv"
	"fmt"

	"github.com/robfig/cron/v3"
)

// RunDaemon starts the cron scheduler that triggers the daily briefing.
// DAEMON_HOUR sets the delivery hour (0–23). Defaults to 7 (7:00 AM).
func RunDaemon(jobFunc func()) {
	hour := 7
	if h, err := strconv.Atoi(os.Getenv("DAEMON_HOUR")); err == nil {
		hour = h
	}

	schedule := fmt.Sprintf("0 %d * * *", hour)
	log.Printf("[INFO] Daemon scheduled: daily at %02d:00 (cron: %s)", hour, schedule)

	c := cron.New()
	_, err := c.AddFunc(schedule, func() {
		log.Println("[INFO] Running scheduled briefing...")
		jobFunc()
	})
	if err != nil {
		log.Fatalf("[ERROR] Failed to register cron job: %v", err)
	}

	c.Start()
	log.Println("[INFO] FeedMind daemon running. Waiting for scheduled time...")

	// Block forever (daemon mode)
	select {}
}
