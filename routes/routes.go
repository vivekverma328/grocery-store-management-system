package routes

import (
	"net/http"

	"github.com/vivekverma328/grocery-store-management-system/handlers"
	"github.com/vivekverma328/grocery-store-management-system/middleware"
	"github.com/vivekverma328/grocery-store-management-system/repository"
	"github.com/vivekverma328/grocery-store-management-system/services"

	"github.com/gorilla/mux"
)

func RegisterRoutes() *mux.Router {
	r := mux.NewRouter().StrictSlash(true)

	r.Use(middleware.Logger)
	r.Use(middleware.JSONMiddleware)
	r.Use(middleware.CORSMiddleware)

	userRepo := repository.NewUserRepository()
	userService := services.NewUserService(userRepo)
	userHandler := handlers.NewUserHandler(userService)

	productRepo := repository.NewProductRepository()
	productService := services.NewProductService(productRepo)
	productHandler := handlers.NewProductHandler(productService)

	authRepo := repository.NewAuthRepository()
	authService := services.NewAuthService(authRepo)
	authHandler := handlers.NewAuthHandler(authService)

	cartRepo := repository.NewCartRepository()
	cartService := services.NewCartService(cartRepo)
	cartHandler := handlers.NewCartHandler(cartService)

	orderRepo := repository.NewOrderRepository()
	orderService := services.NewOrderService(orderRepo)
	orderHandler := handlers.NewOrderHandler(orderService)

	dashboardRepo := repository.NewDashboardRepository()
	dashboardService := services.NewDashboardService(dashboardRepo)
	dashboardHandler := handlers.NewDashboardHandler(dashboardService)

	aiService := services.NewAIService()
	aiHandler := handlers.NewAIHandler(aiService, dashboardService)

	api := r.PathPrefix("/api/v1").Subrouter()

	api.HandleFunc("/users", userHandler.CreateUser).Methods("POST", "OPTIONS")
	api.HandleFunc("/users", userHandler.GetUsers).Methods("GET", "OPTIONS")
	api.HandleFunc("/users/{id}", userHandler.GetUserById).Methods("GET", "OPTIONS")
	api.HandleFunc("/users/{id}", userHandler.UpdateUser).Methods("PUT", "OPTIONS")
	api.HandleFunc("/users/{id}", userHandler.DeleteUser).Methods("DELETE", "OPTIONS")

	//Public product routes
	api.HandleFunc("/products", productHandler.GetProducts).Methods("GET", "OPTIONS")
	api.HandleFunc("/products/{id}", productHandler.GetProductById).Methods("GET", "OPTIONS")

	//Protected admin/staff product roles
	adminRoutes := api.PathPrefix("").Subrouter()

	adminRoutes.Use(middleware.AuthMiddleware)
	adminRoutes.Use(middleware.RoleMiddleware("admin", "staff"))

	adminRoutes.HandleFunc("/products", productHandler.CreateProduct).Methods("POST", "OPTIONS")
	adminRoutes.HandleFunc("/products/{id}", productHandler.UpdateProduct).Methods("PUT", "OPTIONS")
	adminRoutes.HandleFunc("/products/{id}", productHandler.DeleteProduct).Methods("DELETE", "OPTIONS")
	adminRoutes.HandleFunc("/admin/orders", orderHandler.GetAllOrders).Methods("GET", "OPTIONS")
	adminRoutes.HandleFunc("/admin/orders/{id}/status", orderHandler.UpdateOrderStatus).Methods("PUT", "OPTIONS")
	adminRoutes.HandleFunc("/admin/dashboard", dashboardHandler.GetStats).Methods("GET", "OPTIONS")
	adminRoutes.HandleFunc("/admin/ai/store-summary", aiHandler.GenerateStoreSummary).Methods("GET", "OPTIONS")

	api.HandleFunc("/auth/signup", authHandler.SignUp).Methods("POST", "OPTIONS")
	api.HandleFunc("/auth/login", authHandler.Login).Methods("POST", "OPTIONS")

	customerRoutes := api.PathPrefix("").Subrouter()

	customerRoutes.Use(middleware.AuthMiddleware)
	customerRoutes.Use(middleware.RoleMiddleware("customer", "admin", "staff"))

	customerRoutes.HandleFunc("/cart/items", cartHandler.AddItemToCart).Methods("POST", "OPTIONS")
	customerRoutes.HandleFunc("/cart", cartHandler.GetCart).Methods("GET", "OPTIONS")
	customerRoutes.HandleFunc("/cart/items/{itemId}", cartHandler.RemoveItemFromCart).Methods("DELETE", "OPTIONS")

	customerRoutes.HandleFunc("/orders", orderHandler.PlaceOrder).Methods("POST", "OPTIONS")
	customerRoutes.HandleFunc("/orders", orderHandler.GetMyOrders).Methods("GET", "OPTIONS")

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome Home"))
	})

	return r
}
