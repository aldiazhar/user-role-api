package repositories

import (
	"gorm.io/gorm"
)

type PermissionRepository struct {
	DB *gorm.DB
}

func NewPermissionRepository(db *gorm.DB) *PermissionRepository {
	return &PermissionRepository{DB: db}
}

func (r *PermissionRepository) CheckUserPermission(userID uint, permission string) (bool, error) {
	var count int64

	err := r.DB.
		Table("users").
		Select("permissions.id").
		Joins("JOIN user_roles ON users.id = user_roles.user_id").
		Joins("JOIN roles ON user_roles.role_id = roles.id").
		Joins("JOIN role_permissions ON roles.id = role_permissions.role_id").
		Joins("JOIN permissions ON role_permissions.permission_id = permissions.id").
		Where("users.id = ? AND permissions.name = ?", userID, permission).
		Count(&count).Error

	if err != nil {
		return false, err
	}

	return count > 0, nil
}
