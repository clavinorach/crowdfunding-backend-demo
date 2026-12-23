package helper

import (
	"errors"
	"github.com/go-playground/validator/v10"
)

type Response struct {
	Meta Meta        `json:"meta"`
	Data interface{} `json:"data"`
}
type Meta struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
	Status  string `json:"status"`
}

func APIresponse(message string, code int, status string, data interface{}) Response {
	return Response{Meta: Meta{Message: message, Code: code, Status: status}, Data: data}
}
func FormatValidationError(err error) []string {
	var validation validator.ValidationErrors
	if !errors.As(err, &validation) {
		return []string{"Invalid request body"}
	}
	result := make([]string, 0, len(validation))
	for _, entry := range validation {
		result = append(result, entry.Field()+": "+entry.Tag())
	}
	return result
}
