package routes

import (
	"simpletax/app/facades"
	"simpletax/app/http/controllers"
)

func Api() {
	taxController := controllers.NewTaxController()
	facades.Route().Post("/api/w2/withheld", taxController.Withheld)
	facades.Route().Post("/api/w2/parse", taxController.Parse)
	facades.Route().Post("/api/w2/taxable-income", taxController.TaxableIncome)
}