package model

// WeChatCallbackEvent 企业微信回调事件
type WeChatCallbackEvent struct {
	ToUserName   string `json:"ToUserName"`
	FromUserName string `json:"FromUserName"`
	CreateTime   int64  `json:"CreateTime"`
	MsgType      string `json:"MsgType"`
	Event        string `json:"Event"`
	AgentID      int    `json:"AgentID"`
}

// UserEvent 用户事件详情
type UserEvent struct {
	UserID     string `json:"UserId"`
	Name       string `json:"Name"`
	Department string `json:"Department"`
	Position   string `json:"Position"`
	Mobile     string `json:"Mobile"`
	Gender     string `json:"Gender"`
	Email      string `json:"Email"`
	Avatar     string `json:"Avatar"`
	Status     int    `json:"Status"`
	Enable     int    `json:"Enable"`
	IsLeader   int    `json:"IsLeader"`
}

// DepartmentEvent 部门事件详情
type DepartmentEvent struct {
	ID       string `json:"Id"`
	Name     string `json:"Name"`
	ParentID string `json:"ParentId"`
	Order    int    `json:"Order"`
}

// PartyJoinEvent 成员加入部门事件
type PartyJoinEvent struct {
	UserID string `json:"UserId"`
	DeptID string `json:"DeptId"`
}

// PartyQuitEvent 成员退出部门事件
type PartyQuitEvent struct {
	UserID string `json:"UserId"`
	DeptID string `json:"DeptId"`
}

// CallbackRequest 回调请求结构
type CallbackRequest struct {
	MsgSignature string `form:"msg_signature"`
	Timestamp    string `form:"timestamp"`
	Nonce        string `form:"nonce"`
	EchoStr      string `form:"echostr"` // 用于URL验证
 Body        []byte `json:"-"`        // 原始请求体
}

// CallbackResponse 回调响应结构
type CallbackResponse struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
	Msg     string `json:"msg"` // 用于URL验证响应
}

// EncryptedMessage 加密消息结构
type EncryptedMessage struct {
	Encrypt string `json:"Encrypt"`
	MsgType string `json:"MsgType"`
}

// DecryptedMessage 解密后的消息
type DecryptedMessage struct {
	ToUserName string `json:"ToUserName"`
	FromUserName string `json:"FromUserName"`
	CreateTime int64 `json:"CreateTime"`
	MsgType string `json:"MsgType"`
	Event string `json:"Event"`
	AgentID int `json:"AgentID"`
	// 事件详情（根据不同事件类型解析）
	UserID     string `json:"UserId,omitempty"`
	Name       string `json:"Name,omitempty"`
	Department string `json:"Department,omitempty"`
	Position   string `json:"Position,omitempty"`
	Mobile     string `json:"Mobile,omitempty"`
	Gender     string `json:"Gender,omitempty"`
	Email      string `json:"Email,omitempty"`
	Avatar     string `json:"Avatar,omitempty"`
	Status     int    `json:"Status,omitempty"`
	Enable     int    `json:"Enable,omitempty"`
	IsLeader   int    `json:"IsLeader,omitempty"`
	Id         string `json:"Id,omitempty"`         // 部门ID
	ParentId   string `json:"ParentId,omitempty"`
	Order      int    `json:"Order,omitempty"`
}
