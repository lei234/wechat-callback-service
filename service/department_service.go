package service

import (
	"github.com/lithammer/shortuuid/v4"
	"wechat-callback-service/logger"
	"wechat-callback-service/model"
	"wechat-callback-service/pkg/database"
)

// DepartmentService 部门服务层
type DepartmentService struct {
	deptRepo *database.DepartmentRepository
}

// NewDepartmentService 创建部门服务
func NewDepartmentService() *DepartmentService {
	return &DepartmentService{
		deptRepo: database.NewDepartmentRepository(),
	}
}

// HandleDepartmentCreate 处理部门新增事件
func (s *DepartmentService) HandleDepartmentCreate(event *model.DepartmentEvent) error {
	requestID := shortuuid.New()

	logger.LogCallback(requestID, "department_create",
		"dept_id", event.ID,
		"name", event.Name,
	)

	dept := &model.Department{
		DeptID:   event.ID,
		Name:     event.Name,
		ParentID: event.ParentID,
		OrderVal: event.Order,
	}

	if err := s.deptRepo.CreateWithHistory(dept); err != nil {
		logger.LogCallbackError(requestID, "department_create", err,
			"dept_id", event.ID,
		)
		return err
	}

	logger.LogCallbackSuccess(requestID, "department_create",
		"dept_id", event.ID,
	)

	return nil
}

// HandleDepartmentUpdate 处理部门修改事件
func (s *DepartmentService) HandleDepartmentUpdate(event *model.DepartmentEvent) error {
	requestID := shortuuid.New()

	logger.LogCallback(requestID, "department_update",
		"dept_id", event.ID,
		"name", event.Name,
	)

	dept := &model.Department{
		DeptID:   event.ID,
		Name:     event.Name,
		ParentID: event.ParentID,
		OrderVal: event.Order,
	}

	if err := s.deptRepo.UpdateWithHistory(dept); err != nil {
		logger.LogCallbackError(requestID, "department_update", err,
			"dept_id", event.ID,
		)
		return err
	}

	logger.LogCallbackSuccess(requestID, "department_update",
		"dept_id", event.ID,
	)

	return nil
}

// HandleDepartmentDelete 处理部门删除事件
func (s *DepartmentService) HandleDepartmentDelete(deptID string) error {
	requestID := shortuuid.New()

	logger.LogCallback(requestID, "department_delete",
		"dept_id", deptID,
	)

	if err := s.deptRepo.DeleteWithHistory(deptID); err != nil {
		logger.LogCallbackError(requestID, "department_delete", err,
			"dept_id", deptID,
		)
		return err
	}

	logger.LogCallbackSuccess(requestID, "department_delete",
		"dept_id", deptID,
	)

	return nil
}
