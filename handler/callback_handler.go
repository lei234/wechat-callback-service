package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/lithammer/shortuuid/v4"
	"wechat-callback-service/logger"
	"wechat-callback-service/model"
	"wechat-callback-service/pkg/crypto"
	"wechat-callback-service/service"
)

// CallbackHandler 回调处理器
type CallbackHandler struct {
	crypto           *crypto.WeChatCrypto
	userService      *service.UserService
	departmentService *service.DepartmentService
}

// NewCallbackHandler 创建回调处理器
func NewCallbackHandler(token, encodingAESKey string) *CallbackHandler {
	return &CallbackHandler{
		crypto:           crypto.NewWeChatCrypto(token, encodingAESKey),
		userService:      service.NewUserService(),
		departmentService: service.NewDepartmentService(),
	}
}

// HandleURLVerification 处理URL验证（GET请求）
func (h *CallbackHandler) HandleURLVerification(c *gin.Context) {
	msgSignature := c.Query("msg_signature")
	timestamp := c.Query("timestamp")
	nonce := c.Query("nonce")
	echoStr := c.Query("echostr")

	logger.Info("URL verification request received",
		"msg_signature", msgSignature,
		"timestamp", timestamp,
		"nonce", nonce,
	)

	// 验证签名并解密echostr
	decrypted, err := h.crypto.VerifyURL(msgSignature, timestamp, nonce, echoStr)
	if err != nil {
		logger.Error("URL verification failed", "error", err.Error())
		c.JSON(http.StatusBadRequest, gin.H{"errcode": -1, "errmsg": "signature verification failed"})
		return
	}

	logger.Info("URL verification successful")

	// 返回解密后的echostr
	c.String(http.StatusOK, decrypted)
}

// HandleCallback 处理回调通知（POST请求）
func (h *CallbackHandler) HandleCallback(c *gin.Context) {
	requestID := shortuuid.New()
	c.Set("request_id", requestID)

	msgSignature := c.Query("msg_signature")
	timestamp := c.Query("timestamp")
	nonce := c.Query("nonce")

	// 读取请求体
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		logger.Error("failed to read request body",
			"request_id", requestID,
			"error", err.Error(),
		)
		c.JSON(http.StatusBadRequest, gin.H{"errcode": -1, "errmsg": "failed to read request body"})
		return
	}

	logger.Info("callback request received",
		"request_id", requestID,
		"msg_signature", msgSignature,
		"timestamp", timestamp,
	)

	// 验证签名
	if !h.crypto.VerifySignature(msgSignature, timestamp, nonce, string(body)) {
		logger.Error("signature verification failed",
			"request_id", requestID,
		)
		c.JSON(http.StatusUnauthorized, gin.H{"errcode": -1, "errmsg": "signature verification failed"})
		return
	}

	// 解析加密消息
	var encryptedMsg model.EncryptedMessage
	if err := json.Unmarshal(body, &encryptedMsg); err != nil {
		logger.Error("failed to parse encrypted message",
			"request_id", requestID,
			"error", err.Error(),
		)
		c.JSON(http.StatusBadRequest, gin.H{"errcode": -1, "errmsg": "invalid message format"})
		return
	}

	// 解密消息
	var decryptedMsg model.DecryptedMessage
	if err := h.crypto.DecryptMessage(encryptedMsg.Encrypt, &decryptedMsg); err != nil {
		logger.Error("failed to decrypt message",
			"request_id", requestID,
			"error", err.Error(),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"errcode": -1, "errmsg": "decryption failed"})
		return
	}

	// 处理事件
	if err := h.processEvent(requestID, &decryptedMsg); err != nil {
		logger.Error("failed to process event",
			"request_id", requestID,
			"error", err.Error(),
		)
		c.JSON(http.StatusInternalServerError, gin.H{"errcode": -1, "errmsg": "event processing failed"})
		return
	}

	// 返回成功响应
	c.JSON(http.StatusOK, gin.H{"errcode": 0, "errmsg": "ok"})
}

// processEvent 处理具体事件
func (h *CallbackHandler) processEvent(requestID, event *model.DecryptedMessage) error {
	logger.Info("processing event",
		"request_id", requestID,
		"event_type", event.Event,
	)

	switch event.Event {
	// 用户事件
	case "create_user":
		return h.handleUserCreate(event)
	case "update_user":
		return h.handleUserUpdate(event)
	case "delete_user":
		return h.handleUserDelete(event)

	// 部门事件
	case "create_party":
		return h.handleDepartmentCreate(event)
	case "update_party":
		return h.handleDepartmentUpdate(event)
	case "delete_party":
		return h.handleDepartmentDelete(event)

	// 成员加入/退出部门事件
	case "join_party":
		return h.handlePartyJoin(event)
	case "quit_party":
		return h.handlePartyQuit(event)

	default:
		logger.Warn("unknown event type",
			"request_id", requestID,
			"event_type", event.Event,
		)
		return nil
	}
}

// handleUserCreate 处理用户新增事件
func (h *CallbackHandler) handleUserCreate(event *model.DecryptedMessage) error {
	userEvent := &model.UserEvent{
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
	return h.userService.HandleUserCreate(userEvent)
}

// handleUserUpdate 处理用户修改事件
func (h *CallbackHandler) handleUserUpdate(event *model.DecryptedMessage) error {
	userEvent := &model.UserEvent{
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
	return h.userService.HandleUserUpdate(userEvent)
}

// handleUserDelete 处理用户删除事件
func (h *CallbackHandler) handleUserDelete(event *model.DecryptedMessage) error {
	return h.userService.HandleUserDelete(event.UserID)
}

// handleDepartmentCreate 处理部门新增事件
func (h *CallbackHandler) handleDepartmentCreate(event *model.DecryptedMessage) error {
	deptEvent := &model.DepartmentEvent{
		ID:       event.Id,
		Name:     event.Name,
		ParentID: event.ParentId,
		Order:    event.Order,
	}
	return h.departmentService.HandleDepartmentCreate(deptEvent)
}

// handleDepartmentUpdate 处理部门修改事件
func (h *CallbackHandler) handleDepartmentUpdate(event *model.DecryptedMessage) error {
	deptEvent := &model.DepartmentEvent{
		ID:       event.Id,
		Name:     event.Name,
		ParentID: event.ParentId,
		Order:    event.Order,
	}
	return h.departmentService.HandleDepartmentUpdate(deptEvent)
}

// handleDepartmentDelete 处理部门删除事件
func (h *CallbackHandler) handleDepartmentDelete(event *model.DecryptedMessage) error {
	return h.departmentService.HandleDepartmentDelete(event.Id)
}

// handlePartyJoin 处理成员加入部门事件
func (h *CallbackHandler) handlePartyJoin(event *model.DecryptedMessage) error {
	joinEvent := &model.PartyJoinEvent{
		UserID: event.UserID,
		DeptID: event.Id, // 在企业微信的join_party事件中，Id字段表示部门ID
	}
	return h.userService.HandlePartyJoin(joinEvent)
}

// handlePartyQuit 处理成员退出部门事件
func (h *CallbackHandler) handlePartyQuit(event *model.DecryptedMessage) error {
	quitEvent := &model.PartyQuitEvent{
		UserID: event.UserID,
		DeptID: event.Id, // 在企业微信的quit_party事件中，Id字段表示部门ID
	}
	return h.userService.HandlePartyQuit(quitEvent)
}
