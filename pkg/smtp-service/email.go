package smtpservice

import (
	"bytes"
	"errors"
	"html/template"
	"strconv"

	mail "github.com/wneessen/go-mail"
)

type EmailProvider struct {
	Username string
	Password string
	Host     string
	Port     int
}

type OTPVerificationHTMLData struct {
	Otp      string
	Duration int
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

func (em *EmailProvider) sendEmail(
	recipant_email string,
	subject string,
	body string,
	fallBack_text string,
) error {
	if em.Username == "" || em.Password == "" || em.Host == "" || em.Port == 0 {
		return errors.New("[ERROR] Username, password, SMTP host and SMTP port are required")
	}

	client, err := mail.NewClient(
		em.Host,
		mail.WithPort(em.Port),
		mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
		mail.WithUsername(em.Username),
		mail.WithPassword(em.Password),
		mail.WithTLSPortPolicy(mail.NoTLS),
	)
	if err != nil {
		return errors.New("[ERROR] Error occured in email: " + err.Error())
	}

	msg := mail.NewMsg()

	if err = msg.From(em.Username); err != nil {
		return err
	}

	if err = msg.To(recipant_email); err != nil {
		return err
	}

	msg.Subject(subject)

	msg.SetBodyString(
		mail.TypeTextPlain,
		fallBack_text,
	)

	// html
	msg.AddAlternativeString(
		mail.TypeTextHTML,
		body,
	)

	if err := client.DialAndSend(msg); err != nil {
		return err
	}

	return nil
}

func (em *EmailProvider) SendVerificationOtpEmail(
	recipant_email string,
	otp string,
	duration int,
) error {
	tmpl, err := template.ParseFiles("templates/otp_verification.html") // parsing html
	if err != nil {
		return err
	}

	htmlData := OTPVerificationHTMLData{
		Otp:      otp,
		Duration: duration,
	}

	var htmlBody bytes.Buffer

	if err := tmpl.Execute(&htmlBody, htmlData); err != nil {
		return err
	}

	fallback_text := "Your One-Time-Password is " + otp + ". It is valid for " + strconv.Itoa(duration) + " minutes. Please do not share the OTP. Thank you for using Hookr."

	if err := em.sendEmail(
		recipant_email,
		"Verify Your Account",
		htmlBody.String(),
		fallback_text,
	); err != nil {
		return err
	}

	return nil
}
