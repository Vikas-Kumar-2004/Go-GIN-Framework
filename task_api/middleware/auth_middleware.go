package middleware

import (
	"os"
	"task_api/utils"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		// Client sends request like: Authorization: <token>

		tokenString := c.GetHeader("Authorization") // Read token from header
		secret := os.Getenv("JWT_SECRET")// used to verify the token signature.

		// Splits JWT into 3 parts: ,header.payload.signature  ,Verifies signature using your secret, Decodes payload (claims)

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			return []byte(secret), nil // Converts your secret string into byte format :Required because JWT library expects []byte
		})

		if err != nil || !token.Valid {
			utils.Error(c, "Invalid Token", 401)
			c.Abort()
			return
		}

		// {"user_id": 1, "exp": 1712345678} ,, MapClaims = map[string]interface{}

		claims := token.Claims.(jwt.MapClaims) // Extract claims (payload data)

		c.Set("user_id", uint(claims["user_id"].(float64))) // Get user_id from token and Saves user_id inside request context(c.) ,Accessible in next handlers

		c.Next() // next middleware OR controller
	}
}
