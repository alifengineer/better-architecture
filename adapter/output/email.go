package output

import (
	"better-arch/application/user"
	"better-arch/provider/email"
)

type (
	EmailProviderAdapterImpl struct {
		provider email.EmailProvider
	}
)

func EmailProviderAdapter(provider email.EmailProvider) user.EmailSender {
	return &EmailProviderAdapterImpl{
		provider: provider,
	}
}

func (p *EmailProviderAdapterImpl) SendEmail(msg user.EmailMsg) error {
	sendMsg := email.EmailMsg{
		To:      msg.To,
		Subject: msg.Subject,
		Body:    msg.Body,
	}

	err := p.provider.SendEmail(sendMsg)
	if err != nil {
		return err
	}

	return nil
}
