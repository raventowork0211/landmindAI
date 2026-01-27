package middleware

import (
	"errors"
	"log"
	"os"
	"strings"
	"time"

	"github.com/casbin/casbin"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

var JWTSigningKey []byte

func init() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// Just a warning for dev, or fatal if strict
		log.Println("Warning: JWT_SECRET environment variable is not set")
	}
	JWTSigningKey = []byte(secret)
}

type SkyWallClaims struct {
	ID       string
	Username string
	Role     string
	jwt.RegisteredClaims
}

const (
	AuthorizationHeaderKey  = "Authorization"
	AuthorizationTypeBearer = "bearer"
	AuthorizationPayloadKey = "authorization_payload"
)

// AuthMiddleware handles JWT validation and Casbin enforcement
func AuthMiddleware(enforcer *casbin.Enforcer) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authorizationHeader := c.Get(AuthorizationHeaderKey)
		if len(authorizationHeader) == 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authorization header is not provided"})
		}

		fields := strings.Fields(authorizationHeader)
		if len(fields) < 2 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid authorization header format"})
		}

		authorizationType := strings.ToLower(fields[0])
		if authorizationType != AuthorizationTypeBearer {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authorization type is not bearer"})
		}

		accessToken := fields[1]
		payload, err := ParseJWT(accessToken)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
		}

		// Determine action based on Method
		var action string
		switch c.Method() {
		case fiber.MethodGet:
			action = "read"
		case fiber.MethodPost, fiber.MethodPut, fiber.MethodDelete:
			action = "write"
		default:
			action = "read"
		}

		// Enforce the policy
		// Use c.Path() for the exact path, or c.Route().Path for the pattern (e.g. /users/:id)
		ok := enforcer.Enforce(payload.Role, c.Path(), action)
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Access Denied"})
		}

		// Store payload in Locals
		c.Locals(AuthorizationPayloadKey, payload)
		return c.Next()
	}
}

// AuthMiddlewareNotPermission validates JWT but skips Casbin enforcement
func AuthMiddlewareNotPermission() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authorizationHeader := c.Get(AuthorizationHeaderKey)
		if len(authorizationHeader) == 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authorization header is not provided"})
		}

		fields := strings.Fields(authorizationHeader)
		if len(fields) < 2 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "invalid authorization header format"})
		}

		authorizationType := strings.ToLower(fields[0])
		if authorizationType != AuthorizationTypeBearer {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authorization type is not bearer"})
		}

		accessToken := fields[1]
		payload, err := ParseJWT(accessToken)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
		}

		c.Locals(AuthorizationPayloadKey, payload)
		return c.Next()
	}
}

// AuthMiddlewareParamsQuery checks token in query string
func AuthMiddlewareParamsQuery() fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := c.Query("token")
		if len(token) == 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "authorization token is not provided"})
		}

		payload, err := ParseJWT(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": err.Error()})
		}

		c.Locals(AuthorizationPayloadKey, payload)
		return c.Next()
	}
}

// RetrieveCurrentUserAttrs retrieves the claims stored in Locals
func RetrieveCurrentUserAttrs(c *fiber.Ctx) (*SkyWallClaims, error) {
	payload := c.Locals(AuthorizationPayloadKey)
	if payload == nil {
		return nil, errors.New("no user found in context")
	}

	claims, ok := payload.(*SkyWallClaims)
	if !ok {
		return nil, errors.New("invalid user claims format")
	}

	return claims, nil
}

// RequestLoggingMiddleware logs request and response details
// Note: Fiber handles bodies differently than net/http. We access the internal buffers.
func RequestLoggingMiddleware(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()

		// Access Request Body
		reqBody := c.Body()

		// Process Request
		err := c.Next()

		duration := time.Since(start)
		statusCode := c.Response().StatusCode()

		// Access Response Body (Careful: this might be expensive for large responses)
		resBody := c.Response().Body()

		// Safely handle potentially non-JSON or binary bodies for logging
		logReqBody := string(reqBody)
		if len(logReqBody) > 1000 {
			logReqBody = logReqBody[:1000] + "...(truncated)"
		}

		// If response is compressed (gzip), you might see binary garbage here without decompression
		logResBody := string(resBody)
		if len(logResBody) > 1000 {
			logResBody = logResBody[:1000] + "...(truncated)"
		}

		// Try to parse query params for clean logging
		var queryParams map[string]string
		// c.Queries() returns map[string]string
		queryParams = c.Queries()

		logEntry := logger.With(
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.Any("query_params", queryParams),
			zap.String("req_body", logReqBody),
			zap.Int("status", statusCode),
			zap.Duration("latency", duration),
			zap.String("res_body", logResBody),
		)

		if err != nil {
			logEntry = logEntry.With(zap.Error(err))
		}

		switch {
		case statusCode >= 500:
			logEntry.Error("Server error")
		case statusCode >= 400:
			logEntry.Warn("Client error")
		default:
			logEntry.Info("Request processed")
		}

		return err
	}
}
