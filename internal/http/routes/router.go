package routes

import (
	"log/slog"
	"net/http"

	"github.com/anton-chornobai/beton.git/internal/http/handlers"
	user_handler "github.com/anton-chornobai/beton.git/internal/http/handlers/auth"
	product_handler "github.com/anton-chornobai/beton.git/internal/http/handlers/products"

	"github.com/anton-chornobai/beton.git/internal/http/middleware"
	userMiddleware "github.com/anton-chornobai/beton.git/internal/http/middleware/user"
	authService "github.com/anton-chornobai/beton.git/internal/modules/auth/application"
	contactService "github.com/anton-chornobai/beton.git/internal/modules/contact/application"
	"github.com/anton-chornobai/beton.git/internal/modules/orders/application"
	productService "github.com/anton-chornobai/beton.git/internal/modules/product/application"
	userService "github.com/anton-chornobai/beton.git/internal/modules/user/application"
)

func SetUpRoutes(
	logger *slog.Logger,
	authSvc *authService.UserService,
	userQuerySvc *userService.UserService,
	orderService *application.OrderService,
	productService *productService.ProductService,
	userContactService contactService.UserContactService,
) http.Handler {
	authHandler := user_handler.AuthHandler{
		UserService: authSvc,
	}

	productHandler := product_handler.NewProductsHandler(productService, logger)

	userHandler := user_handler.UserHandler{
		QueryService: userQuerySvc,
	}

	orderHandler := handlers.NewOrdersHandler(logger, orderService)

	userContactHandler := handlers.NewUserContactHandler(&userContactService, logger)

	router := http.NewServeMux()
	//AUTH
	router.HandleFunc("POST /signup", authHandler.SignupByEmail)
	router.HandleFunc("POST /login", authHandler.LoginByEmail)
	router.HandleFunc("POST /verify", authHandler.Verify)
	//PROFILE
	router.HandleFunc("GET /profile", userHandler.GetByID)
	//ORDERS
	router.HandleFunc("GET /v1/orders", orderHandler.Get)
	router.HandleFunc("POST /v1/orders", userMiddleware.GetUsersID(http.HandlerFunc(orderHandler.Create)))
	router.Handle("DELETE /v1/orders/{id}", userMiddleware.AdminOnly(authSvc, http.HandlerFunc(orderHandler.Delete)))
	//PRODUCTS
	router.Handle("POST /v1/products", userMiddleware.AdminOnly(authSvc, http.HandlerFunc(productHandler.Create)))
	router.Handle("GET /v1/products", userMiddleware.GetUsersRoleWithContext(http.HandlerFunc(productHandler.GetProducts)))
	router.Handle("GET /v1/products/{id}", http.HandlerFunc(productHandler.GetProductByID))
	router.Handle("DELETE /v1/products/{id}", userMiddleware.AdminOnly(authSvc, http.HandlerFunc(productHandler.DeleteByID)))
	router.Handle("PATCH /v1/products/{id}", userMiddleware.AdminOnly(authSvc, http.HandlerFunc(productHandler.Update)))
	//CONTACTS
	router.HandleFunc("POST /contacts", userContactHandler.Post)
	router.HandleFunc("DELETE /contacts/{id}", userContactHandler.Delete)
	//SWAGGER DOCUMENTATION UI
	router.Handle(
		"/swagger/",
		http.StripPrefix("/swagger/", handlers.SwaggerDocHandler()),
	)

	return middleware.LogMethodInfo(logger, middleware.CorsMiddleware(router))
}
