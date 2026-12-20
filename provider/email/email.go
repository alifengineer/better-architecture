package email

import (
	"fmt"
	"net/http"
)

type (
	EmailMsg struct {
		To      string
		Subject string
		Body    string
	}

	EmailProvider interface {
		SendEmail(EmailMsg) error
	}

	EmailProviderImpl struct{}
)

func EmailProviderProvider() EmailProvider {
	return &EmailProviderImpl{}
}

func (p *EmailProviderImpl) SendEmail(msg EmailMsg) error {
	// Implement email sending logic here using an email service provider
	// For example, you can use SMTP, SendGrid, or any other email service
	// This is a placeholder implementation
	req, err := http.NewRequest("POST", "https://api.emailservice.com/send", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	// Add email message details to the request body

	// Send the request and handle the response
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to send email: %s", resp.Status)
	}

	return nil
}

var _ EmailProvider = (*EmailProviderImpl)(nil)
