package scraper

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"amazonjobsbot/types"

	"github.com/playwright-community/playwright-go"
)

type Scraper struct {
	pw      *playwright.Playwright
	browser playwright.Browser
}

func NewScraper() (*Scraper, error) {
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("could not start playwright: %v", err)
	}
	browser, err := pw.Chromium.Launch(playwright.BrowserTypeLaunchOptions{
		Headless: playwright.Bool(true),
		Args: []string{
			"--disable-blink-features=AutomationControlled",
			"--user-agent=Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		},
	})
	if err != nil {
		return nil, fmt.Errorf("could not launch browser: %v", err)
	}
	return &Scraper{pw: pw, browser: browser}, nil
}

func (s *Scraper) Close() {
	if s.browser != nil {
		s.browser.Close()
	}
	if s.pw != nil {
		s.pw.Stop()
	}
}

func (s *Scraper) Scrape(location string) ([]types.Job, error) {
	page, err := s.browser.NewPage()
	if err != nil {
		return nil, fmt.Errorf("could not create page: %v", err)
	}
	defer page.Close()

	// Construct URL
	// Simple URL encoding for location. For "Miami, FL", it should be "Miami%2C+FL"
	encodedLoc := strings.ReplaceAll(location, " ", "+")
	encodedLoc = strings.ReplaceAll(encodedLoc, ",", "%2C")
	url := fmt.Sprintf("https://amazon.jobs/en/search?base_query=&loc_query=%s", encodedLoc)

	fmt.Printf("Navigating to %s\n", url)
	if _, err = page.Goto(url); err != nil {
		return nil, fmt.Errorf("could not goto: %v", err)
	}

	var allJobs []types.Job

	for {
		// Wait for job tiles
		// We wait for either job tiles OR a "no results" message.
		// For now, assume results exist.
		_, err = page.WaitForSelector(".job-tile", playwright.PageWaitForSelectorOptions{
			Timeout: playwright.Float(10000),
		})
		if err != nil {
			fmt.Println("No job tiles found (timeout). Maybe no results or page load error.")
			break
		}

		// Get all tiles
		tiles, err := page.Locator(".job-tile").All()
		if err != nil {
			return nil, fmt.Errorf("could not get tiles: %v", err)
		}

		fmt.Printf("Found %d jobs on this page\n", len(tiles))

		for _, tile := range tiles {
			title, _ := tile.Locator(".job-title").InnerText()
			link, _ := tile.Locator(".job-link").GetAttribute("href")
			locationText, _ := tile.Locator(".location-and-id").InnerText()

			// Clean up location text (it often contains "Job ID: ...")
			// Format: "Miami, FL, USA | Job ID: 123456"
			locParts := strings.Split(locationText, "|")
			loc := strings.TrimSpace(locParts[0])
			jobID := ""
			if len(locParts) > 1 {
				jobID = strings.TrimSpace(strings.ReplaceAll(locParts[1], "Job ID:", ""))
			}

			// Filter by location - only include jobs that match the requested location
			if !s.matchesLocation(loc, location) {
				continue
			}

			// Fix relative link
			if !strings.HasPrefix(link, "http") {
				link = "https://amazon.jobs" + link
			}

			allJobs = append(allJobs, types.Job{
				Title:    title,
				Location: loc,
				Link:     link,
				JobID:    jobID,
			})
		}

		// For verification, limit to 2 pages. REMOVE THIS IN PRODUCTION.
		if len(allJobs) >= 20 {
			break
		}

		// Check for Next button
		// Selector: .btn.circle.right
		nextButton := page.Locator(".btn.circle.right")
		count, err := nextButton.Count()
		if err != nil {
			fmt.Printf("Error checking for next button: %v\n", err)
			break
		}

		if count > 0 {
			// Check if it is disabled or hidden?
			// Usually if it exists, it's clickable.
			// But sometimes it might be disabled at the end.
			// I'll try to click it.
			fmt.Println("Clicking Next page...")
			if err = nextButton.Click(); err != nil {
				fmt.Printf("Could not click next button (might be end of results): %v\n", err)
				break
			}
			// Wait for new results to load
			randomDelay()
			// Wait for network idle again
			page.WaitForLoadState(playwright.PageWaitForLoadStateOptions{
				State: playwright.LoadStateNetworkidle,
			})
		} else {
			fmt.Println("No Next button found. End of results.")
			break
		}
	}

	return allJobs, nil
}

// matchesLocation checks if the job location matches the requested location
// For "Miami, FL", it checks if the location contains both "Miami" and "FL"
func (s *Scraper) matchesLocation(jobLocation, requestedLocation string) bool {
	jobLoc := strings.ToLower(jobLocation)
	reqLoc := strings.ToLower(requestedLocation)

	// Split requested location by comma to get city and state
	parts := strings.Split(reqLoc, ",")

	// Check if all parts of the requested location are present in the job location
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" && !strings.Contains(jobLoc, part) {
			return false
		}
	}

	return true
}

func randomDelay() {
	time.Sleep(time.Duration(rand.Intn(3)+2) * time.Second)
}
