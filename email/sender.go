package email

import (
	"bytes"
	"fmt"
	"html/template"
	"net/smtp"

	"amazonjobsbot/types"
)

// EmailConfig holds the SMTP configuration
type EmailConfig struct {
	SMTPServer string
	SMTPPort   int
	FromEmail  string
	ToEmail    string
	Password   string
	Enabled    bool
}

// EmailSender handles sending email notifications
type EmailSender struct {
	config EmailConfig
}

// NewEmailSender creates a new email sender
func NewEmailSender(config EmailConfig) *EmailSender {
	return &EmailSender{config: config}
}

// SendJobNotification sends an email with the list of jobs found
func (e *EmailSender) SendJobNotification(jobs []types.Job, location string) error {
	if !e.config.Enabled {
		return nil
	}

	if len(jobs) == 0 {
		return nil
	}

	subject := fmt.Sprintf("🚨 %d Amazon Jobs Found in %s", len(jobs), location)
	body, err := e.generateHTMLBody(jobs, location)
	if err != nil {
		return fmt.Errorf("failed to generate email body: %v", err)
	}

	return e.sendEmail(subject, body)
}

// generateHTMLBody creates an HTML email body with job listings
func (e *EmailSender) generateHTMLBody(jobs []types.Job, location string) (string, error) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <style>
        body {
            font-family: Arial, sans-serif;
            line-height: 1.6;
            color: #333;
            max-width: 800px;
            margin: 0 auto;
            padding: 20px;
        }
        .header {
            background: linear-gradient(135deg, #FF9900 0%, #FF6600 100%);
            color: white;
            padding: 30px;
            border-radius: 10px;
            margin-bottom: 30px;
            text-align: center;
        }
        .header h1 {
            margin: 0;
            font-size: 28px;
        }
        .header p {
            margin: 10px 0 0 0;
            font-size: 16px;
            opacity: 0.9;
        }
        .job-card {
            background: #f8f9fa;
            border-left: 4px solid #FF9900;
            padding: 20px;
            margin-bottom: 20px;
            border-radius: 5px;
            transition: transform 0.2s;
        }
        .job-card:hover {
            transform: translateX(5px);
            box-shadow: 0 2px 8px rgba(0,0,0,0.1);
        }
        .job-title {
            font-size: 20px;
            font-weight: bold;
            color: #232F3E;
            margin-bottom: 10px;
        }
        .job-title a {
            color: #232F3E;
            text-decoration: none;
        }
        .job-title a:hover {
            color: #FF9900;
        }
        .job-location {
            color: #666;
            font-size: 14px;
            margin-bottom: 10px;
        }
        .job-id {
            color: #999;
            font-size: 12px;
        }
        .apply-button {
            display: inline-block;
            background: #FF9900;
            color: white;
            padding: 10px 20px;
            text-decoration: none;
            border-radius: 5px;
            margin-top: 10px;
            font-weight: bold;
        }
        .apply-button:hover {
            background: #FF6600;
        }
        .footer {
            text-align: center;
            margin-top: 40px;
            padding-top: 20px;
            border-top: 1px solid #ddd;
            color: #666;
            font-size: 14px;
        }
    </style>
</head>
<body>
    <div class="header">
        <h1>🎯 New Amazon Jobs Alert!</h1>
        <p>Found {{.JobCount}} new positions in {{.Location}}</p>
    </div>

    {{range .Jobs}}
    <div class="job-card">
        <div class="job-title">
            <a href="{{.Link}}" target="_blank">{{.Title}}</a>
        </div>
        <div class="job-location">📍 {{.Location}}</div>
        {{if .JobID}}<div class="job-id">Job ID: {{.JobID}}</div>{{end}}
        <a href="{{.Link}}" class="apply-button" target="_blank">View Job →</a>
    </div>
    {{end}}

    <div class="footer">
        <p>This is an automated notification from your Amazon Jobs Bot</p>
        <p>Keep applying and good luck! 🍀</p>
    </div>
</body>
</html>
`

	t, err := template.New("email").Parse(tmpl)
	if err != nil {
		return "", err
	}

	data := struct {
		Jobs     []types.Job
		Location string
		JobCount int
	}{
		Jobs:     jobs,
		Location: location,
		JobCount: len(jobs),
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

// sendEmail sends an email using SMTP
func (e *EmailSender) sendEmail(subject, htmlBody string) error {
	auth := smtp.PlainAuth("", e.config.FromEmail, e.config.Password, e.config.SMTPServer)

	// Construct email message
	msg := []byte(fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=UTF-8\r\n"+
			"\r\n"+
			"%s",
		e.config.FromEmail,
		e.config.ToEmail,
		subject,
		htmlBody,
	))

	addr := fmt.Sprintf("%s:%d", e.config.SMTPServer, e.config.SMTPPort)
	return smtp.SendMail(addr, auth, e.config.FromEmail, []string{e.config.ToEmail}, msg)
}
