package rest

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// BodyLimit rejects request bodies larger than limit with 413. limit uses
// Echo's size format and must already be validated: Echo panics on a value it
// cannot parse (see credential.AppConfig.Validate).
func BodyLimit(limit string) echo.MiddlewareFunc {
	return middleware.BodyLimit(limit)
}
