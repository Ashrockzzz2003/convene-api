package statushttp

import (
	"net/http"

	"github.com/IAmRiteshKoushik/convene-platform/internal/middleware"
	"github.com/IAmRiteshKoushik/convene-platform/internal/pkg/router"
	"github.com/go-chi/chi/v5"
)

func (c *Controller) ConfigRouter() {
	routes := &router.ServiceRouter{
		Middlewares: chi.Middlewares{
			middleware.RecoverHandler(c.log, c.resp),
			middleware.TraceHandler(c.log),
			middleware.LoggerHandler(c.log),
			middleware.ContentTypeValidator(c.log, c.resp, "application/json"),
		},
		Routes: []router.CommonRouter{
			{
				Endpoint: "/amqp-health",
				Method:   http.MethodGet,
				Handler:  c.CheckAMQPQueueStatus,
			},
			{
				Endpoint: "/db-health",
				Method:   http.MethodGet,
				Handler:  c.CheckDbStatus,
			},
			{
				Endpoint: "/kv-health",
				Method:   http.MethodGet,
				Handler:  c.CheckKvStatus,
			},
			{
				Endpoint: "/rustfs-health",
				Method:   http.MethodGet,
				Handler:  c.CheckRustFSStatus,
			},
			{
				Endpoint: "/rustfs-presigned-put",
				Method:   http.MethodPost,
				Handler:  c.CreateRustFSPresignedPut,
			},
			{
				Endpoint: "/rustfs-upload-probe",
				Method:   http.MethodPost,
				Handler:  c.UploadRustFSWithPresignedPut,
			},
			{
				Endpoint: "/amqp-notif",
				Method:   http.MethodPost,
				Handler:  c.AddNotification,
			},
		},
	}

	c.Router = routes
}
