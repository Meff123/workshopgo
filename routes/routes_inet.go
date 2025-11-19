package routes

import (
	c "go-fiber-test/controllers"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/basicauth"
)

func InetRoutes(app *fiber.App) {
	api := app.Group("/api")
	v1 := api.Group("/v1")
	v3 := api.Group("/v3")

	app.Get("/", c.HelloTest)
	v1.Post("/fact/:number", c.Fact)
	v1.Post("/register", c.Resgister)
	v3.Post("/fifa", c.NametoAscii)

	dog := v1.Group("/dog", basicauth.New(basicauth.Config{
		Users: map[string]string{
			"gofiber": "21022566",
		},
	}))

	dog.Get("", c.GetDogs)
	dog.Get("/filter", c.GetDog)
	dog.Get("/json", c.GetDogsJson)
	dog.Post("/", c.AddDog)
	dog.Put("/:id", c.UpdateDog)
	dog.Delete("/:id", c.RemoveDog)
	dog.Get("/deletedata", c.FindDeleteData)
	dog.Get("/range", c.GetDogsInRange)

	company := v1.Group("/company", basicauth.New(basicauth.Config{
		Users: map[string]string{
			"gofiber": "21022566",
		},
	}))

	company.Get("", c.GetCompanys)
	company.Get("/filter", c.GetCompany)
	company.Post("/", c.AddCompany)
	company.Put("/:id", c.UpdateCompany)
	company.Delete("/:id", c.RemoveCompany)

	v1.Get("/profile", c.GetProfiles)
	profile := v1.Group("/profile", basicauth.New(basicauth.Config{
		Users: map[string]string{
			"testgo": "23012023",
		},
	}))
	profile.Get("/filter", c.GetProfile)
	profile.Post("/", c.AddProfile)
	profile.Put("/:id", c.UpdateProfile)
	profile.Delete("/:id", c.RemoveProfile)
	profile.Get("/gen", c.GetGeneration)
	profile.Get("/search", c.SearchEmployee)
}
