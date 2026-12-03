// Package middleware contains reusable Gin middleware for incoming requests.
// Keeping middleware in its own package keeps request-wide behavior separate from task handlers.
package middleware

import (
	"log"

	"github.com/gin-gonic/gin"
)

// RequestLogger returns a Gin handler function that logs each request before continuing.
// gin.HandlerFunc is the function type Gin calls as part of its request handling chain.
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		// The request method identifies the HTTP action, such as GET or POST.
		method := c.Request.Method
		// The request URL provides the path (and any query string) requested by the client.
		requestURL := c.Request.URL.String()

		// log.Printf writes the method and URL to Go's standard logger output.
		log.Printf("Method: %s, URL: %s", method, requestURL)

		// c.Next passes control to the next middleware or the matched route handler.
		c.Next()
	}
}
