package hps

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlc"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"gorm.io/gorm"
)

var _ AiKnowledgeBaseModel = (*customAiKnowledgeBaseModel)(nil)

var (
	cacheAiKnowledgeBaseIdPrefix = "cache:cloudbridge:aiKnowledgeBase:id:"
)

// AiKnowledgeBaseModel AI知识库模型接口
type AiKnowledgeBaseModel interface {
	Insert(ctx context.Context, data *AiKnowledgeBase) (sql.Result, error)
	FindOne(ctx context.Context, id uint64) (*AiKnowledgeBase, error)
	Update(ctx context.Context, data *AiKnowledgeBase) error
	Delete(ctx context.Context, id uint64) error
	FindEnabledKnowledge(ctx context.Context) ([]*AiKnowledgeBase, error)
	FindByCategory(ctx context.Context, category string) ([]*AiKnowledgeBase, error)
	SearchByKeywords(ctx context.Context, keywords string, limit int) ([]*AiKnowledgeBase, error)
	FindByTriggerWords(ctx context.Context, message string) ([]*AiKnowledgeBase, error)
	UpdateHitCount(ctx context.Context, id uint64) error
	UpdateFeedbackScore(ctx context.Context, id uint64, score float64) error
}

// AiKnowledgeBase 数字人知识库表
type AiKnowledgeBase struct {
	Id                uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Question          string    `gorm:"column:question;type:text;not null"`
	Answer            string    `gorm:"column:answer;type:text;not null"`
	Keywords          string    `gorm:"column:keywords;type:text"`
	Category          string    `gorm:"column:category"`
	TriggerWords      string    `gorm:"column:trigger_words;type:text"`
	SimilarQuestions  string    `gorm:"column:similar_questions;type:text"`
	Priority          int       `gorm:"column:priority;default:0"`
	Status            string    `gorm:"column:status;default:'enabled'"` // enabled, disabled
	HitCount          int       `gorm:"column:hit_count;default:0"`
	SuccessCount      int       `gorm:"column:success_count;default:0"`
	FeedbackScore     float64   `gorm:"column:feedback_score;default:0.00"`
	CreatedBy         string    `gorm:"column:created_by"`
	UpdatedBy         string    `gorm:"column:updated_by"`
	CreatedAt         time.Time `gorm:"column:created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at"`
}

func (AiKnowledgeBase) TableName() string {
	return "ai_knowledge_base"
}

// customAiKnowledgeBaseModel 自定义AI知识库模型
type customAiKnowledgeBaseModel struct {
	*gorm.DB
	sqlc.CachedConn
	table string
}

// NewAiKnowledgeBaseModel 创建AI知识库模型
func NewAiKnowledgeBaseModel(db *gorm.DB, c cache.CacheConf) AiKnowledgeBaseModel {
	return &customAiKnowledgeBaseModel{
		DB: db,
		CachedConn: sqlc.NewConn(sqlx.NewMysqlFromDB(db.DB(), c)),
		table:      "ai_knowledge_base",
	}
}

// Insert 插入知识条目
func (m *customAiKnowledgeBaseModel) Insert(ctx context.Context, data *AiKnowledgeBase) (sql.Result, error) {
	result := m.DB.WithContext(ctx).Create(data)
	if result.Error != nil {
		return nil, result.Error
	}
	return result, nil
}

// FindOne 根据ID查找知识条目
func (m *customAiKnowledgeBaseModel) FindOne(ctx context.Context, id uint64) (*AiKnowledgeBase, error) {
	var resp AiKnowledgeBase
	err := m.DB.WithContext(ctx).Where("id = ?", id).First(&resp).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &resp, nil
}

// Update 更新知识条目
func (m *customAiKnowledgeBaseModel) Update(ctx context.Context, data *AiKnowledgeBase) error {
	idKey := fmt.Sprintf("%s%d", cacheAiKnowledgeBaseIdPrefix, data.Id)

	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("update %s set question=?,answer=?,keywords=?,category=?,trigger_words=?,similar_questions=?,priority=?,status=?,updated_by=?,updated_at=? where id=?", m.table)
		return conn.ExecCtx(ctx, query, data.Question, data.Answer, data.Keywords, data.Category, data.TriggerWords, data.SimilarQuestions, data.Priority, data.Status, data.UpdatedBy, time.Now(), data.Id)
	}, idKey)

	return err
}

// Delete 删除知识条目
func (m *customAiKnowledgeBaseModel) Delete(ctx context.Context, id uint64) error {
	idKey := fmt.Sprintf("%s%d", cacheAiKnowledgeBaseIdPrefix, id)

	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("delete from %s where id = ?", m.table)
		return conn.ExecCtx(ctx, query, id)
	}, idKey)

	return err
}

// FindEnabledKnowledge 查找启用的知识条目
func (m *customAiKnowledgeBaseModel) FindEnabledKnowledge(ctx context.Context) ([]*AiKnowledgeBase, error) {
	var knowledge []*AiKnowledgeBase

	err := m.DB.WithContext(ctx).Where("status = ?", "enabled").
		Order("priority DESC, hit_count DESC, created_at DESC").
		Find(&knowledge).Error

	if err != nil {
		return nil, err
	}

	return knowledge, nil
}

// FindByCategory 根据分类查找知识条目
func (m *customAiKnowledgeBaseModel) FindByCategory(ctx context.Context, category string) ([]*AiKnowledgeBase, error) {
	var knowledge []*AiKnowledgeBase

	err := m.DB.WithContext(ctx).Where("category = ? AND status = ?", category, "enabled").
		Order("priority DESC, hit_count DESC").
		Find(&knowledge).Error

	if err != nil {
		return nil, err
	}

	return knowledge, nil
}

// SearchByKeywords 根据关键词搜索知识条目
func (m *customAiKnowledgeBaseModel) SearchByKeywords(ctx context.Context, keywords string, limit int) ([]*AiKnowledgeBase, error) {
	var knowledge []*AiKnowledgeBase

	query := m.DB.WithContext(ctx).Where("status = ?", "enabled")

	// 如果有关键词，进行全文搜索
	if keywords != "" {
		query = query.Where("MATCH(keywords, question) AGAINST(? IN NATURAL LANGUAGE MODE)", keywords)
	}

	err := query.Order("priority DESC, hit_count DESC").
		Limit(limit).
		Find(&knowledge).Error

	if err != nil {
		return nil, err
	}

	return knowledge, nil
}

// FindByTriggerWords 根据触发词查找知识条目
func (m *customAiKnowledgeBaseModel) FindByTriggerWords(ctx context.Context, message string) ([]*AiKnowledgeBase, error) {
	var knowledge []*AiKnowledgeBase

	// 查找所有启用的知识条目，然后在应用层匹配触发词
	err := m.DB.WithContext(ctx).Where("status = ?", "enabled").
		Order("priority DESC, hit_count DESC").
		Find(&knowledge).Error

	if err != nil {
		return nil, err
	}

	// 在应用层过滤包含触发词的条目
	var matched []*AiKnowledgeBase
	for _, item := range knowledge {
		if item.TriggerWords != "" && containsTriggerWord(message, item.TriggerWords) {
			matched = append(matched, item)
		}
	}

	return matched, nil
}

// UpdateHitCount 更新命中次数
func (m *customAiKnowledgeBaseModel) UpdateHitCount(ctx context.Context, id uint64) error {
	idKey := fmt.Sprintf("%s%d", cacheAiKnowledgeBaseIdPrefix, id)

	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("update %s set hit_count = hit_count + 1, updated_at = ? where id = ?", m.table)
		return conn.ExecCtx(ctx, query, time.Now(), id)
	}, idKey)

	return err
}

// UpdateFeedbackScore 更新反馈评分
func (m *customAiKnowledgeBaseModel) UpdateFeedbackScore(ctx context.Context, id uint64, score float64) error {
	idKey := fmt.Sprintf("%s%d", cacheAiKnowledgeBaseIdPrefix, id)

	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("update %s set feedback_score = ?, success_count = success_count + 1, updated_at = ? where id = ?", m.table)
		return conn.ExecCtx(ctx, query, score, time.Now(), id)
	}, idKey)

	return err
}

// containsTriggerWord 检查消息是否包含触发词
func containsTriggerWord(message, triggerWords string) bool {
	// 简单的字符串包含检查，实际可以使用更复杂的匹配逻辑
	// 这里可以根据需要实现分词、相似度匹配等
	return strings.Contains(strings.ToLower(message), strings.ToLower(triggerWords))
}
