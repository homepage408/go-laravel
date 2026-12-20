package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandler "app/handlers/auth"
	"app/handlers/customers"
	"app/handlers/inventory"
	"app/handlers/products"
	"app/handlers/vendors"
	"app/handlers/warehouses"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)

	route.Get("/login", authhandler.Show).Name("login")
	route.Post("/login", authhandler.Store)
	route.Post("/register", authhandler.RegisterStore).Name("register")

	route.Middleware(auth.Authenticate{}).Group(func(r *routing.Router) {
		r.Get("/dashboard", func(req *web.Request) *web.Response {
			return inertia.Render("Dashboard", nil)
		}).Name("dashboard")

		r.Get("/products", products.Index).Name("products.index")
		r.Post("/products", products.Store).Name("products.store")
		r.Delete("/products/{id}", products.Destroy).Name("products.destroy")

		r.Get("/warehouses", warehouses.Index).Name("warehouses.index")
		r.Post("/warehouses", warehouses.Store).Name("warehouses.store")
		r.Delete("/warehouses/{id}", warehouses.Destroy).Name("warehouses.destroy")

		r.Get("/customers", customers.Index).Name("customers.index")
		r.Post("/customers", customers.Store).Name("customers.store")
		r.Delete("/customers/{id}", customers.Destroy).Name("customers.destroy")

		r.Get("/vendors", vendors.Index).Name("vendors.index")
		r.Post("/vendors", vendors.Store).Name("vendors.store")
		r.Delete("/vendors/{id}", vendors.Destroy).Name("vendors.destroy")

		r.Get("/inventory", inventory.Index).Name("inventory.index")
		r.Post("/inventory", inventory.Store).Name("inventory.store")

		r.Post("/logout", authhandler.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
