package utils

import (
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userID uint) (string, error) {
	secret := os.Getenv("JWT_SECRET")

	// Create claims (payload data) // Claims = data stored inside the token
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(([]byte(secret)))
}

// Dry Run:
/*
userID := 5 and secret := "mysecret123"

Step1) create claims : jwt.MapClass it will become
{
  "user_id": 5,
  "exp": 1712345678
}
STEP 2: Create Token Object
token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
It build header and payload It builds:

Header:
{
  "alg": "HS256",
  "typ": "JWT"
}
Payload:
{
  "user_id": 5,
  "exp": 1712345678
}

STEP 3: Encode Header & Payload

Internally, JWT converts them to Base64
Header → Base64:
eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9
Payload → Base64:
eyJ1c2VyX2lkIjo1LCJleHAiOjE3MTIzNDU2Nzh9

STEP 4: Create Signature (MOST IMPORTANT 🔐)
token.SignedString([]byte(secret))

👉 This does:

HMACSHA256(
  base64(header) + "." + base64(payload),
  secret
)
Example:
HMACSHA256(
  "header.payload",
  "mysecret123"
)

👉 Produces:

abc123signaturexyz

🧩 STEP 5: Final JWT Token

All 3 parts combined:

header.payload.signature

👉 Final token:

eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.
eyJ1c2VyX2lkIjo1LCJleHAiOjE3MTIzNDU2Nzh9.
abc123signaturexyz
*/