package main

import (
	"flag"
	"fmt"
	"os"

	"amazonjobsbot/bot"
	"amazonjobsbot/email"
)

func main() {
	// Job search flags
	location := flag.String("location", "Miami, FL", "Location to search for jobs")
	interval := flag.Int("interval", 30, "Interval in minutes between runs")

	// Email configuration flags
	smtpServer := flag.String("smtp-server", "smtp.gmail.com", "SMTP server address")
	smtpPort := flag.Int("smtp-port", 587, "SMTP server port")
	emailFrom := flag.String("email-from", "", "Sender email address")
	emailTo := flag.String("email-to", "", "Recipient email address")
	emailPassword := flag.String("email-password", "", "Email password (use app password for Gmail)")
	enableEmail := flag.Bool("enable-email", false, "Enable email notifications")

	flag.Parse()

	if *location == "" {
		fmt.Println("Please provide a location using -location flag")
		os.Exit(1)
	}

	// Create email sender if enabled
	var emailSender *email.EmailSender
	if *enableEmail {
		if *emailFrom == "" || *emailTo == "" || *emailPassword == "" {
			fmt.Println("Error: Email enabled but missing required flags:")
			fmt.Println("  -email-from: sender email address")
			fmt.Println("  -email-to: recipient email address")
			fmt.Println("  -email-password: email password")
			os.Exit(1)
		}

		emailConfig := email.EmailConfig{
			SMTPServer: *smtpServer,
			SMTPPort:   *smtpPort,
			FromEmail:  *emailFrom,
			ToEmail:    *emailTo,
			Password:   *emailPassword,
			Enabled:    true,
		}
		emailSender = email.NewEmailSender(emailConfig)
		fmt.Println("📧 Email notifications enabled")
	} else {
		fmt.Println("📧 Email notifications disabled (use -enable-email to enable)")
	}

	b := bot.NewBot(*location, *interval, emailSender)
	b.Start()
}
