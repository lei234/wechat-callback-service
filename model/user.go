package model

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// User 用户模型
type User struct {
	ID         int64      `json:"id" db:"id"`
	UserID     string     `json:"userid" db:"userid"`
	Name       string     `json:"name" db:"name"`
	Department string     `json:"department" db:"department"`
	Position   string     `json:"position" db:"position"`
	Mobile     string     `json:"mobile" db:"mobile"`
	Gender     string     `json:"gender" db:"gender"`
	Email      string     `json:"email" db:"email"`
	Avatar     string     `json:"avatar" db:"avatar"`
	Status     int        `json:"status" db:"status"`
	Enable     int        `json:"enable" db:"enable"`
	IsLeader   int        `json:"isleader" db:"isleader"`
	CreatedAt  time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at" db:"updated_at"`
}

// UserHistory 用户变更历史模型
type UserHistory struct {
	ID         int64          `json:"id" db:"id"`
	UserID     string         `json:"userid" db:"userid"`
	Action     string         `json:"action" db:"action"` // create, update, delete
	ChangeTime time.Time      `json:"change_time" db:"change_time"`
	OldData    JSON           `json:"old_data,omitempty" db:"old_data"`
	NewData    JSON           `json:"new_data,omitempty" db:"new_data"`
}

// JSON 自定义JSON类型，用于存储JSON数据到数据库
type JSON json.RawMessage

// Scan 实现 sql.Scanner 接口
func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*j = JSON(v)
	case string:
		*j = JSON(v)
	default:
		return nil
	}
	return nil
}

// Value 实现 driver.Valuer 接口
func (j JSON) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return string(j), nil
}

// MarshalJSON 实现 json.Marshaler 接口
func (j JSON) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("null"), nil
	}
	return j, nil
}

// UnmarshalJSON 实现 json.Unmarshaler 接口
func (j *JSON) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*j = nil
		return nil
	}
	*j = append((*j)[0:0], data...)
	return nil
}

// String 返回JSON字符串
func (j JSON) String() string {
	return string(j)
}
