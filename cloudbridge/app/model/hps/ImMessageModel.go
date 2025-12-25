package hps

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gorm.io/gorm"
)

var _ ImMessageModel = (*customImMessageModel)(nil)

var (
	cacheImMessageIdPrefix        = "cache:cloudbridge:imMessage:id:"
	cacheImMessageMessagePrefix   = "cache:cloudbridge:imMessage:message:"
)

// ImMessageModel 消息模型接口
type ImMessageModel interface {
	Insert(ctx context.Context, data *ImMessage) (sql.Result, error)
	FindOne(ctx context.Context, id uint64) (*ImMessage, error)
	FindByMessageId(ctx context.Context, messageId string) (*ImMessage, error)
	Update(ctx context.Context, data *ImMessage) error
	Delete(ctx context.Context, id uint64) error
	FindByConversationId(ctx context.Context, conversationId string, page, pageSize int) ([]*ImMessage, int64, error)
	FindBySender(ctx context.Context, senderId string, senderType string, page, pageSize int) ([]*ImMessage, int64, error)
	FindUnreadMessages(ctx context.Context, receiverId string, receiverType string) ([]*ImMessage, error)
	CountByStatus(ctx context.Context, status string) (int64, error)
	CountByConversationAndTime(ctx context.Context, conversationId string, startTime, endTime time.Time) (int64, error)
}

// ImMessage 消息表
type ImMessage struct {
	Id               uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	MessageId        string    `gorm:"column:message_id;unique;not null"`
	ConversationId   string    `gorm:"column:conversation_id;not null"`
	Direction        string    `gorm:"column:direction;not null"` // in, out
	MsgType          string    `gorm:"column:msg_type;default:'text'"` // text, image, file, voice, video, link
	Content          string    `gorm:"column:content;type:text"`
	AttachmentUrl    string    `gorm:"column:attachment_url"`
	AttachmentName   string    `gorm:"column:attachment_name"`
	AttachmentSize   int64     `gorm:"column:attachment_size"`
	SenderId         string    `gorm:"column:sender_id;not null"`
	SenderType       string    `gorm:"column:sender_type;not null"` // customer, employee, ai, system
	SenderName       string    `gorm:"column:sender_name"`
	ReceiverId       string    `gorm:"column:receiver_id"`
	ReceiverType     string    `gorm:"column:receiver_type"`
	Status           string    `gorm:"column:status;default:'sent'"` // sent, delivered, read, failed
	WechatMsgId      string    `gorm:"column:wechat_msg_id"`
	YunxinMsgId      string    `gorm:"column:yunxin_msg_id"`
	ReplyToMsgId     string    `gorm:"column:reply_to_msg_id"`
	Metadata         string    `gorm:"column:metadata;type:json"`
	CreatedAt        time.Time `gorm:"column:created_at"`
	UpdatedAt        time.Time `gorm:"column:updated_at"`
}

func (ImMessage) TableName() string {
	return "im_message"
}

// customImMessageModel 自定义消息模型
type customImMessageModel struct {
	*gorm.DB
	sqlc.CachedConn
	table string
}

// NewImMessageModel 创建消息模型
func NewImMessageModel(db *gorm.DB, c cache.CacheConf) ImMessageModel {
	return &customImMessageModel{
		DB: db,
		CachedConn: sqlc.NewConn(sqlx.NewMysqlFromDB(db.DB(), c)),
		table:      "im_message",
	}
}

// Insert 插入消息
func (m *customImMessageModel) Insert(ctx context.Context, data *ImMessage) (sql.Result, error) {
	result := m.DB.WithContext(ctx).Create(data)
	if result.Error != nil {
		return nil, result.Error
	}
	return result, nil
}

// FindOne 根据ID查找消息
func (m *customImMessageModel) FindOne(ctx context.Context, id uint64) (*ImMessage, error) {
	var resp ImMessage
	err := m.DB.WithContext(ctx).Where("id = ?", id).First(&resp).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &resp, nil
}

// FindByMessageId 根据消息ID查找
func (m *customImMessageModel) FindByMessageId(ctx context.Context, messageId string) (*ImMessage, error) {
	var resp ImMessage
	cacheKey := fmt.Sprintf("%s%s", cacheImMessageMessagePrefix, messageId)

	err := m.QueryRowCtx(ctx, &resp, cacheKey, func(ctx context.Context, conn sqlx.SqlConn, v interface{}) error {
		query := fmt.Sprintf("select %s from %s where message_id = ? limit 1", imMessageRows, m.table)
		return conn.QueryRowCtx(ctx, v, query, messageId)
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Update 更新消息
func (m *customImMessageModel) Update(ctx context.Context, data *ImMessage) error {
	messageIdKey := fmt.Sprintf("%s%s", cacheImMessageMessagePrefix, data.MessageId)
	idKey := fmt.Sprintf("%s%d", cacheImMessageIdPrefix, data.Id)

	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("update %s set status=?,wechat_msg_id=?,yunxin_msg_id=?,metadata=?,updated_at=? where id=?", m.table)
		return conn.ExecCtx(ctx, query, data.Status, data.WechatMsgId, data.YunxinMsgId, data.Metadata, time.Now(), data.Id)
	}, idKey, messageIdKey)

	return err
}

// Delete 删除消息
func (m *customImMessageModel) Delete(ctx context.Context, id uint64) error {
	data, err := m.FindOne(ctx, id)
	if err != nil {
		return err
	}

	messageIdKey := fmt.Sprintf("%s%s", cacheImMessageMessagePrefix, data.MessageId)
	idKey := fmt.Sprintf("%s%d", cacheImMessageIdPrefix, id)

	_, err = m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("delete from %s where id = ?", m.table)
		return conn.ExecCtx(ctx, query, id)
	}, idKey, messageIdKey)

	return err
}

// FindByConversationId 根据会话ID查找消息
func (m *customImMessageModel) FindByConversationId(ctx context.Context, conversationId string, page, pageSize int) ([]*ImMessage, int64, error) {
	var messages []*ImMessage
	var total int64

	offset := (page - 1) * pageSize

	// 查询总数
	m.DB.WithContext(ctx).Model(&ImMessage{}).Where("conversation_id = ?", conversationId).Count(&total)

	// 查询数据
	err := m.DB.WithContext(ctx).Where("conversation_id = ?", conversationId).
		Order("created_at ASC").
		Offset(offset).
		Limit(pageSize).
		Find(&messages).Error

	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

// FindBySender 根据发送者查找消息
func (m *customImMessageModel) FindBySender(ctx context.Context, senderId string, senderType string, page, pageSize int) ([]*ImMessage, int64, error) {
	var messages []*ImMessage
	var total int64

	offset := (page - 1) * pageSize

	// 查询总数
	m.DB.WithContext(ctx).Model(&ImMessage{}).Where("sender_id = ? AND sender_type = ?", senderId, senderType).Count(&total)

	// 查询数据
	err := m.DB.WithContext(ctx).Where("sender_id = ? AND sender_type = ?", senderId, senderType).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&messages).Error

	if err != nil {
		return nil, 0, err
	}

	return messages, total, nil
}

// FindUnreadMessages 查找未读消息
func (m *customImMessageModel) FindUnreadMessages(ctx context.Context, receiverId string, receiverType string) ([]*ImMessage, error) {
	var messages []*ImMessage

	err := m.DB.WithContext(ctx).Where("receiver_id = ? AND receiver_type = ? AND status != ?", receiverId, receiverType, "read").
		Order("created_at ASC").
		Find(&messages).Error

	if err != nil {
		return nil, err
	}

	return messages, nil
}

// CountByStatus 按状态统计数量
func (m *customImMessageModel) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64

	err := m.DB.WithContext(ctx).Model(&ImMessage{}).Where("status = ?", status).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}

// CountByConversationAndTime 按会话和时间统计消息数量
func (m *customImMessageModel) CountByConversationAndTime(ctx context.Context, conversationId string, startTime, endTime time.Time) (int64, error) {
	var count int64

	err := m.DB.WithContext(ctx).Model(&ImMessage{}).
		Where("conversation_id = ? AND created_at BETWEEN ? AND ?", conversationId, startTime, endTime).
		Count(&count).Error

	if err != nil {
		return 0, err
	}

	return count, nil
}
