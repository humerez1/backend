package main

import (
	"fmt"
	"templates/cmd"
	"templates/controllers"
	"templates/database"
	"templates/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
)

// @Version 1.0.0
// @Title Backend API Template Maker
// @Description Api to manage templates.
// @ContactName ShipEdge
// @ContactEmail abce@email.com
// @ContactURL http://shipedge.com
// @TermsOfServiceUrl http://shipedge.com
// @LicenseName MIT
// @LicenseURL https://en.wikipedia.org/wiki/MIT_License
// @Security AuthorizationHeader read write
// @SecurityScheme AuthorizationHeader http bearer Input your token
func main() {
	database.Connect()
	app := fiber.New(fiber.Config{
		BodyLimit: 50 * 1024 * 1024,
		Views:     controllers.InitTemplateEngine(),
	})

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:4200,http://localhost:8081,https://appdev.templatemakr.com/,https://sso.omniorders.com/",
		AllowMethods:     "GET,POST,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders:     "Content-Type, Authorization",
		ExposeHeaders:    "Location",
		AllowCredentials: true,
	}))
	routes.Setup(app)
	if err := cmd.Execute(); err != nil {
		fmt.Println(err)
	} else {
		app.Listen(":8080")
	}
}
