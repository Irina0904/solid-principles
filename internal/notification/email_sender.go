package notification

import "fmt"

type EmailSender struct {
	message string
}

func NewEmailSender() *EmailSender {
	return &EmailSender{}
}
func (es *EmailSender) SetMessage(message string) {
	es.message = message
}
// Имплементируем интерфейс Notifier
func (es *EmailSender) SendNotification(customer string) {
	fmt.Println("----------------------------------------")
	fmt.Printf("Отправил письмо на электронную почту клиенту %s:\n%s\n", customer, es.message)
}