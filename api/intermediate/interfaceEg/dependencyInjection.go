package interfaceeg

import "fmt"

type Notifier interface {
	SendNotification(message string) error
}

type EmailNotifier struct {
	Email string
}

func (e EmailNotifier) SendNotification(message string) error {
	fmt.Println("Sending email notification", message)
	return nil
}

type SmsNotifier struct {
	Phone string
}

func (s SmsNotifier) SendNotification(message string) error {
	fmt.Println("Sending Sms notification", message)
	return nil
}

func NotifyUser(n Notifier, message string) error {
	return n.SendNotification(message)
}

func DependencyInjection() {
	email := EmailNotifier{Email: "rajesh@gmail.com"}
	phone := SmsNotifier{Phone: "7338760236"}
	NotifyUser(email, "hello world email")
	NotifyUser(phone, "hello world phone")
}
