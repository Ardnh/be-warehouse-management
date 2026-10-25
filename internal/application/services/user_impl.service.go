package services

import (
	"context"

	"github.com/Ardnh/be-warehouse-management/internal/application/dto"
	"github.com/Ardnh/be-warehouse-management/internal/domain/entity"
	"github.com/Ardnh/be-warehouse-management/internal/domain/repositories"
	"github.com/Ardnh/be-warehouse-management/internal/domain/services"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

type UserServiceImpl struct {
	UserRepository           repositories.UserRepository
	UserAssignmentRepository repositories.UserAssignmentRepository
	tx                       repositories.TxManager
	log                      *logrus.Logger
}

func NewUserService(userRepository repositories.UserRepository, userAssignmentRepository repositories.UserAssignmentRepository, log *logrus.Logger, tx repositories.TxManager) services.UserService {
	return &UserServiceImpl{
		UserRepository:           userRepository,
		UserAssignmentRepository: userAssignmentRepository,
		tx:                       tx,
		log:                      log,
	}
}

func (s *UserServiceImpl) FindAll(ctx context.Context, filterDto dto.FilterDTO) ([]dto.User, int64, error) {
	filter := repositories.Filter{
		Search:   filterDto.Search,
		Page:     filterDto.Page,
		PageSize: filterDto.Size,
		SortBy:   filterDto.SortBy,
		SortDir:  filterDto.SortDir,
	}
	users, count, err := s.UserRepository.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	userDtos := dto.ToUserResponses(users)
	return userDtos, count, nil
}

func (s *UserServiceImpl) FindByEmail(ctx context.Context, email string) (*dto.User, error) {
	user, err := s.UserRepository.FindByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	userDto := dto.ToUserResponse(user)
	return &userDto, nil
}

func (s *UserServiceImpl) FindByID(ctx context.Context, userID uuid.UUID) (*dto.User, error) {
	user, err := s.UserRepository.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	userDto := dto.ToUserResponse(user)
	return &userDto, nil
}

func (s *UserServiceImpl) FindProfileByID(ctx context.Context, userID uuid.UUID) (*dto.User, error) {
	user, permission, err := s.UserRepository.FindProfileByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	userDto := dto.ToUserProfileResponse(user, permission)
	return &userDto, nil
}

func (s *UserServiceImpl) Create(ctx context.Context, user dto.CreateUserRequest) error {

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		s.log.WithField("email", user.Email).Error("failed to hash password")
		return fiber.ErrInternalServerError
	}

	return s.tx.Do(ctx, func(ctx context.Context) error {

		userEntity := entity.User{
			ID:           uuid.New(),
			Username:     user.Username,
			Email:        user.Email,
			PasswordHash: string(hashedPassword),
			FullName:     user.FullName,
			Status:       user.Status,
		}
		err := s.UserRepository.Create(ctx, userEntity)
		if err != nil {
			return err
		}

		roleIDs := user.RoleIDs
		if user.RoleID != uuid.Nil {
			roleIDs = []uuid.UUID{user.RoleID}
		}
		return s.UserAssignmentRepository.AssignRoles(ctx, userEntity.ID, user.LocationID, roleIDs)
	})
}

func (s *UserServiceImpl) Update(ctx context.Context, id uuid.UUID, user dto.UpdateUserRequest) error {
	return s.tx.Do(ctx, func(txCtx context.Context) error {
		userEntity, err := s.UserRepository.FindByID(txCtx, id)
		if err != nil {
			return err
		}

		if user.Username != nil {
			userEntity.Username = *user.Username
		}
		if user.Email != nil {
			userEntity.Email = *user.Email
		}
		if user.FullName != nil {
			userEntity.FullName = *user.FullName
		}
		if user.Status != nil {
			userEntity.Status = *user.Status
		}

		assignmentChanged := user.LocationID != nil || user.RoleIDs != nil
		if assignmentChanged {
			assignments, findErr := s.UserAssignmentRepository.FindByUserID(txCtx, id)
			if findErr != nil {
				return findErr
			}

			locationID := uuid.Nil
			roleIDs := make([]uuid.UUID, 0, len(assignments))
			for _, assignment := range assignments {
				if locationID == uuid.Nil {
					locationID = assignment.LocationID
				}
				roleIDs = append(roleIDs, assignment.RoleID)
			}

			if user.LocationID != nil {
				locationID = *user.LocationID
			}
			if user.RoleIDs != nil {
				roleIDs = user.RoleIDs
			}
			if locationID == uuid.Nil && len(roleIDs) > 0 {
				return fiber.NewError(fiber.StatusBadRequest, "location_id is required when assigning roles")
			}

			if err := s.UserAssignmentRepository.DeleteByUserID(txCtx, id); err != nil {
				return err
			}
			if len(roleIDs) > 0 {
				if err := s.UserAssignmentRepository.AssignRoles(txCtx, id, locationID, roleIDs); err != nil {
					return err
				}
			}
		}

		return s.UserRepository.Update(txCtx, *userEntity)
	})
}

func (s *UserServiceImpl) Delete(ctx context.Context, userID uuid.UUID) error {
	err := s.UserRepository.Delete(ctx, userID)
	if err != nil {
		return err
	}
	return nil
}
