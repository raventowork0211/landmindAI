package auth

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
)
func (h *AuthHandler) GetFlight(c *fiber.Ctx) error {
	msg := fmt.Sprintf("💸 From: %s, To: %s", c.Params("from"), c.Params("to"))
    return c.SendString(msg)
}

func (h *AuthHandler) GetDictionary(c *fiber.Ctx) error {
	msg := fmt.Sprintf("👴 %s is %s years old", c.Params("name"), c.Params("age"))
    return c.SendString(msg)
}

func (h *AuthHandler) GetName(c *fiber.Ctx) error {
	msg := fmt.Sprintf("Hello, %s 👋!", c.Params("name"))
    return c.SendString(msg)
}
