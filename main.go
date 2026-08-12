package main

import (
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	db := NewDB()
	defer db.Close()

	repo := NewProductRepo(db)
	h := &ProductHandler{repo: repo}
	i := &StreakActivityHandler{repo: NewStreakActivityRepo(db)}

	app := fiber.New()
	app.Use(logger.New()) // request logging, nice to have during dev

	app.Post("/products", h.Create)
	app.Get("/products", h.GetAll)
	app.Get("/products/:id", h.GetByID)
	app.Put("/products/:id", h.Update)
	app.Delete("/products/:id", h.Delete)

	app.Post("/streakactivity", i.Create)
	app.Get("/streakactivity", i.GetAll)
	app.Get("/streakactivity/:id", i.GetByID)
	app.Put("/streakactivity/:id", i.Update)
	app.Delete("/streakactivity/:id", i.Delete)
	app.Post("/streakactivity/:id/archive", i.Archive)

	log.Fatal(app.Listen(":8080"))
}
