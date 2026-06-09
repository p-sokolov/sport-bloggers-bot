package bot

type UserSession struct {
	State State

	FIO         string
	Phone       string
	Email       string
	Subscribers string
	Topic       string
}