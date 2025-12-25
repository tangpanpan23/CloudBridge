package types

// 企业微信回调请求
type WechatCallbackReq struct {
	MsgSignature string `form:"msg_signature"`         // 消息签名
	Timestamp    string `form:"timestamp"`             // 时间戳
	Nonce        string `form:"nonce"`                  // 随机数
	Echostr      string `form:"echostr,optional"`       // 验证字符串
	EncryptType  string `form:"encrypt_type,optional"`  // 加密类型
	MsgEncrypt   string `form:"msg_encrypt,optional"`   // 加密消息
}

// 企业微信回调响应
type WechatCallbackResp struct {
	Content string `json:"content"`
}

// 内部消息请求
type InternalMessageReq struct {
	ConversationId string `json:"conversation_id"`     // 会话ID
	FromUserId     string `json:"from_user_id"`         // 发送者ID
	ToUserId       string `json:"to_user_id"`           // 接收者ID
	Content        string `json:"content"`              // 消息内容
	MsgType        string `json:"msg_type"`             // 消息类型
	AttachmentUrl  string `json:"attachment_url,optional"` // 附件URL
}

// 通用响应
type CommonResp struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// 消息路由相关
type MessageRouteReq struct {
	CustomerId string `json:"customer_id"` // 客户ID
	Content    string `json:"content"`     // 消息内容
	MsgType    string `json:"msg_type"`    // 消息类型
	Channel    string `json:"channel"`     // 渠道
}

// 企业微信消息结构
type WechatMessage struct {
	ToUserName   string `xml:"ToUserName"`   // 开发者微信号
	FromUserName string `xml:"FromUserName"` // 发送方账号
	CreateTime   int64  `xml:"CreateTime"`   // 消息创建时间
	MsgType      string `xml:"MsgType"`      // 消息类型
	Content      string `xml:"Content"`      // 文本消息内容
	MsgId        int64  `xml:"MsgId"`        // 消息id，64位整型
	PicUrl       string `xml:"PicUrl"`       // 图片链接
	MediaId      string `xml:"MediaId"`      // 图片消息媒体id
	Format       string `xml:"Format"`       // 语音格式
	ThumbMediaId string `xml:"ThumbMediaId"` // 视频消息缩略图的媒体id
	LocationX    string `xml:"Location_X"`   // 地理位置纬度
	LocationY    string `xml:"Location_Y"`   // 地理位置经度
	Scale        string `xml:"Scale"`        // 地图缩放大小
	Label        string `xml:"Label"`        // 地理位置信息
	Title        string `xml:"Title"`        // 链接消息标题
	Description  string `xml:"Description"`  // 链接消息描述
	Url          string `xml:"Url"`          // 链接消息链接
	Event        string `xml:"Event"`        // 事件类型
	EventKey     string `xml:"EventKey"`     // 事件KEY值
	Ticket       string `xml:"Ticket"`       // 二维码的ticket
	Latitude     string `xml:"Latitude"`     // 地理位置纬度
	Longitude    string `xml:"Longitude"`    // 地理位置经度
	Precision    string `xml:"Precision"`    // 地理位置精度
}
