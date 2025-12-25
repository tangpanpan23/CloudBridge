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

var _ CfgRouteRuleModel = (*customCfgRouteRuleModel)(nil)

var (
	cacheCfgRouteRuleIdPrefix = "cache:cloudbridge:cfgRouteRule:id:"
)

// CfgRouteRuleModel 路由规则模型接口
type CfgRouteRuleModel interface {
	Insert(ctx context.Context, data *CfgRouteRule) (sql.Result, error)
	FindOne(ctx context.Context, id uint64) (*CfgRouteRule, error)
	Update(ctx context.Context, data *CfgRouteRule) error
	Delete(ctx context.Context, id uint64) error
	FindEnabledRules(ctx context.Context) ([]*CfgRouteRule, error)
	FindByType(ctx context.Context, ruleType string) ([]*CfgRouteRule, error)
	FindByPriority(ctx context.Context, minPriority int) ([]*CfgRouteRule, error)
}

// CfgRouteRule 路由规则配置表
type CfgRouteRule struct {
	Id          uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	RuleName    string    `gorm:"column:rule_name;not null"`
	RuleType    string    `gorm:"column:rule_type;default:'keyword'"` // keyword, time, customer, priority
	Priority    int       `gorm:"column:priority;default:0"`
	Conditions  string    `gorm:"column:conditions;type:json;not null"` // JSON格式的匹配条件
	Actions     string    `gorm:"column:actions;type:json;not null"`    // JSON格式的执行动作
	Status      string    `gorm:"column:status;default:'enabled'"`      // enabled, disabled
	Description string    `gorm:"column:description;type:text"`
	CreatedBy   string    `gorm:"column:created_by"`
	UpdatedBy   string    `gorm:"column:updated_by"`
	CreatedAt   time.Time `gorm:"column:created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at"`
}

func (CfgRouteRule) TableName() string {
	return "cfg_route_rule"
}

// customCfgRouteRuleModel 自定义路由规则模型
type customCfgRouteRuleModel struct {
	*gorm.DB
	sqlc.CachedConn
	table string
}

// NewCfgRouteRuleModel 创建路由规则模型
func NewCfgRouteRuleModel(db *gorm.DB, c cache.CacheConf) CfgRouteRuleModel {
	return &customCfgRouteRuleModel{
		DB: db,
		CachedConn: sqlc.NewConn(sqlx.NewMysqlFromDB(db.DB(), c)),
		table:      "cfg_route_rule",
	}
}

// Insert 插入路由规则
func (m *customCfgRouteRuleModel) Insert(ctx context.Context, data *CfgRouteRule) (sql.Result, error) {
	result := m.DB.WithContext(ctx).Create(data)
	if result.Error != nil {
		return nil, result.Error
	}
	return result, nil
}

// FindOne 根据ID查找路由规则
func (m *customCfgRouteRuleModel) FindOne(ctx context.Context, id uint64) (*CfgRouteRule, error) {
	var resp CfgRouteRule
	err := m.DB.WithContext(ctx).Where("id = ?", id).First(&resp).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &resp, nil
}

// Update 更新路由规则
func (m *customCfgRouteRuleModel) Update(ctx context.Context, data *CfgRouteRule) error {
	idKey := fmt.Sprintf("%s%d", cacheCfgRouteRuleIdPrefix, data.Id)

	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("update %s set rule_name=?,rule_type=?,priority=?,conditions=?,actions=?,status=?,description=?,updated_by=?,updated_at=? where id=?", m.table)
		return conn.ExecCtx(ctx, query, data.RuleName, data.RuleType, data.Priority, data.Conditions, data.Actions, data.Status, data.Description, data.UpdatedBy, time.Now(), data.Id)
	}, idKey)

	return err
}

// Delete 删除路由规则
func (m *customCfgRouteRuleModel) Delete(ctx context.Context, id uint64) error {
	idKey := fmt.Sprintf("%s%d", cacheCfgRouteRuleIdPrefix, id)

	_, err := m.ExecCtx(ctx, func(ctx context.Context, conn sqlx.SqlConn) (result sql.Result, err error) {
		query := fmt.Sprintf("delete from %s where id = ?", m.table)
		return conn.ExecCtx(ctx, query, id)
	}, idKey)

	return err
}

// FindEnabledRules 查找启用的规则
func (m *customCfgRouteRuleModel) FindEnabledRules(ctx context.Context) ([]*CfgRouteRule, error) {
	var rules []*CfgRouteRule

	err := m.DB.WithContext(ctx).Where("status = ?", "enabled").
		Order("priority DESC, created_at DESC").
		Find(&rules).Error

	if err != nil {
		return nil, err
	}

	return rules, nil
}

// FindByType 根据类型查找规则
func (m *customCfgRouteRuleModel) FindByType(ctx context.Context, ruleType string) ([]*CfgRouteRule, error) {
	var rules []*CfgRouteRule

	err := m.DB.WithContext(ctx).Where("rule_type = ? AND status = ?", ruleType, "enabled").
		Order("priority DESC, created_at DESC").
		Find(&rules).Error

	if err != nil {
		return nil, err
	}

	return rules, nil
}

// FindByPriority 根据优先级查找规则
func (m *customCfgRouteRuleModel) FindByPriority(ctx context.Context, minPriority int) ([]*CfgRouteRule, error) {
	var rules []*CfgRouteRule

	err := m.DB.WithContext(ctx).Where("priority >= ? AND status = ?", minPriority, "enabled").
		Order("priority DESC, created_at DESC").
		Find(&rules).Error

	if err != nil {
		return nil, err
	}

	return rules, nil
}
