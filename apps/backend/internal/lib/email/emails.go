package email

func (e *EmailClient) SendWelcomeEmail(to, firstName string) error {

	return e.SendEmail(to, "Welcome to boilerplate", "Welcome to go boilerplate")

}
