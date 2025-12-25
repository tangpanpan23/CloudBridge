package logic

import (
	"context"
	"fmt"
	"strings"

	"cloudbridge/app/model"
	"cloudbridge/app/rpc/ai"
	"cloudbridge/app/rpc/ai/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GenerateReplyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGenerateReplyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GenerateReplyLogic {
	return &GenerateReplyLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GenerateReplyLogic) GenerateReply(in *ai.GenerateReplyReq) (*ai.GenerateReplyResp, error) {
	// 获取知识库匹配
	knowledge, err := l.findMatchingKnowledge(in.MessageContent)
	if err != nil {
		l.Errorf("查找知识库失败: %v", err)
		// 继续使用AI生成
	}

	var replyContent string
	var confidence int32 = 50 // 默认置信度

	// 如果找到知识库匹配，使用知识库答案
	if knowledge != nil {
		replyContent = knowledge.Answer
		confidence = 90

		// 更新命中次数
		go func() {
			_ = l.svcCtx.KnowledgeBaseModel.UpdateHitCount(context.Background(), knowledge.Id)
		}()
	} else {
		// 调用AI生成回复
		reply, err := l.svcCtx.AIClient.GenerateReply(in.ConversationId, in.CustomerId, in.MessageContent, in.History)
		if err != nil {
			return &ai.GenerateReplyResp{
				Code:    500,
				Message: "AI生成回复失败",
			}, nil
		}

		replyContent = reply.Content
		confidence = int32(reply.Confidence * 100)
	}

	// 检查是否需要转人工
	needTransfer := l.shouldTransferToHuman(in.MessageContent, replyContent)

	return &ai.GenerateReplyResp{
		Code:    200,
		Message: "success",
		Data: &ai.ReplyData{
			ReplyContent: replyContent,
			ReplyType:    "text",
			NeedTransfer: needTransfer,
			Confidence:   confidence,
		},
	}, nil
}

// findMatchingKnowledge 查找匹配的知识库条目
func (l *GenerateReplyLogic) findMatchingKnowledge(message string) (*model.AiKnowledgeBase, error) {
	// 获取所有启用的知识条目
	knowledgeList, err := l.svcCtx.KnowledgeBaseModel.FindEnabledKnowledge(l.ctx)
	if err != nil {
		return nil, err
	}

	// 查找触发词匹配
	message = strings.ToLower(message)
	for _, knowledge := range knowledgeList {
		if knowledge.TriggerWords != "" {
			triggerWords := strings.Split(knowledge.TriggerWords, ",")
			for _, triggerWord := range triggerWords {
				triggerWord = strings.TrimSpace(strings.ToLower(triggerWord))
				if strings.Contains(message, triggerWord) {
					return knowledge, nil
				}
			}
		}
	}

	// 关键词搜索
	matched, err := l.svcCtx.KnowledgeBaseModel.SearchByKeywords(l.ctx, message, 5)
	if err != nil {
		return nil, err
	}

	if len(matched) > 0 {
		return matched[0], nil
	}

	return nil, nil
}

// shouldTransferToHuman 判断是否需要转人工
func (l *GenerateReplyLogic) shouldTransferToHuman(message, reply string) bool {
	// 转人工关键词
	transferKeywords := []string{"人工", "转接", "客服", "帮助", "投诉", "不满"}

	message = strings.ToLower(message)
	for _, keyword := range transferKeywords {
		if strings.Contains(message, keyword) {
			return true
		}
	}

	// 如果AI回复包含不确定性词语，也转人工
	uncertainWords := []string{"抱歉", "不清楚", "无法", "建议咨询", "请联系"]
	reply = strings.ToLower(reply)
	for _, word := range uncertainWords {
		if strings.Contains(reply, word) {
			return true
		}
	}

	return false
}
