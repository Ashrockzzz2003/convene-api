package devutil

import (
	"context"
	"encoding/json/v2"
	"errors"

	"github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"
	devutilmodels "github.com/IAmRiteshKoushik/convene-platform/internal/models/devutil"
	"uuid"
)

var ErrNotificationQueueUnavailable = errors.New("notification queue unavailable")

func (s *impl) PublishNotification(_ context.Context, req *devutilmodels.NotificationRequest) (devutilmodels.NotificationAcceptedResponse, error) {
	notificationID := uuid.NewV7().String()
	envelope := devutilmodels.NotificationEnvelope{
		Version:          1,
		NotificationID:   notificationID,
		NotificationType: req.NotificationType,
		Email: devutilmodels.EmailNotification{
			Recipient: req.Recipient,
			Subject:   req.Subject,
			Body:      req.Body,
		},
	}

	body, err := json.Marshal(envelope)
	if err != nil {
		return devutilmodels.NotificationAcceptedResponse{}, err
	}

	accepted := s.store.GetStatusRepo().PublishNotification(amqp.Message{
		NotificationID: notificationID,
		Body:           body,
	})
	if !accepted {
		return devutilmodels.NotificationAcceptedResponse{}, ErrNotificationQueueUnavailable
	}

	return devutilmodels.NotificationAcceptedResponse{
		NotificationID: notificationID,
		Status:         "accepted",
	}, nil
}
