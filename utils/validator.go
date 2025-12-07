package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func Validator(err error) gin.H {
	errors := make(map[string]string)
	if validationError, ok := err.(validator.ValidationErrors); ok {
		for _, v := range validationError {
			switch v.Tag() {
			case "gt":
				errors[v.Field()] = v.Field() + " phải lớn hơn " + v.Param()
			case "required":
				errors[v.Field()] = v.Field() + " không được phép bỏ trống!"
			case "oneof":
				errors[v.Field()] = v.Field() + " chỉ được phép là 1 trong những giá trị " + v.Param()
			case "uuid":
				errors[v.Field()] = v.Field() + " không hợp lệ"
			default:
				errors[v.Field()] = v.Error()
			}
		}
		return gin.H{"errors": errors}
	}

	return gin.H{"message": "Yêu cầu không hợp lệ " + err.Error()}
}
