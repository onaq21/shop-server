package main 

import (
	"os"
	"net/http"
	"html/template"
	"github.com/onaq21/shop-server/internal/auth"
	"github.com/onaq21/shop-server/internal/config"
	"github.com/onaq21/shop-server/internal/logger"
	"github.com/onaq21/shop-server/internal/handlers"
	"github.com/onaq21/shop-server/internal/storage/sqlite"
)

func main() {
	cfg := config.MustLoad()

	logg := logger.New(cfg.Env)
	logg.Info("logger initialized", "env", cfg.Env)

	storage, err := sqlite.New(cfg.StoragePath)
	if err != nil {
		logg.Error("open db error", "err", err)
		os.Exit(1)
	}
	defer storage.DB.Close()
	logg.Info("open db success")

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		logg.Error("JWT_SECRET is not set")
		os.Exit(1)
	}
	auth.InitJWT(jwtSecret)

	templates := make(map[string]*template.Template)
	templates["register"] = template.Must(template.ParseFiles("internal/templates/base.html", "internal/templates/register.html"))
	templates["login"]    = template.Must(template.ParseFiles("internal/templates/base.html", "internal/templates/login.html"))
	templates["home"]     = template.Must(template.ParseFiles("internal/templates/base.html", "internal/templates/home.html"))
	templates["edit"]     = template.Must(template.ParseFiles("internal/templates/base.html", "internal/templates/edit.html"))
	templates["cart"] = template.Must(template.ParseFiles("internal/templates/base.html", "internal/templates/cart.html"))
	logg.Info("templates loaded successfully")

	h := handlers.NewHandler(storage, logg, templates)

	mux := http.NewServeMux()
	fs := http.FileServer(http.Dir("static"))

	mux.Handle("/static/", http.StripPrefix("/static/", fs))
	mux.HandleFunc("GET /login", h.ShowLoginFormHandler)
	mux.HandleFunc("POST /login", h.LoginUserHandler)
	mux.HandleFunc("GET /register", h.ShowRegisterFormHandler)
	mux.HandleFunc("POST /register", h.RegisterUserHandler)
	mux.HandleFunc("POST /logout", h.LogoutHandler)

	protected := http.NewServeMux()
	protected.HandleFunc("/", h.HomeHandler)
	protected.HandleFunc("GET /products/{id}/edit", h.ShowEditProductFormHandler)
	protected.HandleFunc("GET /cart", h.CartHandler)
	protected.HandleFunc("POST /products", h.CreateProductHandler)
	protected.HandleFunc("POST /products/{id}/edit", h.UpdateProductHandler)
	protected.HandleFunc("POST /products/{id}/delete", h.DeleteProductHandler)
	protected.HandleFunc("POST /cart/add", h.AddToCartHandler)
	protected.HandleFunc("POST /cart/decrease", h.DecreaseCartItemHandler)
	protected.HandleFunc("POST /cart/increase", h.IncreaseCartItemHandler)
	mux.Handle("/", auth.RequireAuth(protected))

	logg.Info("starting HTTP server", "address", cfg.Address)
	if err := http.ListenAndServe(cfg.Address, mux); err != nil {
		logg.Error("HTTP server failed to start", "address", cfg.Address, "err", err)
		os.Exit(1)
	}
}