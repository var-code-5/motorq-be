package controllers

// import (
// 	"encoding/json"
// 	"net/http"
// 	"os"
// 	"strings"
// 	"time"

// 	"github.com/golang-jwt/jwt/v5"
// 	log "github.com/sirupsen/logrus"
// 	"github.com/var-code-5/motorq-be/internal/cache"
// 	"golang.org/x/crypto/bcrypt"
// )

// type Token struct {
// 	Username string `json:"username"`
// 	Role     string `json:role`
// 	Exp      int64  `json:"exp"`
// 	Iat      int64  `json:"iat"`
// 	Iss      string `json:"iss"`
// }

// type LoginBody struct {
// 	Username string `json:"username"`,
// 	Password string `json:"password"`,
// 	Role 	 string  `json:role`,
// }

// func HashPassword(password string) (string, error) {
// 	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
// 	return string(bytes), err
// }

// func VerifyPassword(password, hash string) bool {
// 	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
// 	return err == nil
// }

// func CreateAccessToken(username string, role string) (string, error) {
// 	var secretKey = os.Getenv("JWT_ACCESS_SECRET")
// 	if secretKey == "" {
// 		log.Error("JWT_ACCESS_SECRET environment variable is not set")
// 		return "", nil
// 	}
// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
// 		jwt.MapClaims{
// 			"username": username,
// 			"role":     role,
// 			"exp":      time.Now().Add(time.Minute * 5).Unix(), // Token valid for 5 minutes
// 			"iat":      time.Now().Unix(),                      // Issued at time
// 			"iss":      "devboard-backend",                     // Issuer
// 		})

// 	tokenString, err := token.SignedString([]byte(secretKey))
// 	if err != nil {
// 		log.Error("Error signing access token:", err)
// 		return "", err
// 	}

// 	return tokenString, nil
// }

// func CreateRefreshToken(username string, role string) (string, error) {
// 	var secretKey = os.Getenv("JWT_REFRESH_SECRET")
// 	if secretKey == "" {
// 		log.Error("JWT_REFRESH_SECRET environment variable is not set")
// 		return "", nil
// 	}
// 	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
// 		jwt.MapClaims{
// 			"username": username,
// 			"role":     role,
// 			"exp":      time.Now().Add(time.Hour * 24 * 30).Unix(), // Token valid for 30 days
// 			"iat":      time.Now().Unix(),                          // Issued at time
// 			"iss":      "devboard-backend",                         // Issuer
// 		})

// 	tokenString, err := token.SignedString([]byte(secretKey))
// 	if err != nil {
// 		log.Error("Error signing refresh token:", err)
// 		return "", err
// 	}

// 	return tokenString, nil
// }

// func VerifyAccessToken(tokenString string) (Token, error) {
// 	var secretKey = os.Getenv("JWT_ACCESS_SECRET")
// 	if secretKey == "" {
// 		log.Error("JWT_ACCESS_SECRET environment variable is not set")
// 		return Token{}, nil
// 	}

// 	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
// 		return []byte(secretKey), nil
// 	})
// 	if err != nil {
// 		log.Error("Error parsing access token:", err)
// 		return Token{}, err
// 	}

// 	claims, ok := token.Claims.(jwt.MapClaims)

// 	if !ok || !token.Valid {
// 		log.Error("Invalid access token")
// 		return Token{}, err
// 	}

// 	return Token{
// 		Username: claims["username"].(string),
// 		Role:     claims["role"].(string),
// 		Exp:      int64(claims["exp"].(float64)),
// 		Iat:      int64(claims["iat"].(float64)),
// 		Iss:      claims["iss"].(string),
// 	}, nil
// }

// func VerifyRefreshToken(tokenString string) (Token, error) {
// 	var secretKey = os.Getenv("JWT_REFRESH_SECRET")
// 	if secretKey == "" {
// 		log.Error("JWT_REFRESH_SECRET environment variable is not set")
// 		return Token{}, nil
// 	}

// 	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
// 		return []byte(secretKey), nil
// 	})
// 	if err != nil {
// 		log.Error("Error parsing refresh token:", err)
// 		return Token{}, err
// 	}

// 	claims, ok := token.Claims.(jwt.MapClaims)
// 	if !ok || !token.Valid {
// 		log.Error("Invalid refresh token")
// 		return Token{}, err
// 	}

// 	return Token{
// 		Username: claims["username"].(string),
// 		Role:     claims["role"].(string),
// 		Exp:      int64(claims["exp"].(float64)),
// 		Iat:      int64(claims["iat"].(float64)),
// 		Iss:      claims["iss"].(string),
// 	}, nil
// }

// func RefreshAccessToken(w http.ResponseWriter, r *http.Request) {
// 	refreshToken := r.Header.Get("Authorization")
// 	if refreshToken == "" {
// 		JsonErrorResponse(w, http.StatusUnauthorized, "Refresh token is required")
// 		log.Warn("Refresh token is missing in the request header")
// 		return
// 	}

// 	token, err := VerifyRefreshToken(strings.Split(refreshToken, " ")[1])
// 	if err != nil {
// 		JsonErrorResponse(w, http.StatusUnauthorized, "Invalid refresh token")
// 		log.Error("Error verifying refresh token:", err)
// 		return
// 	}

// 	if token.Username == "" {
// 		JsonErrorResponse(w, http.StatusUnauthorized, "Invalid refresh token - username not found")
// 		log.Warn("Invalid refresh token - username not found")
// 		return
// 	}

// 	tokens, err := cache.GetTokens(token.Username)
// 	if err != nil {
// 		JsonErrorResponse(w, http.StatusInternalServerError, "Failed to fetch tokens")
// 		log.Error("Error getting tokens from cache:", err)
// 		return
// 	}

// 	if tokens.RefreshToken != strings.Split(refreshToken, " ")[1] {
// 		JsonErrorResponse(w, http.StatusUnauthorized, "Invalid refresh token")
// 		log.Warn("Invalid refresh token")
// 		return
// 	}

// 	newAccessToken, err := CreateAccessToken(token.Username)
// 	if err != nil {
// 		JsonErrorResponse(w, http.StatusInternalServerError, "Failed to create new access token")
// 		log.Error("Error creating new access token:", err)
// 		return
// 	}

// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusOK)
// 	json.NewEncoder(w).Encode(map[string]string{
// 		"message":      "Access token refreshed successfully",
// 		"access_token": newAccessToken,
// 	})
// 	log.Info("Access token refreshed successfully for user:", token.Username)
// }

// func Login(w http.ResponseWriter, r *http.Request) {
// 	var loginBody LoginBody
// 	if err := json.NewDecoder(r.Body).Decode(&loginBody); err != nil {
// 		JsonErrorResponse(w, http.StatusBadRequest, "Invalid request body")
// 		return
// 	}
// }

// func Logout(w http.ResponseWriter, r *http.Request) {
// 	username := r.Context().Value("userName").(string)
// 	log.Debug("Logging out user:", username)
// 	err := cache.Logout(username)
// 	if err != nil {
// 		JsonErrorResponse(w, http.StatusInternalServerError, "Failed to logout user")
// 		log.Error("Error logging out user:", err)
// 		return
// 	}
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusOK)
// 	json.NewEncoder(w).Encode(map[string]string{
// 		"message": "User logged out successfully",
// 	})
// 	log.Info("User logged out successfully:", username)
// }
