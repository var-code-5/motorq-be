package cache

// import (
// 	"context"
// 	"encoding/json"
// 	"time"

// 	"github.com/redis/go-redis/v9"
// )

// var ctx = context.Background()

// type TokenData struct {
// 	AccessToken string `json:"access_token"`
// 	RefreshToken      string `json:"refresh_token"`
// }

// func SetTokens(username string, accessToken string, refreshToken string) error {
// 	client := GetClient()
// 	tokenData := TokenData{
// 		AccessToken: accessToken,
// 		RefreshToken:      refreshToken,
// 	}

// 	jsonData, err := json.Marshal(tokenData)
// 	if err != nil {
// 		return err
// 	}

// 	err = client.Set(ctx, username, jsonData, time.Hour*1).Err()
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }

// func GetTokens(username string) (*TokenData, error) {
// 	client := GetClient()
	
// 	// Get JSON data from Redis
// 	jsonData, err := client.Get(ctx, username).Result()
// 	if err != nil {
// 		if err == redis.Nil {
// 			// Fallback to database
// 			accessToken, err := models.GetAccessToken(username)
// 			if err != nil {
// 				return nil, err
// 			}
// 			refreshToken, err := models.GetRefreshToken(username)
// 			if err != nil {
// 				return nil, err
// 			}
			
// 			if accessToken == "" && refreshToken == "" {
// 				return nil, nil // No tokens found
// 			}
			
// 			tokenData := &TokenData{
// 				AccessToken: accessToken,
// 				RefreshToken:      refreshToken,
// 			}
			
// 			err = SetTokens(username, accessToken, refreshToken)
// 			if err != nil {
// 				return nil, err
// 			}
// 			return tokenData, nil
// 		}
// 		return nil, err
// 	}

// 	var tokenData TokenData
// 	err = json.Unmarshal([]byte(jsonData), &tokenData)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return &tokenData, nil
// }

// func Logout(username string) error {
// 	client := GetClient()
// 	// Remove the token from cache
// 	err := client.Del(ctx, username).Err()
// 	if err != nil {
// 		return err
// 	}
// 	return models.Logout(username)
// }