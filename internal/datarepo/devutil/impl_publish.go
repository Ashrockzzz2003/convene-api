package devutil

import "github.com/IAmRiteshKoushik/convene-platform/internal/infra/amqp"

func (r *repoImpl) PublishNotification(message amqp.Message) bool {
	if r.amqp == nil {
		return false
	}
	return r.amqp.TryPublish(message)
}
