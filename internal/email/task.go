package email

const QueueName = "emails"

const (
	TypeVerification = "verification"
)

type Task struct {
	Type    string `json:"type"`
	To      string `json:"to"`
	Token   string `json:"token"`
	BaseURL string `json:"base_url"`
}
