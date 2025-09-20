package services

import (
	"user-management/internal/repositories"
)

type PermissionService struct {
	PermissionRepo *repositories.PermissionRepository
}

func NewPermissionService(permissionRepo *repositories.PermissionRepository) *PermissionService {
	return &PermissionService{PermissionRepo: permissionRepo}
}

func (s *PermissionService) UserHasPermission(userID uint, permission string) (bool, error) {
	return s.PermissionRepo.CheckUserPermission(userID, permission)
}
