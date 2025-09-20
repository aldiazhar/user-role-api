package administrator

import (
	"user-management/internal/models"
	"user-management/internal/repositories/administrator"
)

// CreateUserRequest is the input data required to create a user
type CreateUserRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// UpdateUserRequest is the input data required to update a user
type UpdateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// GetAllUsers retrieves all users from the database
func GetAllUsers() ([]models.User, error) {
	var users []models.User
	err := administrator.GetAllUsers(&users)
	if err != nil {
		return nil, err
	}
	return users, nil
}

// GetUserByID retrieves a user by ID
func GetUserByID(id string) (models.User, error) {
	var user models.User
	err := administrator.GetUserByID(id, &user)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

// CreateUser creates a new user
func CreateUser(request CreateUserRequest) (models.User, error) {
	user := models.User{
		Name:     request.Name,
		Email:    request.Email,
		Password: request.Password, // You should hash the password before saving it
	}
	err := administrator.CreateUser(&user)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

// UpdateUser updates a user's data by ID
func UpdateUser(id string, request UpdateUserRequest) (models.User, error) {
	user := models.User{
		Name:  request.Name,
		Email: request.Email,
	}
	err := administrator.UpdateUser(id, &user)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

// DeleteUser deletes a user by ID
func DeleteUser(id string) error {
	err := administrator.DeleteUser(id)
	if err != nil {
		return err
	}
	return nil
}
