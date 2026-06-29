package response

import "github.com/gofiber/fiber/v2"

type body struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// Success mengirim response berhasil dengan data opsional.
func Success(c *fiber.Ctx, statusCode int, message string, data interface{}) error {
	return c.Status(statusCode).JSON(body{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error mengirim response gagal dengan detail error opsional.
func Error(c *fiber.Ctx, statusCode int, message string, errors interface{}) error {
	return c.Status(statusCode).JSON(body{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}

// Paginated mengirim response berhasil dengan data array dan metadata pagination.
func Paginated(c *fiber.Ctx, message string, data interface{}, meta interface{}) error {
	return c.Status(fiber.StatusOK).JSON(body{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    meta,
	})
}
