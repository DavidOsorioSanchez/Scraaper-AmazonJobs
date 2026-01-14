# Amazon Jobs Bot

This bot scrapes job listings from [amazon.jobs](https://amazon.jobs/en/) for a specific location (default: Miami, FL) and sends email notifications when jobs are found.

## Features

- Scrapes job title, location, link, and job ID
- **Email notifications** when jobs are found (with HTML formatted job listings)
- Filters jobs by location (only sends jobs matching your search location)
- Runs every 30 minutes (configurable)
- Saves data to JSON files with timestamps
- Uses Playwright for scraping to handle dynamic content
- Includes basic stealth measures (User-Agent, disabled automation flags)

## Prerequisites

- Go 1.21+
- Playwright dependencies (installed automatically on first run, or via `go run github.com/playwright-community/playwright-go/cmd/playwright install --with-deps`)
- Email account for notifications (Gmail recommended)

## Installation

1.  Clone the repository.
2.  Initialize the module:
    ```bash
    go mod tidy
    ```
3.  Install Playwright browsers:
    ```bash
    go run github.com/playwright-community/playwright-go/cmd/playwright install
    ```

## Usage

### Basic Usage (No Email)

Run the bot with default settings (Miami, FL, 30 mins):

```bash
go run main.go
```

Custom location and interval:

```bash
go run main.go -location "New York, NY" -interval 60
```

### With Email Notifications

To enable email notifications, use the `-enable-email` flag along with email configuration:

```bash
go run main.go \
  -location "Miami, FL" \
  -interval 30 \
  -enable-email \
  -email-from "your-email@gmail.com" \
  -email-to "recipient@example.com" \
  -email-password "your-app-password"
```

#### Gmail Setup

For Gmail, you need to use an **App Password** instead of your regular password:

1. Go to your Google Account settings
2. Navigate to Security → 2-Step Verification
3. Scroll down to "App passwords"
4. Generate a new app password for "Mail"
5. Use this 16-character password in the `-email-password` flag

**Note:** You must have 2-Step Verification enabled to use App Passwords.

### Available Flags

- `-location` - Location to search for jobs (default: "Miami, FL")
- `-interval` - Interval in minutes between runs (default: 30)
- `-enable-email` - Enable email notifications (default: false)
- `-smtp-server` - SMTP server address (default: "smtp.gmail.com")
- `-smtp-port` - SMTP server port (default: 587)
- `-email-from` - Sender email address
- `-email-to` - Recipient email address
- `-email-password` - Email password (use app password for Gmail)

## Output

- **JSON Files**: Creates `jobs_YYYYMMDD_HHMMSS.json` files in the current directory after each successful scrape
- **Email**: Sends HTML formatted email with job listings when jobs are found (if enabled)

## Structure

- `main.go`: Entry point with CLI flags
- `bot/`: Contains the scheduling and task logic
- `scraper/`: Contains the Playwright scraping logic
- `email/`: Email notification system with HTML templates
- `types/`: Shared data structures

