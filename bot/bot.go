package bot

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"amazonjobsbot/email"
	"amazonjobsbot/scraper"
	"amazonjobsbot/types"
)

type Bot struct {
	Location    string
	Interval    time.Duration
	EmailSender *email.EmailSender
}

func NewBot(location string, intervalMinutes int, emailSender *email.EmailSender) *Bot {
	return &Bot{
		Location:    location,
		Interval:    time.Duration(intervalMinutes) * time.Minute,
		EmailSender: emailSender,
	}
}

func (b *Bot) Start() {
	fmt.Printf("Starting bot for location: %s. Interval: %v\n", b.Location, b.Interval)

	ticker := time.NewTicker(b.Interval)
	defer ticker.Stop()

	// Run immediately once
	b.runTask()

	for range ticker.C {
		b.runTask()
	}
}

func (b *Bot) runTask() {
	fmt.Println("Running scraping task...")
	startTime := time.Now()

	scr, err := scraper.NewScraper()
	if err != nil {
		log.Printf("Error creating scraper: %v\n", err)
		return
	}
	defer scr.Close()

	jobs, err := scr.Scrape(b.Location)
	if err != nil {
		log.Printf("Error scraping jobs: %v\n", err)
		return
	}

	fmt.Printf("Scraped %d jobs in %v\n", len(jobs), time.Since(startTime))

	// Send email notification if jobs found
	if len(jobs) > 0 && b.EmailSender != nil {
		fmt.Printf("Sending email notification for %d jobs...\n", len(jobs))
		if err := b.EmailSender.SendJobNotification(jobs, b.Location); err != nil {
			log.Printf("Error sending email: %v\n", err)
		} else {
			fmt.Println("✅ Email sent successfully!")
		}
	}

	if len(jobs) > 0 {
		if err := b.saveJobs(jobs); err != nil {
			log.Printf("Error saving jobs: %v\n", err)
		}
	} else {
		fmt.Println("No jobs found for the specified location; skipping JSON generation.")
	}
}

func (b *Bot) saveJobs(jobs []types.Job) error {
	filename := fmt.Sprintf("jobs_%s.json", time.Now().Format("20060102_150405"))
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(jobs)
}
