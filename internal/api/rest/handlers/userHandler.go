package handlers

import (
	"go-ecom-app/internal/api/rest"
	"go-ecom-app/internal/service"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	// svc userService.UserService
	svc service.UserService
}

func SetupUserRoutes(rh *rest.RestHandler) {

	app := rh.App

	svc := service.UserService{}
	handler := UserHandler{
		svc: svc,
	}

	// Public routes
	app.Post("/register", handler.RegisterUser)
	app.Post("/login", handler.Login)

	// Private routes
	app.Get("/verify", handler.GetVerificationCode)
	app.Post("/verify", handler.Verfiy)
	app.Post("/profile", handler.CreateProfile)
	app.Get("/profile", handler.GetProfile)

	app.Post("/cart", handler.AddToCart)
	app.Get("/cart", handler.GetCart)
	app.Get("/order", handler.GetOrders)
	app.Get("/order/:id", handler.GetOrder)

	app.Get("/become-seller", handler.BecomeSeller)
}

func (h *UserHandler) RegisterUser(ctx *fiber.Ctx) error {
	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "Register user not implemented",
	})
}

func (h *UserHandler) Login(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "Login not implemented",
	})
}

func (h *UserHandler) GetVerificationCode(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "Get verification code not implemented",
	})
}

func (h *UserHandler) Verfiy(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "verify code not implemented",
	})
}

func (h *UserHandler) CreateProfile(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "create profile not implemented",
	})
}

func (h *UserHandler) GetProfile(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "get profile not implemented",
	})
}

func (h *UserHandler) AddToCart(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "add to cart not implemented",
	})
}

func (h *UserHandler) GetCart(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "get cart not implemented",
	})
}

func (h *UserHandler) GetOrders(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "get orders not implemented",
	})
}

func (h *UserHandler) GetOrder(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "get order by id not implemented",
	})
}

func (h *UserHandler) CreateOrder(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "create order not implemented",
	})
}

func (h *UserHandler) BecomeSeller(ctx *fiber.Ctx) error {

	return ctx.Status(http.StatusNotImplemented).JSON(&fiber.Map{
		"message": "become seller not implemented",
	})
}
