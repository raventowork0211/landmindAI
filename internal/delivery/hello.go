package delivery

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
)

func (h *HttpHandler) Register(c fiber.Ctx) error {
	msg := fmt.Sprintf("✋ %s", c.Params("*"))
    return c.SendString(msg)
}

func (h *HttpHandler) GetFlight(c fiber.Ctx) error {
	msg := fmt.Sprintf("💸 From: %s, To: %s", c.Params("from"), c.Params("to"))
    return c.SendString(msg)
}

func (h *HttpHandler) GetDictionary(c fiber.Ctx) error {
	msg := fmt.Sprintf("👴 %s is %s years old", c.Params("name"), c.Params("age"))
    return c.SendString(msg)
}

func (h *HttpHandler) GetName(c fiber.Ctx) error {
	msg := fmt.Sprintf("Hello, %s 👋!", c.Params("name"))
    return c.SendString(msg)
}
