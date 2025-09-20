package administrator

import (
	"user-management/internal/models"
	"user-management/pkg/database"
)

// GetAllUsers retrieves all users from the database
func GetAllUsers(users *[]models.User) error {
	if err := database.DB.Find(users).Error; err != nil {
		return err
	}
	return nil
}

// GetUserByID retrieves a user by ID from the database
func GetUserByID(id string, user *models.User) error {
	if err := database.DB.Where("id = ?", id).First(user).Error; err != nil {
		return err
	}
	return nil
}

// CreateUser creates a new user in the database
func CreateUser(user *models.User) error {
	if err := database.DB.Create(user).Error; err != nil {
		return err
	}
	return nil
}

// UpdateUser updates a user in the database
func UpdateUser(id string, user *models.User) error {
	if err := database.DB.Where("id = ?", id).Updates(user).Error; err != nil {
		return err
	}
	return nil
}

// DeleteUser deletes a user by ID from the database
func DeleteUser(id string) error {
	if err := database.DB.Where("id = ?", id).Delete(&models.User{}).Error; err != nil {
		return err
	}
	return nil
}
