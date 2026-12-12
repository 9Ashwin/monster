// Copyright 2022 Innkeeper Belm(孔令飞) <nosbelm@qq.com>. All rights reserved.
// Use of this source code is governed by a MIT style
// license that can be found in the LICENSE file. The original repo for
// this file is https://github.com/marmotedu/miniblog.

package v1

// CreateUserRequest is the body of `POST /v1/user`.
type CreateUserRequest struct {
	Username string `json:"username" valid:"alphanum,required,stringlength(1|255)"`
	Password string `json:"password" valid:"required,stringlength(6|18)"`
	Nickname string `json:"nickname" valid:"required,stringlength(1|255)"`
	Email    string `json:"email" valid:"required,email"`
	Phone    string `json:"phone" valid:"required,stringlength(11|11)"`
}

type CreateUserResponse struct {
	UserID int64 `json:"userId"`
}

// LoginRequest is the body of `POST /login`.
type LoginRequest struct {
	Username string `json:"username" valid:"alphanum,required,stringlength(1|255)"`
	Password string `json:"password" valid:"required,stringlength(6|18)"`
}

// LoginResponse is returned by `POST /login`.
type LoginResponse struct {
	Token string `json:"token"`
}

type GetUserRequest struct {
	Token    string `json:"token"`
	Username string `json:"username"`
}

type DeleteUserRequest struct {
	Username string `json:"username"`
}

// ChangePasswordRequest is the body of `PUT /v1/user/{name}/change-password`.
type ChangePasswordRequest struct {

	// OldPassword is the current password.
	OldPassword string `json:"oldPassword" valid:"required,stringlength(6|18)"`

	// NewPassword replaces the current password.
	NewPassword string `json:"newPassword" valid:"required,stringlength(6|18)"`
}

// GetUserResponse is returned by `GET /v1/user/{name}`.
type GetUserResponse UserInfo

// UserInfo is the public view of a user.
type UserInfo struct {
	Username  string `json:"username"`
	Nickname  string `json:"nickname"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	PostCount int64  `json:"postCount"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type ListUserRequest struct {
	Offset int64 `form:"offset"`
	Limit  int64 `form:"limit"`
}

// ListUserResponse is returned by `GET /v1/user`.
type ListUserResponse struct {
	TotalCount int64       `json:"totalCount"`
	Users      []*UserInfo `json:"users"`
}

// UpdateUserRequest is the body of `PUT /v1/user/{name}`.
type UpdateUserRequest struct {
	// Pointer fields are optional; nil leaves the value unchanged.

	Username string  `json:"username" valid:"stringlength(1|255)"`
	Nickname *string `json:"nickname" valid:"stringlength(1|255)"`
	Email    *string `json:"email" valid:"email"`
	Phone    *string `json:"phone" valid:"stringlength(11|11)"`
}
