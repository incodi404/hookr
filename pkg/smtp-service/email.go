package smtpservice

import "errors"

type EmailProvider struct {
	Username string
	Password string
	Host     string
	Port     int
}

func EmailProviderByGmail(
	username string,
	password string,
) *EmailProvider {
	return &EmailProvider{
		Username: username,
		Password: password,
	}
}

func (em *EmailProvider) SendEmail(
	recipant_email string,
	subject string,
	body string,
	fallBack_text string,
) error {
	if em.Username == "" || em.Password == "" || em.Host == "" || em.Port == 0 {
		return errors.New("Username, password, SMTP host and SMTP port are required")
	}

	return nil
}
