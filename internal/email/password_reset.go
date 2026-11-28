package email

import (
	"context"
	_ "embed"
	"fmt"
	"html"
)

//go:embed password_reset.html
var passwordResetHTMLTemplate string

func (s *SMTPClient) SendPasswordResetEmail(ctx context.Context, toEmail, code, baseURL string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	toEmail, err := s.prepareSend(toEmail)
	if err != nil {
		return err
	}
	subject := "Восстановление пароля — FitPulse"
	body := buildPasswordResetHTML(toEmail, code)
	return s.deliverMessage(ctx, toEmail, subject, body)
}

func buildPasswordResetHTML(emailAddr, code string) string {
	style := "<style>" + emailCSS + "</style>"
	return fmt.Sprintf(
		passwordResetHTMLTemplate,
		style,
		html.EscapeString(emailAddr),
		html.EscapeString(code),
	)
}
