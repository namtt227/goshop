package email

import (
	"fmt"
	"log"
	"net/smtp"

	"goshop/email-service/config"
)

type Sender struct {
	cfg config.EmailConfig
}

func NewSender(cfg config.EmailConfig) *Sender {
	return &Sender{cfg: cfg}
}

func (s *Sender) SendWelcomeEmail(to, name string) error {
	subject := "Chào mừng bạn đến với GoShop! 🎉"
	body := welcomeEmailBody(name)
	msg := buildMessage(s.cfg.From, to, subject, body)
	return s.sendMail(to, msg)
}

func (s *Sender) SendPasswordResetEmail(to, otp string) error {
	subject := "Mã OTP đổi mật khẩu GoShop"
	body := passwordResetEmailBody(otp)
	msg := buildMessage(s.cfg.From, to, subject, body)
	return s.sendMail(to, msg)
}

func (s *Sender) sendMail(to, msg string) error {
	auth := smtp.PlainAuth("", s.cfg.Username, s.cfg.Password, s.cfg.SMTPHost)
	addr := fmt.Sprintf("%s:%s", s.cfg.SMTPHost, s.cfg.SMTPPort)
	err := smtp.SendMail(addr, auth, s.cfg.From, []string{to}, []byte(msg))
	if err != nil {
		log.Printf("Email: failed to send email to %s due to password or other issue: %v", to, err)
	}
	return err
}

func buildMessage(from, to, subject, body string) string {
	return fmt.Sprintf(
		"From: GoShop <%s>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n%s",
		from, to, subject, body,
	)
}