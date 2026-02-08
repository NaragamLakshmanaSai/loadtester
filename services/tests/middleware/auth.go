package middleware

import (
	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
}

// authenticate secret key passed under x-api-key header
func (middleware *AuthMiddleware) Authenticate(context *gin.Context) {
	// token := context.Request.Header.Get("x-api-key")

	// if token == "" {
	// 	context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "Not Authorized"})
	// 	return
	// }

	// here goes the user authentication logic db calls and validation

	context.Next()
}
