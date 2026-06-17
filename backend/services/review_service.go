package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"scvg-ops/config"
	"scvg-ops/models"
)

// ChangeListItem 变更列表项
type ChangeListItem struct {
	ID          uint   `json:"id"`
	Type        string `json:"type"`
	TargetPath  string `json:"target_path"`
	Status      string `json:"status"`
	Author      string `json:"author"`
	Reviewer    string `json:"reviewer"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// ListChangesFilter 列表筛选条件
type ListChangesFilter struct {
	Status string
	Type   string
	Author string
}

// ListChanges 查询变更列表
func ListChanges(filter ListChangesFilter) ([]ChangeListItem, error) {
	db := config.DB.Model(&models.PendingChange{})
	if filter.Status != "" {
		db = db.Where("status = ?", filter.Status)
	}
	if filter.Type != "" {
		db = db.Where("type = ?", filter.Type)
	}
	if filter.Author != "" {
		db = db.Where("author = ?", filter.Author)
	}

	var changes []models.PendingChange
	if err := db.Order("updated_at DESC").Find(&changes).Error; err != nil {
		return nil, fmt.Errorf("查询失败: %v", err)
	}

	out := make([]ChangeListItem, 0, len(changes))
	for _, c := range changes {
		out = append(out, ChangeListItem{
			ID:          c.ID,
			Type:        c.Type,
			TargetPath:  c.TargetPath,
			Status:      c.Status,
			Author:      c.Author,
			Reviewer:    c.Reviewer,
			Description: c.Description,
			CreatedAt:   c.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   c.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return out, nil
}

// ChangeDetail 变更详情
type ChangeDetail struct {
	models.PendingChange
	Reviews []models.ChangeReview `json:"reviews"`
}

// GetChange 获取变更详情
func GetChange(id uint) (*ChangeDetail, error) {
	var change models.PendingChange
	if err := config.DB.First(&change, id).Error; err != nil {
		return nil, fmt.Errorf("变更不存在")
	}

	var reviews []models.ChangeReview
	config.DB.Where("change_id = ?", id).Order("created_at DESC").Find(&reviews)

	return &ChangeDetail{PendingChange: change, Reviews: reviews}, nil
}

// DiffPreview diff 预览数据
type DiffPreview struct {
	Original string `json:"original"`
	Modified string `json:"modified"`
}

// GetChangePreview 获取变更预览数据
func GetChangePreview(id uint) (*DiffPreview, error) {
	var change models.PendingChange
	if err := config.DB.First(&change, id).Error; err != nil {
		return nil, fmt.Errorf("变更不存在")
	}
	return &DiffPreview{
		Original: change.Original,
		Modified: change.Modified,
	}, nil
}

// ReviewChange 审核变更（approve/reject）
func ReviewChange(changeID uint, action, reviewer, comment string) error {
	if action != models.ReviewActionApproved && action != models.ReviewActionRejected {
		return fmt.Errorf("无效的审核动作")
	}

	var change models.PendingChange
	if err := config.DB.First(&change, changeID).Error; err != nil {
		return fmt.Errorf("变更不存在")
	}
	if change.Status != models.StatusPendingReview {
		return fmt.Errorf("仅待审核状态可审核，当前状态: %s", change.Status)
	}

	// 记录审核
	review := &models.ChangeReview{
		ChangeID: changeID,
		Reviewer: reviewer,
		Action:   action,
		Comment:  comment,
	}
	if err := config.DB.Create(review).Error; err != nil {
		return fmt.Errorf("记录审核失败: %v", err)
	}

	// 更新变更状态
	toStatus := models.StatusRejected
	if action == models.ReviewActionApproved {
		toStatus = models.StatusApproved
	}
	return updateChangeStatus(changeID, models.StatusPendingReview, toStatus, reviewer)
}

// ApplyChange 应用已批准的变更
func ApplyChange(changeID uint) error {
	var change models.PendingChange
	if err := config.DB.First(&change, changeID).Error; err != nil {
		return fmt.Errorf("变更不存在")
	}
	if change.Status != models.StatusApproved {
		return fmt.Errorf("仅已批准状态可应用，当前状态: %s", change.Status)
	}

	// 解析 metadata 中的 action
	action := "update"
	if change.Metadata != "" {
		var meta map[string]interface{}
		if json.Unmarshal([]byte(change.Metadata), &meta) == nil {
			if a, ok := meta["action"].(string); ok {
				action = a
			}
		}
	}

	// 根据类型和动作应用变更
	switch change.Type {
	case models.ChangeTypeKB:
		if err := applyKBChange(change, action); err != nil {
			return err
		}
	case models.ChangeTypeStyle:
		if err := applyStyleChange(change, action); err != nil {
			return err
		}
	default:
		return fmt.Errorf("未知变更类型: %s", change.Type)
	}

	// 标记为已应用
	return updateChangeStatus(changeID, models.StatusApproved, models.StatusApplied, "")
}

// applyKBChange 应用知识库变更：直接写入 Volume 挂载的 AI-data-source/
func applyKBChange(change models.PendingChange, action string) error {
	kbRoot := config.MainKBPath
	fullPath, err := sanitizePath(kbRoot, change.TargetPath)
	if err != nil {
		return err
	}

	switch action {
	case "delete":
		if err := os.Remove(fullPath); err != nil {
			return fmt.Errorf("删除知识库文件失败: %v", err)
		}
	case "create", "update":
		if err := WriteFile(fullPath, change.Modified); err != nil {
			return err
		}
	default:
		return fmt.Errorf("未知动作: %s", action)
	}

	// 重建图谱缓存（异步可优化）
	go func() {
		_, _ = BuildKBGraph()
	}()

	return nil
}

// applyStyleChange 应用组件样式变更：写回 .vue 源码
// Git push + CI/CD 留待后续阶段
func applyStyleChange(change models.PendingChange, action string) error {
	frontendSrc := filepath.Join(config.MainFrontendPath, "src")
	fullPath, err := sanitizePath(frontendSrc, change.TargetPath)
	if err != nil {
		return err
	}

	if err := WriteFile(fullPath, change.Modified); err != nil {
		return err
	}

	// TODO(后续阶段): git add & commit & push → 触发 CI/CD
	// 当前阶段仅写回源码，需人工触发构建部署
	return nil
}
