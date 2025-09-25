package main

import (
	"log"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/models"
	"github.com/pocketbase/pocketbase/models/schema"
	"github.com/pocketbase/pocketbase/tools/types"
)

func main() {
	app := pocketbase.New()

	app.OnBeforeServe().Add(func(e *core.ServeEvent) error {
		e.Router.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
			return func(c echo.Context) error {
				c.Response().Header().Set("Access-Control-Allow-Origin", "http://localhost:3000")
				c.Response().Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
				c.Response().Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
				c.Response().Header().Set("Access-Control-Allow-Credentials", "true")

				if c.Request().Method == "OPTIONS" {
					return c.NoContent(204)
				}

				return next(c)
			}
		})

		return nil
	})

	app.OnAfterBootstrap().Add(func(e *core.BootstrapEvent) error {
		go func() {
			time.Sleep(100 * time.Millisecond)
			if err := createProductsCollection(app); err != nil {
				log.Printf("Info: %v", err)
			}
		}()
		return nil
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func createProductsCollection(app *pocketbase.PocketBase) error {
	collection, err := app.Dao().FindCollectionByNameOrId("products")
	if err == nil {
		log.Println("Updating products collection rules...")
		collection.ListRule = types.Pointer("")
		collection.ViewRule = types.Pointer("")
		if err := app.Dao().SaveCollection(collection); err != nil {
			return err
		}
		return nil
	}

	log.Println("Creating products collection...")

	// Create products collection
	collection = &models.Collection{}
	collection.Name = "products"
	collection.Type = models.CollectionTypeBase
	collection.Schema = schema.NewSchema(
		&schema.SchemaField{
			Name:     "name",
			Type:     schema.FieldTypeText,
			Required: true,
		},
		&schema.SchemaField{
			Name:     "description",
			Type:     schema.FieldTypeText,
			Required: false,
		},
		&schema.SchemaField{
			Name:     "total",
			Type:     schema.FieldTypeNumber,
			Required: true,
		},
	)

	// Set list rule to allow public read access
	collection.ListRule = types.Pointer("")
	collection.ViewRule = types.Pointer("")

	if err := app.Dao().SaveCollection(collection); err != nil {
		return err
	}

	return nil
}
