package controllers

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/support/path"

	"simpletax/app/services"
)

const maxW2UploadBytes = 10 << 20

type TaxController struct {
	tax *services.TaxService
}

func NewTaxController() *TaxController {
	return &TaxController{
		tax: services.NewTaxService(),
	}
}

func (c *TaxController) Withheld(ctx http.Context) http.Response {
	w2, resp := c.parseUploadedW2(ctx)
	if resp != nil {
		return resp
	}
	return ctx.Response().Success().Json(c.tax.Withheld(w2))
}

func (c *TaxController) Parse(ctx http.Context) http.Response {
	w2, resp := c.parseUploadedW2(ctx)
	if resp != nil {
		return resp
	}
	return ctx.Response().Success().Json(http.Json{
		"boxes": w2.Entries(),
	})
}

func (c *TaxController) TaxableIncome(ctx http.Context) http.Response {
	w2, resp := c.parseUploadedW2(ctx)
	if resp != nil {
		return resp
	}
	return ctx.Response().Success().Json(c.tax.TaxableIncome(w2))
}

func (c *TaxController) parseUploadedW2(ctx http.Context) (services.W2, http.Response) {
	upload, err := ctx.Request().File("w2")
	if err != nil {
		return services.W2{}, ctx.Response().Json(http.StatusBadRequest, http.Json{
			"error": "missing PDF upload; use multipart field name \"w2\"",
		})
	}

	if strings.ToLower(upload.GetClientOriginalExtension()) != "pdf" {
		return services.W2{}, ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "upload must be a PDF file"})
	}

	size, err := upload.Size()
	if err != nil {
		return services.W2{}, ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "could not read uploaded file size"})
	}
	if size > maxW2UploadBytes {
		return services.W2{}, ctx.Response().Json(http.StatusBadRequest, http.Json{
			"error": fmt.Sprintf("PDF exceeds maximum size of %d bytes", maxW2UploadBytes),
		})
	}

	rel, err := upload.Store("tmp/w2-uploads")
	if err != nil {
		return services.W2{}, ctx.Response().Json(http.StatusBadRequest, http.Json{
			"error": "could not store uploaded PDF",
		})
	}

	fullPath := filepath.Join(path.Storage("app"), filepath.FromSlash(rel))
	defer os.Remove(fullPath)

	w2, err := services.ParseW2PDF(fullPath)
	if err != nil {
		return services.W2{}, ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{
			"error": err.Error(),
		})
	}
	return w2, nil
}