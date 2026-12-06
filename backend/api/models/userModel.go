package models

import "go.mongodb.org/mongo-driver/bson/primitive"

type UserModel struct {
	ID        primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	Name      string             `json:"name" bson:"name"`
	Email     string             `json:"email" bson:"email" validate:"required,email"`
	Password  string             `json:"password" bson:"password" validate:"required,min=5"`
	ImageUrl  string             `json:"imageUrl" bson:"imageUrl"`
	Bio       string             `json:"bio" bson:"bio"`
	Followers []string           `json:"followers" bson:"followers"`
	Following []string           `json:"following" bson:"following"`
}

// AddUser represents the payload required to register a new user.
type AddUser struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=5"`
	FirstName string `json:"firstName" validate:"required"`
	LastName  string `json:"lastName" validate:"required"`
}

// LoginUser represents the payload required to authenticate a user.
type LoginUser struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// UpdateUser represents the fields allowed when updating a user profile.
type UpdateUser struct {
	Name     string `json:"name"`
	ImageUrl string `json:"imageUrl"`
	Bio      string `json:"bio"`
}

// UserResponse is the safe public representation of a user without sensitive fields.
type UserResponse struct {
	ID        primitive.ObjectID `json:"_id"`
	Name      string             `json:"name"`
	Email     string             `json:"email"`
	ImageUrl  string             `json:"imageUrl"`
	Bio       string             `json:"bio"`
	Followers []string           `json:"followers"`
	Following []string           `json:"following"`
}

// ToResponse converts a UserModel into a UserResponse, ensuring slice fields are non-nil.
func (u UserModel) ToResponse() UserResponse {

	followers := u.Followers

	if followers == nil {
		followers = []string{}
	}

	following := u.Following

	if following == nil {
		following = []string{}
	}

	return UserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		ImageUrl:  u.ImageUrl,
		Bio:       u.Bio,
		Followers: followers,
		Following: following,
	}
}
