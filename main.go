package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// Product represents the JSON payload accepted by POST /products.
// Validation rules are declared with `binding` struct tags, which Gin
// passes to the go-playground/validator library.
type Product struct {
	ProductName string  `json:"productName" binding:"required,min=3"`
	Description string  `json:"description" binding:"required"`
	Price       float64 `json:"price"       binding:"required,gt=0"`
	Category    string  `json:"category"    binding:"required"`
	Stock       int     `json:"stock"       binding:"gte=0"`
	Email       string  `json:"email"       binding:"required,email"`
}

// createProduct binds the JSON body to a Product, validates it,
// and returns 201 on success or 400 on any binding/validation error.
func createProduct(c *gin.Context) {
	var product Product

	// ShouldBindJSON = JSON decoding (binding) + struct-tag validation.
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": formatError(err),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Product created successfully",
		"product": product,
	})
}

// formatError turns binding errors into readable messages.
func formatError(err error) map[string]string {
	out := map[string]string{}

	// Validation failures (a rule in a struct tag was broken).
	var verrs validator.ValidationErrors
	if errors.As(err, &verrs) {
		for _, fe := range verrs {
			out[fe.Field()] = messageFor(fe)
		}
		return out
	}

	// Wrong JSON type, e.g. "price": "abc".
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		out[typeErr.Field] = fmt.Sprintf("must be of type %s, got %s", typeErr.Type, typeErr.Value)
		return out
	}

	// Malformed JSON, empty body, etc.
	out["body"] = err.Error()
	return out
}

func messageFor(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "min":
		return fmt.Sprintf("must be at least %s characters", fe.Param())
	case "gt":
		return fmt.Sprintf("must be greater than %s", fe.Param())
	case "gte":
		return fmt.Sprintf("must be greater than or equal to %s", fe.Param())
	case "email":
		return "must be a valid email address"
	default:
		return "is invalid"
	}
}

// useJSONFieldNames makes validation errors report the JSON field name
// (e.g. "productName") instead of the Go struct field name ("ProductName").
func useJSONFieldNames() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
			if name == "" || name == "-" {
				return f.Name
			}
			return name
		})
	}
}

func setupRouter() *gin.Engine {
	useJSONFieldNames()
	r := gin.Default()
	r.POST("/products", createProduct)
	return r
}

func main() {
	if err := setupRouter().Run(":8080"); err != nil {
		panic(err)
	}
}
