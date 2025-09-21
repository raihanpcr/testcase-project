package main

import (
	"log"
	"os"
	"testcase-project/config"
	"testcase-project/handler"
	middlewareProject "testcase-project/middleware"
	"testcase-project/model"
	"testcase-project/pkg"
	"testcase-project/repository"
	"testcase-project/service"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {

	config.LoadEnv()
	db := config.DBInit()

	// Migration to database
	if err := db.AutoMigrate(
		&model.User{}, 
		&model.Cart{}, 
		&model.CartItem{}, 
		&model.Product{}, 
		&model.Transaction{}, 
		&model.TransactionItem{},
	); err != nil {
		panic("Auto migrate fail : "+ err.Error())
	}

	log.Println("Auto migrate success")

	passHasher := pkg.NewBcrypt()

	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo, passHasher)
	userHandler := handler.NewUserHandler(userService)

	productRepo := repository.NewProductRepository(db)
	productService := service.NewProductService(productRepo)
	productHandler := handler.NewProductHandler(productService)

	cartRepo := repository.NewCartRepository(db)
	cartService := service.NewCartService(cartRepo)
	cartHandler := handler.NewCartHandler(cartService)

	e := echo.New()
	e.Validator = &handler.CustomValidator{Validator: validator.New()}
	e.Use(middleware.Logger())
	e.Use(middleware.CORS())

	api := e.Group("/api")
	user := api.Group("/user")
	product := api.Group("/product")
	cart := api.Group("/cart")

	// User routes
	user.POST("/register", userHandler.Register)
	user.POST("/login", userHandler.Login)
	
	// Product routes
	product.GET("", productHandler.GetAll)

	jwtSecret := os.Getenv("JWT_SECRET")
	
	// Admin middleware
	user.Use(middlewareProject.JWTMiddleware(jwtSecret))
	user.GET("", userHandler.GetAllUser)

	// Product middleware
	product.Use(middlewareProject.JWTMiddleware(jwtSecret))
	product.POST("", productHandler.Create)
	product.PUT("/:id", productHandler.Update)
	product.DELETE("/:id", productHandler.Delete)

	// Cart middleware
	cart.Use(middlewareProject.JWTMiddleware(jwtSecret))
	cart.POST("", cartHandler.AddToCart)
	cart.GET("", cartHandler.GetCart)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Auth service listening on port %s", port)
	e.Logger.Fatal(e.Start(":" + port))
}