package hps

import (
	"cloudbridge/common/ctxdata"
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gorm.io/gorm"
)

var _ ImConversationModel = (*customImConversationModel)(nil)

var (
	cacheImConversationIdPrefix        = "cache:cloudbridge:imConversation:id:"
	cacheImConversationConversationPrefix = "cache:cloudbridge:imConversation:conversation:"
)

// ImConversationModel 会话模型接口
type ImConversationModel interface {
	Insert(ctx context.Context, data *ImConversation) (sql.Result, error)
	FindOne(ctx context.Context, id uint64) (*ImConversation, error)
	FindByConversationId(ctx context.Context, conversationId string) (*ImConversation, error)
	Update(ctx context.Context, data *ImConversation) error
	Delete(ctx context.Context, id uint64) error
	FindByCustomerId(ctx context.Context, customerId string, page, pageSize int) ([]*ImConversation, int64, error)
	FindByEmployeeId(ctx context.Context, employeeId string, status string) ([]*ImConversation, error)
	FindActiveConversations(ctx context.Context) ([]*ImConversation, error)
	CountByStatus(ctx context.Context, status string) (int64, error)
}

// ImConversation 会话表
type ImConversation struct {
	Id              uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	ConversationId  string    `gorm:"column:conversation_id;unique;not null"`
	CustomerId      string    `gorm:"column:customer_id;not null"`
	CustomerName    string    `gorm:"column:customer_name"`
	CustomerAvatar  string    `gorm:"column:customer_avatar"`
	EmployeeId      string    `gorm:"column:employee_id"`
	EmployeeName    string    `gorm:"column:employee_name"`
	Channel         string    `gorm:"column:channel;default:'wechat'"`
	Status          string    `gorm:"column:status;default:'active'"` // active, closed, transferred
	Priority        int       `gorm:"column:priority;default:0"`
	Tags            string    `gorm:"column:tags;type:json"`         // JSON格式
	Metadata        string    `gorm:"column:metadata;type:json"`     // JSON格式
	LastMessageAt   time.Time `gorm:"column:last_message_at"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

func (ImConversation) TableName() string {
	return "im_conversation"
}

// customImConversationModel 自定义会话模型
type customImConversationModel struct {
	*gorm.DB
	sqlc.CachedConn
	table string
}

// NewImConversationModel 创建会话模型
func NewImConversationModel(db *gorm.DB, c cache.CacheConf) ImConversationModel {
	return &customImConversationModel{
		DB: db,
		CachedConn: sqlc.NewConn(sqlx.NewMysqlFromDB(db.DB(), c)),
		table:      "im_conversation",
	}
}

// Insert 插入会话
func (m *customImConversationModel) Insert(ctx context.Context, data *ImConversation) (sql.Result, error) {
	result := m.DB.WithContext(ctx).Create(data)
	if result.Error != nil {
		return nil, result.Error
	}
	return result, nil
}

// FindOne 根据ID查找会话
func (m *customImConversationModel) FindOne(ctx context.Context, id uint64) (*ImConversation, error) {
	var resp ImConversation
	err := m.DB.WithContext(ctx).Where("id = ?", id).First(&resp).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &resp, nil
}

// FindByConversationId 根据会话ID查找
func (m *customImConversationModel) FindByConversationId(ctx context.Context, conversationId string) (*ImConversation, error) {
	var resp ImConversation
	cacheKey := fmt.Sprintf("%s%s", cacheImConversationConversationPrefix, conversationId)

	err := m.QueryRowCtx(ctx, &resp, cacheKey, func(ctx context.Context, conn sqlx.SqlConn, v interface{}) error {
		query := fmt.Sprintf("select %s from %s where conversation_id = ? limit 1", imConversationRows, m.table)
		return conn.QueryRowCtx(ctx, v, query, conversationId)
	})
	if err != nil {
		return nil, err
	}
	return &resp, nil
}

// Update 更新会话
func (m *customImConversationModel) Update(ctx context.Context, data *ImConversation) error {
	conversationIdKey := fmt.Sprintf("%s%s", cacheImConversationConversationPrefix, data.ConversationId)
	idKey := fmt.Sprintf("%s%d", cacheImConversationIdPrefix, data.Id)

	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("update %s set customer_name=?,customer_avatar=?,employee_id=?,employee_name=?,status=?,priority=?,tags=?,metadata=?,last_message_at=?,updated_at=? where id=?", m.table)
		return conn.ExecCtx(ctx, query, data.CustomerName, data.CustomerAvatar, data.EmployeeId, data.EmployeeName, data.Status, data.Priority, data.Tags, data.Metadata, data.LastMessageAt, time.Now(), data.Id)
	}, idKey, conversationIdKey)

	return err
}

// Delete 删除会话
func (m *customImConversationModel) Delete(ctx context.Context, id uint64) error {
	data, err := m.FindOne(ctx, id)
	if err != nil {
		return err
	}

	conversationIdKey := fmt.Sprintf("%s%s", cacheImConversationConversationPrefix, data.ConversationId)
	idKey := fmt.Sprintf("%s%d", cacheImConversationIdPrefix, id)

	_, err = m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("delete from %s where id = ?", m.table)
		return conn.ExecCtx(ctx, query, id)
	}, idKey, conversationIdKey)

	return err
}

// FindByCustomerId 根据客户ID查找会话
func (m *customImConversationModel) FindByCustomerId(ctx context.Context, customerId string, page, pageSize int) ([]*ImConversation, int64, error) {
	var conversations []*ImConversation
	var total int64

	offset := (page - 1) * pageSize

	// 查询总数
	m.DB.WithContext(ctx).Model(&ImConversation{}).Where("customer_id = ?", customerId).Count(&total)

	// 查询数据
	err := m.DB.WithContext(ctx).Where("customer_id = ?", customerId).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&conversations).Error

	if err != nil {
		return nil, 0, err
	}

	return conversations, total, nil
}

// FindByEmployeeId 根据员工ID查找会话
func (m *customImConversationModel) FindByEmployeeId(ctx context.Context, employeeId string, status string) ([]*ImConversation, error) {
	var conversations []*ImConversation

	query := m.DB.WithContext(ctx).Where("employee_id = ?", employeeId)
	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Order("updated_at DESC").Find(&conversations).Error
	if err != nil {
		return nil, err
	}

	return conversations, nil
}

// FindActiveConversations 查找活跃会话
func (m *customImConversationModel) FindActiveConversations(ctx context.Context) ([]*ImConversation, error) {
	var conversations []*ImConversation

	err := m.DB.WithContext(ctx).Where("status = ?", "active").
		Order("updated_at DESC").
		Find(&conversations).Error

	if err != nil {
		return nil, err
	}

	return conversations, nil
}

// CountByStatus 按状态统计数量
func (m *customImConversationModel) CountByStatus(ctx context.Context, status string) (int64, error) {
	var count int64

	err := m.DB.WithContext(ctx).Model(&ImConversation{}).Where("status = ?", status).Count(&count).Error
	if err != nil {
		return 0, err
	}

	return count, nil
}
