// Package middleware contains Fiber middleware used by the user-api.
package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

// RequestIDHeader is both the response header name and the locals key
// used to share the request id with downstream handlers.
const RequestIDHeader = "X-Request-ID"

// RequestID injects a unique id into every response. If the client
// already supplied an X-Request-ID (e.g. from a load balancer), it is
// preserved. The id is also stored in c.Locals so handlers and the
// logger middleware can correlate logs.
func RequestID() fiber.Handler {
	return func(c *fiber.Ctx) error {
		id := c.Get(RequestIDHeader)
		if id == "" {
			id = uuid.New().String()
		}
		c.Set(RequestIDHeader, id)
		c.Locals(RequestIDHeader, id)
		return c.Next()
	}
}
