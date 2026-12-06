package validation

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ziadhanii/realworld-go-vue/backend/api/models"
)

var ValidatorUser = validator.New()

func ValidateUser(c fiber.Ctx) error {
	var errors []*models.IError
	var body models.UserModel

	// Parse request body
	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			fiber.Map{"error": "Invalid request body"},
		)
	}

	// Validate user data
	err := ValidatorUser.Struct(body)

	if err != nil {
		validationErrors, ok := err.(validator.ValidationErrors)
		if !ok {
			return fiber.ErrInternalServerError
		}

		for _, validationErr := range validationErrors {
			el := models.IError{
				Field: validationErr.Field(),
				Tag:   validationErr.Tag(),
			}

			errors = append(errors, &el)
		}

		return c.Status(fiber.StatusBadRequest).JSON(errors)
	}

	return c.Next()
}
