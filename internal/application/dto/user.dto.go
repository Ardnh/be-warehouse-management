package dto

import (
	"time"

	"github.com/Ardnh/be-warehouse-management/internal/domain/entity"
	"github.com/google/uuid"
)

// dto/user.go
type CreateUserRequest struct {
	Username   string      `json:"username" validate:"required,alphanum,min=3,max=50"`
	Email      string      `json:"email" validate:"required,email,max=150"`
	Password   string      `json:"password" validate:"required,min=8,max=72"`
	FullName   string      `json:"full_name" validate:"required,max=150"`
	Status     string      `json:"status" validate:"omitempty,oneof=ACTIVE INACTIVE"`
	LocationID uuid.UUID   `json:"location_id" validate:"required"`
	RoleID     uuid.UUID   `json:"role_id" validate:"required"`
	RoleIDs    []uuid.UUID `json:"role_ids,omitempty" validate:"omitempty,dive,required"`
}

type UpdateUserRequest struct {
	Username   *string     `json:"username" validate:"omitempty,alphanum,min=3,max=50"`
	Email      *string     `json:"email" validate:"omitempty,email,max=150"`
	FullName   *string     `json:"full_name" validate:"omitempty,max=150"`
	Status     *string     `json:"status" validate:"omitempty,oneof=ACTIVE INACTIVE"`
	LocationID *uuid.UUID  `json:"location_id"`
	RoleIDs    []uuid.UUID `json:"role_ids,omitempty" validate:"omitempty,dive,required"`
}

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=72,nefield=OldPassword"`
}

type LoginRequest struct {
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type AssignRolesRequest struct {
	LocationID uuid.UUID   `json:"location_id" validate:"required"`
	RoleID     uuid.UUID   `json:"role_id" validate:"required"`
	RoleIDs    []uuid.UUID `json:"role_ids,omitempty" validate:"omitempty,dive,required"`
}

type User struct {
	ID          uuid.UUID         `json:"id"`
	Username    string            `json:"username"`
	Email       string            `json:"email"`
	FullName    string            `json:"full_name"`
	Status      string            `json:"status"`
	Location    *LocationResponse `json:"location,omitempty"`
	Roles       *RoleResponse     `json:"roles,omitempty"`
	Permissions []string          `json:"permissions,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func ToUserResponse(u *entity.User) User {
	if u == nil {
		return User{}
	}

	res := User{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		FullName:  u.FullName,
		Status:    u.Status,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}

	if u.Assignments != nil {
		if u.Assignments.Location != nil {
			res.Location = ToLocationResponse(u.Assignments.Location)
		}
		if u.Assignments.Role != nil {
			res.Roles = ToRoleResponse(u.Assignments.Role)
		}
	}

	return res
}

func ToUserProfileResponse(u *entity.User, permission []*entity.RolePermission) User {
	if u == nil {
		return User{}
	}

	res := User{
		ID:          u.ID,
		Username:    u.Username,
		Email:       u.Email,
		FullName:    u.FullName,
		Status:      u.Status,
		CreatedAt:   u.CreatedAt,
		UpdatedAt:   u.UpdatedAt,
		Location:    ToLocationResponse(u.Assignments.Location),
		Roles:       ToRoleResponse(u.Assignments.Role),
		Permissions: ToFormattedRolePermissionsResponse(permission),
	}

	return res
}

func ToUserResponses(users []*entity.User) []User {
	res := make([]User, 0, len(users))
	for _, u := range users {
		res = append(res, ToUserResponse(u))
	}
	return res
}
