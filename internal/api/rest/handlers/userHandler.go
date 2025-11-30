package handlers

import (
	"go-ecom-app/internal/api/rest"
	"go-ecom-app/internal/domain"
	"go-ecom-app/internal/dto"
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

	user := dto.UserSignUp{}

	err := ctx.BodyParser(&user)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}
	token, err := h.svc.SignUp(user)

	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"message": "Could not register user",
			"error":   err.Error(),
		})
	}

	return ctx.Status(http.StatusCreated).JSON(&fiber.Map{
		"message": "User registered successfully",
		"token":   token,
	})
}

func (h *UserHandler) Login(ctx *fiber.Ctx) error {
	input := dto.UserLogin{}
	err := ctx.BodyParser(&input)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}
	token, err := h.svc.Login(input)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"message": "Could not login user",
			"error":   err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "User logged in successfully",
		"token":   token,
	})
}

func (h *UserHandler) GetVerificationCode(ctx *fiber.Ctx) error {
	user := domain.User{}
	err := ctx.BodyParser(&user)
	if err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "Invalid request body",
			"error":   err.Error(),
		})
	}

	code, err := h.svc.GetVerificationCode(user)
	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"message": "Could not get verification code",
			"error":   err.Error(),
		})
	}

	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Verification code retrieved successfully",
		"code":    code,
	})
}

func (h *UserHandler) Verfiy(ctx *fiber.Ctx) error {
	// input := struct {
	// 	ID   uint `json:"id"`
	// 	Code int  `json:"code"`
	// }{}
	// err := ctx.BodyParser(&input)
	// if err != nil {
	// 	return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
	// 		"message": "Invalid request body",
	// 		"error":   err.Error(),
	// 	})
	// }

	// err = h.svc.VerifyCode(input.ID, input.Code)
	// if err != nil {
	// 	return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
	// 		"message": "Could not verify code",
	// 		"error":   err.Error(),
	// 	})
	// }

	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Code verified successfully",
	})
}

func (h *UserHandler) CreateProfile(ctx *fiber.Ctx) error {
	// input := dto.UserProfile{}
	// err := ctx.BodyParser(&input)
	// if err != nil {
	// 	return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
	// 		"message": "Invalid request body",
	// 		"error":   err.Error(),
	// 	})
	// }

	// err = h.svc.CreateProfile(input.ID, input)
	// if err != nil {
	// 	return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
	// 		"message": "Could not create profile",
	// 		"error":   err.Error(),
	// 	})
	// }

	return ctx.Status(http.StatusCreated).JSON(&fiber.Map{
		"message": "Profile created successfully",
	})
}

func (h *UserHandler) GetProfile(ctx *fiber.Ctx) error {
	// id := ctx.Query("id")
	// if id == "" {
	// 	return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
	// 		"message": "ID is required",
	// 	})
	// }

	// profile, err := h.svc.GetProfile(id)
	// if err != nil {
	// 	return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
	// 		"message": "Could not retrieve profile",
	// 		"error":   err.Error(),
	// 	})
	// }

	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Profile retrieved successfully",
		// "profile": profile,
	})
}

func (h *UserHandler) AddToCart(ctx *fiber.Ctx) error {
	// input := dto.CartItem{}
	// err := ctx.BodyParser(&input)
	// if err != nil {
	// 	return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
	// 		"message": "Invalid request body",
	// 		"error":   err.Error(),
	// 	})
	// }

	// cart, err := h.svc.CreateCart(input, input.User)
	// if err != nil {
	// 	return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
	// 		"message": "Could not add to cart",
	// 		"error":   err.Error(),
	// 	})
	// }

	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Item added to cart successfully",
		// "cart":    cart,
	})
}

func (h *UserHandler) GetCart(ctx *fiber.Ctx) error {
	// userId := ctx.Query("userId")
	// if userId == "" {
	// 	return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
	// 		"message": "User ID is required",
	// 	})
	// }

	// cart, err := h.svc.FindCart(userId)
	// if err != nil {
	// 	return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
	// 		"message": "Could not retrieve cart",
	// 		"error":   err.Error(),
	// 	})
	// }

	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Cart retrieved successfully",
		// "cart":    cart,
	})
}

func (h *UserHandler) GetOrders(ctx *fiber.Ctx) error {
	// user := domain.User{}
	// err := ctx.BodyParser(&user)
	// if err != nil {
	// 	return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
	// 		"message": "Invalid request body",
	// 		"error":   err.Error(),
	// 	})
	// }

	// orders, err := h.svc.GetOrders(user)
	// if err != nil {
	// 	return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
	// 		"message": "Could not retrieve orders",
	// 		"error":   err.Error(),
	// 	})
	// }

	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Orders retrieved successfully",
		// "orders":  orders,
	})
}

func (h *UserHandler) GetOrder(ctx *fiber.Ctx) error {
	// id := ctx.Params("id")
	// userId := ctx.Query("userId")
	// if id == "" || userId == "" {
	// 	return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
	// 		"message": "Order ID and User ID are required",
	// 	})
	// }

	// order, err := h.svc.GetOrderById(id, userId)
	// if err != nil {
	// 	return ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
	// 		"message": "Could not retrieve order",
	// 		"error":   err.Error(),
	// 	})
	// }

	return ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Order retrieved successfully",
		// "order":   order,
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
