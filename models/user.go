package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type User struct {
	model.Model

	ID              string                                      `json:"id" db:",uuid"`
	Name            string                                      `json:"name"`
	Email           string                                      `json:"email"`
	EmailVerifiedAt *time.Time                                  `json:"email_verified_at"`
	Password        string                                      `json:"-"`
	IsAdmin         bool                                        `json:"is_admin" db:",default"`
	TwoFactor       *crypt.Encrypted[auth.TwoFactorCredentials] `json:"-"`
	RememberToken   *string                                     `json:"-"`
	CreatedAt       time.Time                                   `json:"created_at"`
	UpdatedAt       time.Time                                   `json:"updated_at"`

	Games []Game `json:"games,omitzero" model:"has_many"`
}

var _ auth.Authenticatable = User{}
var _ auth.MustVerifyEmail = User{}
var _ auth.TwoFactorAuthenticatable = User{}
var _ mail.Recipient = User{}

func (u User) AuthIdentifier() string {
	if u.ID != "" {
		return u.ID
	}

	return strconv.FormatInt(0, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}

func (u User) TwoFactorAccount() string {
	return u.Email
}

func (u User) TwoFactorCredentials() *auth.TwoFactorCredentials {
	if u.TwoFactor == nil {
		return nil
	}

	return &u.TwoFactor.Value
}

func (u User) MailAddress() mail.Address {
	return mail.Addr(u.Email, u.Name)
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
