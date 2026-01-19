package service

import (
	"strings"

	"github.com/lithammer/shortuuid/v4"
	"wechat-callback-service/logger"
	"wechat-callback-service/model"
	"wechat-callback-service/pkg/database"
)

// UserService 用户服务层
type UserService struct {
	userRepo *database.UserRepository
}

// NewUserService 创建用户服务
func NewUserService() *UserService {
	return &UserService{
		userRepo: database.NewUserRepository(),
	}
}

// HandleUserCreate 处理用户新增事件
func (s *UserService) HandleUserCreate(event *model.UserEvent) error {
	requestID := shortuuid.New()

	logger.LogCallback(requestID, "user_create",
		"userid", event.UserID,
		"name", event.Name,
	)

	user := &model.User{
		UserID:     event.UserID,
		Name:       event.Name,
		Department: event.Department,
		Position:   event.Position,
		Mobile:     event.Mobile,
		Gender:     event.Gender,
		Email:      event.Email,
		Avatar:     event.Avatar,
		Status:     event.Status,
		Enable:     event.Enable,
		IsLeader:   event.IsLeader,
	}

	if err := s.userRepo.CreateWithHistory(user); err != nil {
		logger.LogCallbackError(requestID, "user_create", err,
			"userid", event.UserID,
		)
		return err
	}

	logger.LogCallbackSuccess(requestID, "user_create",
		"userid", event.UserID,
	)

	return nil
}

// HandleUserUpdate 处理用户修改事件
func (s *UserService) HandleUserUpdate(event *model.UserEvent) error {
	requestID := shortuuid.New()

	logger.LogCallback(requestID, "user_update",
		"userid", event.UserID,
		"name", event.Name,
	)

	user := &model.User{
		UserID:     event.UserID,
		Name:       event.Name,
		Department: event.Department,
		Position:   event.Position,
		Mobile:     event.Mobile,
		Gender:     event.Gender,
		Email:      event.Email,
		Avatar:     event.Avatar,
		Status:     event.Status,
		Enable:     event.Enable,
		IsLeader:   event.IsLeader,
	}

	if err := s.userRepo.UpdateWithHistory(user); err != nil {
		logger.LogCallbackError(requestID, "user_update", err,
			"userid", event.UserID,
		)
		return err
	}

	logger.LogCallbackSuccess(requestID, "user_update",
		"userid", event.UserID,
	)

	return nil
}

// HandleUserDelete 处理用户删除事件
func (s *UserService) HandleUserDelete(userID string) error {
	requestID := shortuuid.New()

	logger.LogCallback(requestID, "user_delete",
		"userid", userID,
	)

	if err := s.userRepo.DeleteWithHistory(userID); err != nil {
		logger.LogCallbackError(requestID, "user_delete", err,
			"userid", userID,
		)
		return err
	}

	logger.LogCallbackSuccess(requestID, "user_delete",
		"userid", userID,
	)

	return nil
}

// HandlePartyJoin 处理成员加入部门事件
func (s *UserService) HandlePartyJoin(event *model.PartyJoinEvent) error {
	requestID := shortuuid.New()

	logger.LogCallback(requestID, "party_join",
		"userid", event.UserID,
		"dept_id", event.DeptID,
	)

	// 获取用户当前部门信息
	user, err := s.userRepo.GetByID(event.UserID)
	if err != nil {
		logger.LogCallbackError(requestID, "party_join", err,
			"userid", event.UserID,
		)
		return err
	}

	// 更新部门列表
	var departments []string
	if user != nil && user.Department != "" {
		departments = strings.Split(user.Department, ",")
	}

	// 检查部门是否已存在
	for _, dept := range departments {
		if dept == event.DeptID {
			logger.Warn("department already exists in user's department list",
				"request_id", requestID,
				"userid", event.UserID,
				"dept_id", event.DeptID,
			)
			return nil
		}
	}

	// 添加新部门
	departments = append(departments, event.DeptID)
	newDepartment := strings.Join(departments, ",")

	if err := s.userRepo.UpdateDepartments(event.UserID, newDepartment); err != nil {
		logger.LogCallbackError(requestID, "party_join", err,
			"userid", event.UserID,
			"dept_id", event.DeptID,
		)
		return err
	}

	logger.LogCallbackSuccess(requestID, "party_join",
		"userid", event.UserID,
		"dept_id", event.DeptID,
	)

	return nil
}

// HandlePartyQuit 处理成员退出部门事件
func (s *UserService) HandlePartyQuit(event *model.PartyQuitEvent) error {
	requestID := shortuuid.New()

	logger.LogCallback(requestID, "party_quit",
		"userid", event.UserID,
		"dept_id", event.DeptID,
	)

	// 获取用户当前部门信息
	user, err := s.userRepo.GetByID(event.UserID)
	if err != nil {
		logger.LogCallbackError(requestID, "party_quit", err,
			"userid", event.UserID,
		)
		return err
	}

	if user == nil || user.Department == "" {
		logger.Warn("user not found or has no departments",
			"request_id", requestID,
			"userid", event.UserID,
		)
		return nil
	}

	// 解析部门列表
	departments := strings.Split(user.Department, ",")

	// 移除退出的部门
	var newDepartments []string
	found := false
	for _, dept := range departments {
		if dept == event.DeptID {
			found = true
			continue
		}
		if dept != "" {
			newDepartments = append(newDepartments, dept)
		}
	}

	if !found {
		logger.Warn("department not found in user's department list",
			"request_id", requestID,
			"userid", event.UserID,
			"dept_id", event.DeptID,
		)
		return nil
	}

	// 更新部门列表
	newDepartment := strings.Join(newDepartments, ",")
	if err := s.userRepo.UpdateDepartments(event.UserID, newDepartment); err != nil {
		logger.LogCallbackError(requestID, "party_quit", err,
			"userid", event.UserID,
			"dept_id", event.DeptID,
		)
		return err
	}

	logger.LogCallbackSuccess(requestID, "party_quit",
		"userid", event.UserID,
		"dept_id", event.DeptID,
	)

	return nil
}
