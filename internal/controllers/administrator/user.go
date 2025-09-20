package administrator

import (
	"net/http"
	"user-management/internal/services/administrator"
	"user-management/internal/utils"

	"github.com/gin-gonic/gin"
)

// GetUsers retrieves all users from the database
func GetUsers(c *gin.Context) {
	users, err := administrator.GetAllUsers()
	if err != nil {
		// Create a detailed error response
		utils.RespondWithError(c, http.StatusInternalServerError, "Error retrieving users")
		return
	}

	// Send the success response with the retrieved users
	utils.RespondWithSuccess(c, http.StatusOK, "Users retrieved successfully", users)
}

// GetUserByID retrieves a user by ID
func GetUserByID(c *gin.Context) {
	id := c.Param("id")
	user, err := administrator.GetUserByID(id)
	if err != nil {
		// Create a detailed error response
		utils.RespondWithError(c, http.StatusNotFound, "User not found")
		return
	}

	// Send the success response with the retrieved user
	utils.RespondWithSuccess(c, http.StatusOK, "User retrieved successfully", user)
}

// CreateUser creates a new user
func CreateUser(c *gin.Context) {
	var userRequest administrator.CreateUserRequest
	if err := c.ShouldBindJSON(&userRequest); err != nil {
		// Create a detailed error response for invalid input
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid input")
		return
	}

	user, err := administrator.CreateUser(userRequest)
	if err != nil {
		// Create a detailed error response
		utils.RespondWithError(c, http.StatusInternalServerError, "Error creating user")
		return
	}

	// Send success response after user is created
	utils.RespondWithSuccess(c, http.StatusCreated, "User created successfully", user)
}

// UpdateUser updates a user by ID
func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	var userRequest administrator.UpdateUserRequest
	if err := c.ShouldBindJSON(&userRequest); err != nil {
		// Create a detailed error response for invalid input
		utils.RespondWithError(c, http.StatusBadRequest, "Invalid input")
		return
	}

	user, err := administrator.UpdateUser(id, userRequest)
	if err != nil {
		// Create a detailed error response
		utils.RespondWithError(c, http.StatusInternalServerError, "Error updating user")
		return
	}

	// Send success response after user is updated
	utils.RespondWithSuccess(c, http.StatusOK, "User updated successfully", user)
}

// DeleteUser deletes a user by ID
func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	err := administrator.DeleteUser(id)
	if err != nil {
		// Create a detailed error response
		utils.RespondWithError(c, http.StatusInternalServerError, "Error deleting user")
		return
	}

	// Send success response after user is deleted
	utils.RespondWithSuccess(c, http.StatusOK, "User deleted successfully", nil)
}
