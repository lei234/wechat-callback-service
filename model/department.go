package model

import (
	"time"
)

// Department 部门模型
type Department struct {
	ID        int64     `json:"id" db:"id"`
	DeptID    string    `json:"dept_id" db:"dept_id"`
	Name      string    `json:"name" db:"name"`
	ParentID  string    `json:"parentid" db:"parentid"`
	OrderVal  int       `json:"order_val" db:"order_val"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// DepartmentHistory 部门变更历史模型
type DepartmentHistory struct {
	ID         int64     `json:"id" db:"id"`
	DeptID     string    `json:"dept_id" db:"dept_id"`
	Action     string    `json:"action" db:"action"` // create, update, delete
	ChangeTime time.Time `json:"change_time" db:"change_time"`
	OldData    JSON      `json:"old_data,omitempty" db:"old_data"`
	NewData    JSON      `json:"new_data,omitempty" db:"new_data"`
}
