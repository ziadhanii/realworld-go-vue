package validation

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/ziadhanii/realworld-go-vue/backend/api/models"
)

var ValidatorUser = validator.New()

func validateBody[T any](c fiber.Ctx, localsKey string) error {
	var body T

	if err := c.Bind().Body(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			fiber.Map{"error": "Invalid request body"},
		)
	}

	if err := ValidatorUser.Struct(body); err != nil {
		validationErrors, ok := err.(validator.ValidationErrors)
		if !ok {
			return fiber.ErrInternalServerError
		}

		errors := make([]*models.IError, 0, len(validationErrors))
		for _, validationErr := range validationErrors {
			errors = append(errors, &models.IError{
				Field: validationErr.Field(),
				Tag:   validationErr.Tag(),
			})
		}

		return c.Status(fiber.StatusBadRequest).JSON(errors)
	}

	c.Locals(localsKey, body)
	return c.Next()
}

// ValidateUser validates the sign-up request body.
func ValidateUser(c fiber.Ctx) error {
	return validateBody[models.AddUser](c, "validatedUser")
}

// ValidateSignIn validates the sign-in request body.
func ValidateSignIn(c fiber.Ctx) error {
	return validateBody[models.LoginUser](c, "validatedSignIn")
}

// ValidateUpdateUser validates the update-user request body.
func ValidateUpdateUser(c fiber.Ctx) error {
	return validateBody[models.UpdateUser](c, "validatedUpdateUser")
}
