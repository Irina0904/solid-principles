package notification

import "fmt"

type SMSSender struct {
	sms string
}

func NewSMSSender() *SMSSender {
	return &SMSSender{}
}

func (ss *SMSSender) SetMessage(sms string) {
	ss.sms = sms
}
// Имплементируем интерфейс Notifier
func (ss *SMSSender) SendNotification(customer string) {
	fmt.Println("----------------------------------------")
	fmt.Printf("Отправил смс клиенту %s:\n%s\n", customer, ss.sms)
}
