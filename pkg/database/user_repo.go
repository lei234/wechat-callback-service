package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"wechat-callback-service/model"
)

// UserRepository 用户数据访问层
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository 创建用户仓库
func NewUserRepository() *UserRepository {
	return &UserRepository{db: DB}
}

// Create 创建用户
func (r *UserRepository) Create(user *model.User) error {
	query := `
		INSERT INTO users (userid, name, department, position, mobile, gender, email, avatar, status, enable, isleader)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`
	_, err := r.db.Exec(query,
		user.UserID, user.Name, user.Department, user.Position,
		user.Mobile, user.Gender, user.Email, user.Avatar,
		user.Status, user.Enable, user.IsLeader,
	)
	return err
}

// Update 更新用户
func (r *UserRepository) Update(user *model.User) error {
	query := `
		UPDATE users
		SET name = ?, department = ?, position = ?, mobile = ?, gender = ?, email = ?, avatar = ?, status = ?, enable = ?, isleader = ?
		WHERE userid = ?
	`
	_, err := r.db.Exec(query,
		user.Name, user.Department, user.Position,
		user.Mobile, user.Gender, user.Email, user.Avatar,
		user.Status, user.Enable, user.IsLeader,
		user.UserID,
	)
	return err
}

// Delete 删除用户
func (r *UserRepository) Delete(userID string) error {
	query := `DELETE FROM users WHERE userid = ?`
	_, err := r.db.Exec(query, userID)
	return err
}

// GetByID 根据userid获取用户
func (r *UserRepository) GetByID(userID string) (*model.User, error) {
	query := `
		SELECT id, userid, name, department, position, mobile, gender, email, avatar,
		       status, enable, isleader, created_at, updated_at
		FROM users WHERE userid = ?
	`
	user := &model.User{}
	err := r.db.QueryRow(query, userID).Scan(
		&user.ID, &user.UserID, &user.Name, &user.Department, &user.Position,
		&user.Mobile, &user.Gender, &user.Email, &user.Avatar,
		&user.Status, &user.Enable, &user.IsLeader, &user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return user, err
}

// RecordHistory 记录用户变更历史
func (r *UserRepository) RecordHistory(history *model.UserHistory) error {
	query := `
		INSERT INTO user_history (userid, action, old_data, new_data)
		VALUES (?, ?, ?, ?)
	`
	_, err := r.db.Exec(query,
		history.UserID, history.Action,
		history.OldData, history.NewData,
	)
	return err
}

// RecordCreateHistory 记录用户新增历史
func (r *UserRepository) RecordCreateHistory(user *model.User) error {
	newData, _ := json.Marshal(user)
	history := &model.UserHistory{
		UserID:     user.UserID,
		Action:     "create",
		ChangeTime: time.Now(),
		NewData:    model.JSON(newData),
	}
	return r.RecordHistory(history)
}

// RecordUpdateHistory 记录用户修改历史
func (r *UserRepository) RecordUpdateHistory(oldUser, newUser *model.User) error {
	oldData, _ := json.Marshal(oldUser)
	newData, _ := json.Marshal(newUser)
	history := &model.UserHistory{
		UserID:     newUser.UserID,
		Action:     "update",
		ChangeTime: time.Now(),
		OldData:    model.JSON(oldData),
		NewData:    model.JSON(newData),
	}
	return r.RecordHistory(history)
}

// RecordDeleteHistory 记录用户删除历史
func (r *UserRepository) RecordDeleteHistory(user *model.User) error {
	oldData, _ := json.Marshal(user)
	history := &model.UserHistory{
		UserID:     user.UserID,
		Action:     "delete",
		ChangeTime: time.Now(),
		OldData:    model.JSON(oldData),
	}
	return r.RecordHistory(history)
}

// CreateWithHistory 创建用户并记录历史
func (r *UserRepository) CreateWithHistory(user *model.User) error {
	// 检查用户是否已存在
	existing, err := r.GetByID(user.UserID)
	if err != nil {
		return fmt.Errorf("failed to check existing user: %w", err)
	}
	if existing != nil {
		return fmt.Errorf("user already exists: %s", user.UserID)
	}

	// 创建用户
	if err := r.Create(user); err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	// 记录历史
	if err := r.RecordCreateHistory(user); err != nil {
		// 历史记录失败不影响主流程
		return fmt.Errorf("user created but history recording failed: %w", err)
	}

	return nil
}

// UpdateWithHistory 更新用户并记录历史
func (r *UserRepository) UpdateWithHistory(user *model.User) error {
	// 获取旧数据
	oldUser, err := r.GetByID(user.UserID)
	if err != nil {
		return fmt.Errorf("failed to get existing user: %w", err)
	}

	if oldUser == nil {
		// 用户不存在，记录警告并创建新用户
		if err := r.Create(user); err != nil {
			return fmt.Errorf("failed to create new user: %w", err)
		}
		if err := r.RecordCreateHistory(user); err != nil {
			return fmt.Errorf("user created but history recording failed: %w", err)
		}
		return nil
	}

	// 更新用户
	if err := r.Update(user); err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	// 记录历史
	if err := r.RecordUpdateHistory(oldUser, user); err != nil {
		return fmt.Errorf("user updated but history recording failed: %w", err)
	}

	return nil
}

// DeleteWithHistory 删除用户并记录历史
func (r *UserRepository) DeleteWithHistory(userID string) error {
	// 获取旧数据
	oldUser, err := r.GetByID(userID)
	if err != nil {
		return fmt.Errorf("failed to get existing user: %w", err)
	}

	if oldUser == nil {
		// 用户不存在，记录警告
		return fmt.Errorf("user not found: %s", userID)
	}

	// 删除用户
	if err := r.Delete(userID); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	// 记录历史
	if err := r.RecordDeleteHistory(oldUser); err != nil {
		return fmt.Errorf("user deleted but history recording failed: %w", err)
	}

	return nil
}

// UpdateDepartments 更新用户的部门信息
func (r *UserRepository) UpdateDepartments(userID, department string) error {
	query := `UPDATE users SET department = ? WHERE userid = ?`
	_, err := r.db.Exec(query, department, userID)
	return err
}
