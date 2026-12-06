package handlers

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/ziadhanii/realworld-go-vue/backend/api/config"
	"github.com/ziadhanii/realworld-go-vue/backend/api/database"
	"github.com/ziadhanii/realworld-go-vue/backend/api/models"
	"github.com/ziadhanii/realworld-go-vue/backend/api/utils"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

const usersCollection = "users"

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	cfg *config.Config
}

// NewAuthHandler creates a new AuthHandler with the application config.
func NewAuthHandler(cfg *config.Config) *AuthHandler {
	return &AuthHandler{cfg: cfg}
}

// SignUp registers a new user account and returns a JWT token.
// @Summary Sign up
// @Description Register a new user and return user info with JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param body body models.AddUser true "User registration payload"
// @Success 201 {object} map[string]any
// @Failure 400 {object} map[string]any
// @Failure 409 {object} map[string]string
// @Router /api/auth/signup [post]
func (h *AuthHandler) SignUp(c fiber.Ctx) error {
	body, ok := c.Locals("validatedUser").(models.AddUser)
	if !ok {
		if err := c.Bind().Body(&body); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}
	}

	email := strings.TrimSpace(strings.ToLower(body.Email))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := database.DB.Collection(usersCollection)

	var existing models.UserModel
	err := collection.FindOne(ctx, bson.M{"email": email}).Decode(&existing)
	if err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{
			"error": "Email is already registered",
		})
	}
	if !errors.Is(err, mongo.ErrNoDocuments) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Database error",
		})
	}

	hashedPassword, err := utils.HashPassword(body.Password)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to hash password",
		})
	}

	fullName := strings.TrimSpace(strings.TrimSpace(body.FirstName) + " " + strings.TrimSpace(body.LastName))

	newUser := models.UserModel{
		ID:        primitive.NewObjectID(),
		Name:      fullName,
		Email:     email,
		Password:  hashedPassword,
		Followers: []string{},
		Following: []string{},
	}

	if _, err := collection.InsertOne(ctx, newUser); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create user",
		})
	}

	token, err := utils.GenerateToken(newUser.ID.Hex(), newUser.Email, h.cfg.JWTSecret, h.cfg.JWTIssuer, h.cfg.JWTAudience, h.cfg.JWTExpiryHours)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate token",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user":  newUser.ToResponse(),
		"token": token,
	})
}

// SignIn authenticates a user by email and password and returns a JWT token.
// @Summary Sign in
// @Description Authenticate user and return user info with JWT token
// @Tags auth
// @Accept json
// @Produce json
// @Param body body models.LoginUser true "User credentials"
// @Success 200 {object} map[string]any
// @Failure 400 {object} map[string]any
// @Failure 401 {object} map[string]string
// @Router /api/auth/signin [post]
func (h *AuthHandler) SignIn(c fiber.Ctx) error {
	input, ok := c.Locals("validatedSignIn").(models.LoginUser)
	if !ok {
		if err := c.Bind().Body(&input); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid request body",
			})
		}
	}

	email := strings.TrimSpace(strings.ToLower(input.Email))

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	collection := database.DB.Collection(usersCollection)

	var user models.UserModel
	err := collection.FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid email or password",
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Database error",
		})
	}

	if err := utils.CheckPassword(user.Password, input.Password); err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid email or password",
		})
	}

	token, err := utils.GenerateToken(user.ID.Hex(), user.Email, h.cfg.JWTSecret, h.cfg.JWTIssuer, h.cfg.JWTAudience, h.cfg.JWTExpiryHours)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to generate token",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user":  user.ToResponse(),
		"token": token,
	})
}
