package service

import (
	"crypto/tls"
	"fmt"

	"github.com/go-mail/mail/v2"
	"github.com/sirupsen/logrus"
)

type EmailService struct {
	host string
	port int
	user string
	pass string
}

func NewEmailService(host string, port int, user, pass string) *EmailService {
	return &EmailService{
		host: host,
		port: port,
		user: user,
		pass: pass,
	}
}

// SendPaymentNotification отправляет уведомление о платеже.
func (s *EmailService) SendPaymentNotification(to string, amount float64) error {
	content := fmt.Sprintf(`
		<h1>Спасибо за оплату!</h1>
		<p>Сумма: <strong>%.2f RUB</strong></p>
		<small>Это автоматическое уведомление</small>
	`, amount)

	m := mail.NewMessage()
	m.SetHeader("From", s.user)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Платёж успешно проведён")
	m.SetBody("text/html", content)

	d := mail.NewDialer(s.host, s.port, s.user, s.pass)
	d.TLSConfig = &tls.Config{
		ServerName:         s.host,
		InsecureSkipVerify: false,
	}

	if err := d.DialAndSend(m); err != nil {
		logrus.Errorf("SMTP error: %v", err)
		return fmt.Errorf("email sending failed")
	}

	logrus.Infof("Email sent to %s", to)
	return nil
}

// SendCreditNotification отправляет уведомление о кредите.
func (s *EmailService) SendCreditNotification(to string, creditAmount, monthlyPayment float64) error {
	content := fmt.Sprintf(`
		<h1>Кредит оформлен</h1>
		<p>Сумма кредита: <strong>%.2f RUB</strong></p>
		<p>Ежемесячный платёж: <strong>%.2f RUB</strong></p>
		<small>Это автоматическое уведомление</small>
	`, creditAmount, monthlyPayment)

	m := mail.NewMessage()
	m.SetHeader("From", s.user)
	m.SetHeader("To", to)
	m.SetHeader("Subject", "Кредит успешно оформлен")
	m.SetBody("text/html", content)

	d := mail.NewDialer(s.host, s.port, s.user, s.pass)
	d.TLSConfig = &tls.Config{
		ServerName:         s.host,
		InsecureSkipVerify: false,
	}

	if err := d.DialAndSend(m); err != nil {
		logrus.Errorf("SMTP error: %v", err)
		return fmt.Errorf("email sending failed")
	}

	logrus.Infof("Credit notification sent to %s", to)
	return nil
}
