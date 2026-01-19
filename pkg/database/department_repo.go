package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"wechat-callback-service/model"
)

// DepartmentRepository 部门数据访问层
type DepartmentRepository struct {
	db *sql.DB
}

// NewDepartmentRepository 创建部门仓库
func NewDepartmentRepository() *DepartmentRepository {
	return &DepartmentRepository{db: DB}
}

// Create 创建部门
func (r *DepartmentRepository) Create(dept *model.Department) error {
	query := `
		INSERT INTO departments (dept_id, name, parentid, order_val)
		VALUES (?, ?, ?, ?)
	`
	_, err := r.db.Exec(query,
		dept.DeptID, dept.Name, dept.ParentID, dept.OrderVal,
	)
	return err
}

// Update 更新部门
func (r *DepartmentRepository) Update(dept *model.Department) error {
	query := `
		UPDATE departments
		SET name = ?, parentid = ?, order_val = ?
		WHERE dept_id = ?
	`
	_, err := r.db.Exec(query,
		dept.Name, dept.ParentID, dept.OrderVal,
		dept.DeptID,
	)
	return err
}

// Delete 删除部门
func (r *DepartmentRepository) Delete(deptID string) error {
	query := `DELETE FROM departments WHERE dept_id = ?`
	_, err := r.db.Exec(query, deptID)
	return err
}

// GetByID 根据dept_id获取部门
func (r *DepartmentRepository) GetByID(deptID string) (*model.Department, error) {
	query := `
		SELECT id, dept_id, name, parentid, order_val, created_at, updated_at
		FROM departments WHERE dept_id = ?
	`
	dept := &model.Department{}
	err := r.db.QueryRow(query, deptID).Scan(
		&dept.ID, &dept.DeptID, &dept.Name, &dept.ParentID,
		&dept.OrderVal, &dept.CreatedAt, &dept.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return dept, err
}

// RecordHistory 记录部门变更历史
func (r *DepartmentRepository) RecordHistory(history *model.DepartmentHistory) error {
	query := `
		INSERT INTO department_history (dept_id, action, old_data, new_data)
		VALUES (?, ?, ?, ?)
	`
	_, err := r.db.Exec(query,
		history.DeptID, history.Action,
		history.OldData, history.NewData,
	)
	return err
}

// RecordCreateHistory 记录部门新增历史
func (r *DepartmentRepository) RecordCreateHistory(dept *model.Department) error {
	newData, _ := json.Marshal(dept)
	history := &model.DepartmentHistory{
		DeptID:     dept.DeptID,
		Action:     "create",
		ChangeTime: time.Now(),
		NewData:    model.JSON(newData),
	}
	return r.RecordHistory(history)
}

// RecordUpdateHistory 记录部门修改历史
func (r *DepartmentRepository) RecordUpdateHistory(oldDept, newDept *model.Department) error {
	oldData, _ := json.Marshal(oldDept)
	newData, _ := json.Marshal(newDept)
	history := &model.DepartmentHistory{
		DeptID:     newDept.DeptID,
		Action:     "update",
		ChangeTime: time.Now(),
		OldData:    model.JSON(oldData),
		NewData:    model.JSON(newData),
	}
	return r.RecordHistory(history)
}

// RecordDeleteHistory 记录部门删除历史
func (r *DepartmentRepository) RecordDeleteHistory(dept *model.Department) error {
	oldData, _ := json.Marshal(dept)
	history := &model.DepartmentHistory{
		DeptID:     dept.DeptID,
		Action:     "delete",
		ChangeTime: time.Now(),
		OldData:    model.JSON(oldData),
	}
	return r.RecordHistory(history)
}

// CreateWithHistory 创建部门并记录历史
func (r *DepartmentRepository) CreateWithHistory(dept *model.Department) error {
	// 检查部门是否已存在
	existing, err := r.GetByID(dept.DeptID)
	if err != nil {
		return fmt.Errorf("failed to check existing department: %w", err)
	}
	if existing != nil {
		return fmt.Errorf("department already exists: %s", dept.DeptID)
	}

	// 创建部门
	if err := r.Create(dept); err != nil {
		return fmt.Errorf("failed to create department: %w", err)
	}

	// 记录历史
	if err := r.RecordCreateHistory(dept); err != nil {
		return fmt.Errorf("department created but history recording failed: %w", err)
	}

	return nil
}

// UpdateWithHistory 更新部门并记录历史
func (r *DepartmentRepository) UpdateWithHistory(dept *model.Department) error {
	// 获取旧数据
	oldDept, err := r.GetByID(dept.DeptID)
	if err != nil {
		return fmt.Errorf("failed to get existing department: %w", err)
	}

	if oldDept == nil {
		// 部门不存在，记录警告并创建新部门
		if err := r.Create(dept); err != nil {
			return fmt.Errorf("failed to create new department: %w", err)
		}
		if err := r.RecordCreateHistory(dept); err != nil {
			return fmt.Errorf("department created but history recording failed: %w", err)
		}
		return nil
	}

	// 更新部门
	if err := r.Update(dept); err != nil {
		return fmt.Errorf("failed to update department: %w", err)
	}

	// 记录历史
	if err := r.RecordUpdateHistory(oldDept, dept); err != nil {
		return fmt.Errorf("department updated but history recording failed: %w", err)
	}

	return nil
}

// DeleteWithHistory 删除部门并记录历史
func (r *DepartmentRepository) DeleteWithHistory(deptID string) error {
	// 获取旧数据
	oldDept, err := r.GetByID(deptID)
	if err != nil {
		return fmt.Errorf("failed to get existing department: %w", err)
	}

	if oldDept == nil {
		// 部门不存在，记录警告
		return fmt.Errorf("department not found: %s", deptID)
	}

	// 删除部门
	if err := r.Delete(deptID); err != nil {
		return fmt.Errorf("failed to delete department: %w", err)
	}

	// 记录历史
	if err := r.RecordDeleteHistory(oldDept); err != nil {
		return fmt.Errorf("department deleted but history recording failed: %w", err)
	}

	return nil
}
