package devutilmodels

import v "github.com/go-ozzo/ozzo-validation/v4"

const NotificationTypeEmail = "email"

type NotificationRequest struct {
	NotificationType string `json:"notification_type"`
	Recipient        string `json:"recipient"`
	Subject          string `json:"subject"`
	Body             string `json:"body"`
}

type EmailNotification struct {
	Recipient string `json:"recipient"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
}

type NotificationEnvelope struct {
	Version          int               `json:"version"`
	NotificationID   string            `json:"notification_id"`
	NotificationType string            `json:"notification_type"`
	Email            EmailNotification `json:"email"`
}

type NotificationAcceptedResponse struct {
	NotificationID string `json:"notification_id"`
	Status         string `json:"status"`
}

func (r *NotificationRequest) Validate() error {
	return v.ValidateStruct(
		r,
		v.Field(
			&r.NotificationType,
			v.Required.Error("notification type is required"),
			v.In(NotificationTypeEmail).Error("notification type must be email"),
		),
		v.Field(&r.Recipient, v.Required.Error("recipient is required")),
		v.Field(&r.Subject, v.Required.Error("subject is required")),
		v.Field(&r.Body, v.Required.Error("body is required")),
	)
}
