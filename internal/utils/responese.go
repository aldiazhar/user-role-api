package utils

import (
	"github.com/gin-gonic/gin"
)

// Response represents a standard API response structure
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

// ResponseError represents a structured error response
type ResponseError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"` // Optional, additional error context
}

// ResponseSuccess represents a structured success response
type ResponseSuccess struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"` // Data is optional for success
}

// RespondWithJSON sends a generic JSON response
func RespondWithJSON(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, data)
}

// RespondWithSuccess sends a success response with a message and data
func RespondWithSuccess(c *gin.Context, statusCode int, message string, data interface{}) {
	response := Response{
		Success: true,
		Message: message,
		Data:    data,
	}
	RespondWithJSON(c, statusCode, response)
}

// RespondWithError sends an error response with an error message
func RespondWithError(c *gin.Context, statusCode int, errorMsg string) {
	response := Response{
		Success: false,
		Error:   errorMsg,
	}
	RespondWithJSON(c, statusCode, response)
}

// RespondWithDetailedError sends a structured error response with more details
func RespondWithDetailedError(c *gin.Context, statusCode int, error ResponseError) {
	// Create a generic error response, embedding the ResponseError
	response := Response{
		Success: false,
		Error:   error.Message,
	}

	// Optionally, include error details for debugging purposes
	if error.Details != "" {
		c.Header("X-Error-Details", error.Details) // Optional header to pass additional details
	}

	// Send the error response
	RespondWithJSON(c, statusCode, response)
}

// RespondWithSuccessDetails sends a success response with a status code, message, and optional data
func RespondWithSuccessDetails(c *gin.Context, statusCode int, success ResponseSuccess) {
	// Create the success response
	response := Response{
		Success: true,
		Message: success.Message,
		Data:    success.Data,
	}

	// Send the response
	RespondWithJSON(c, statusCode, response)
}
