package notification

type Notifier interface {
	SendNotification(customer string) 
}