package config

import (
	"log"
	"net/http"
	"os"

	"github.com/robfig/cron/v3"
)

var cronJob *cron.Cron

// StartCronJob starts the cron job to keep the server alive
func StartCronJob() {
	cronJob = cron.New()

	// Every 14 minutes: */14 * * * *
	_, err := cronJob.AddFunc("*/14 * * * *", func() {
		apiURL := os.Getenv("API_URL")
		if apiURL == "" {
			log.Println("API_URL not set, skipping health check")
			return
		}

		resp, err := http.Get(apiURL)
		if err != nil {
			log.Printf("Error while sending request: %v", err)
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode == 200 {
			log.Println("GET request sent successfully")
		} else {
			log.Printf("GET request failed: %d", resp.StatusCode)
		}
	})

	if err != nil {
		log.Printf("Failed to schedule cron job: %v", err)
		return
	}

	cronJob.Start()
	log.Println("Cron job started successfully")
}

// StopCronJob stops the cron job
func StopCronJob() {
	if cronJob != nil {
		cronJob.Stop()
	}
}