package amqpqueries

// Message is a notification payload ready for asynchronous publishing.
type Message struct {
	NotificationID string
	Body           []byte
}
