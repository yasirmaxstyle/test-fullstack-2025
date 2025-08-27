package models

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
)

type User struct {
	Realname string
	Email    string
	Password string
}

type UserService struct {
	redis *redis.Client
}

func NewUserService(r *redis.Client) *UserService {
	return &UserService{redis: r}
}

func (s *UserService) Register(u *User) error {
	key := userKey(u.Realname)
	exists, err := s.redis.Exists(context.Background()).Result()
	if err != nil {
		return fiber.ErrInternalServerError
	}
	if exists > 0 {
		return fiber.ErrConflict
	}

	hash := mySHA1(u.Password)
	_, err = s.redis.HSet(context.Background(), key, map[string]interface{}{
		"realname": u.Realname,
		"email":    u.Email,
		"password": string(hash),
	}).Result()
	if err != nil {
		return fiber.ErrInternalServerError
	}

	return nil

}

func (s *UserService) Login(u *User) error {
	key := userKey(u.Realname)
	vals, err := s.redis.HGetAll(context.Background(), key).Result()
	if err != nil {
		return fiber.ErrInternalServerError
	}
	if len(vals) == 0 {
		return fiber.ErrUnauthorized
	}

	hash := mySHA1(u.Password)
	if u.Password != hash {
		return fiber.ErrUnauthorized

	}

	return nil
}

func userKey(username string) string {
	return fmt.Sprintf("login_%s", username)
}

func mySHA1(s string) string {
	h := sha1.New()
	h.Write([]byte(s))
	return hex.EncodeToString(h.Sum(nil))
}
