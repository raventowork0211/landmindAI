package auth

import (
	"github.com/gofiber/fiber/v2"
	"github.com/raventowork0211/landmindAI/internal/domain/model"
	"github.com/raventowork0211/landmindAI/internal/infrastructure/logger"
	"go.uber.org/zap"
)

// Register godoc
// @Summary      Register a new user
// @Description  Create a new user account with OTP initialization
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request  body      model.RegisterReq  true  "Registration Info"
// @Success      200      {object}  model.RegisterResp
// @Failure      400      {object}  map[string]interface{}
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	req := new(model.RegisterReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}
	logger.ZapLogger.Info("info", zap.Any("info", req))
	resp, err := h.sessionUC.Register(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"error": false, "resp": resp})
}

// Login godoc
// @Summary      User Login
// @Description  Authenticate user and return tokens
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request  body      model.LoginReq  true  "Login Credentials"
// @Success      200      {object}  model.LoginResp
// @Failure      401      {object}  map[string]interface{}
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	req := new(model.LoginReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	resp, err := h.sessionUC.Login(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	return c.JSON(fiber.Map{"error": false, "resp": resp})
}

// ChangePwd godoc
// @Summary      Change Password
// @Description  Update password for an authenticated user
// @Security     BearerAuth
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request  body      model.ChangePwdReq  true  "Password Change Info"
// @Success      200      {object}  map[string]interface{}
// @Failure      400      {object}  map[string]interface{}
// @Router       /auth/change-password [post]
func (h *AuthHandler) ChangePwd(c *fiber.Ctx) error {
	req := new(model.ChangePwdReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	if err := h.pwdUC.ChangePassword(c.Context(), req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	return c.JSON(fiber.Map{"error": false, "msg": "password changed successfully"})
}

// ResetPwd godoc
// @Summary      Reset Password via OTP
// @Description  Reset user password using a valid OTP code
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request  body      model.ResetPwdReq  true  "Reset Password Info"
// @Success      200      {object}  model.ResetPwdResp
// @Failure      400      {object}  map[string]interface{}
// @Router       /auth/reset-password [post]
func (h *AuthHandler) ResetPwd(c *fiber.Ctx) error {
	req := new(model.ResetPwdReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	resp, err := h.pwdUC.ResetPassword(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	return c.JSON(fiber.Map{"error": false, "resp": resp})
}

// Logout godoc
// @Summary      User Logout
// @Description  Invalidate the refresh token and set user inactive
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request  body      model.LogoutReq  true  "Logout Info"
// @Success      200      {object}  model.LogoutResp
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	req := new(model.LogoutReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	resp, err := h.sessionUC.Logout(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	return c.JSON(fiber.Map{"error": false, "resp": resp})
}

// RenewToken godoc
// @Summary      Renew Access Token
// @Description  Get a new access token using a valid refresh token
// @Tags         Authentication
// @Accept       json
// @Produce      json
// @Param        request  body      model.RenewAccessTokenReq  true  "Renewal Info"
// @Success      200      {object}  model.RenewAccessTokenResp
// @Router       /auth/renew-token [post]
func (h *AuthHandler) RenewToken(c *fiber.Ctx) error {
	req := new(model.RenewAccessTokenReq)
	if err := c.BodyParser(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	resp, err := h.sessionUC.RenewAccessToken(c.Context(), req)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": true, "msg": err.Error()})
	}

	return c.JSON(fiber.Map{"error": false, "resp": resp})
}
