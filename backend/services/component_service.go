package services

import (
	"fmt"
	"path/filepath"
	"regexp"

	"scvg-ops/config"
	"scvg-ops/models"

	"gorm.io/gorm"
)

var scriptRegexp = regexp.MustCompile(`(?i)<script[^>]*>[\s\S]*?</script>`)

func extractScript(content string) string {
	return scriptRegexp.FindString(content)
}

// ComponentListItem 组件列表项
type ComponentListItem struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Category string `json:"category"`
}

// ListComponentList 返回组件列表
func ListComponentList() ([]ComponentListItem, error) {
	comps, err := ListComponents()
	if err != nil {
		return nil, err
	}
	out := make([]ComponentListItem, 0, len(comps))
	for _, c := range comps {
		out = append(out, ComponentListItem{
			Name:     c.Name,
			Path:     c.Path,
			Category: c.Category,
		})
	}
	return out, nil
}

// ReadComponentSource 读取组件源码
func ReadComponentSource(name string) (string, string, error) {
	info, err := ResolveComponentPath(name)
	if err != nil {
		return "", "", err
	}
	content, err := ReadFile(config.MainFrontendPath, filepath.Join("src", info.Path))
	if err != nil {
		return "", "", err
	}
	return content, info.Path, nil
}

// SaveComponentDraft 保存组件样式修改草稿
// 返回创建的 PendingChange.ID
func SaveComponentDraft(name, modified, description, author string) (uint, error) {
	// 读取当前磁盘内容作为 original
	original, _, err := ReadComponentSource(name)
	if err != nil {
		return 0, err
	}

	// 校验 script 内容是否发生改变
	if extractScript(original) != extractScript(modified) {
		return 0, fmt.Errorf("禁止修改组件中的 script 脚本内容")
	}

	info, err := ResolveComponentPath(name)
	if err != nil {
		return 0, err
	}

	change := &models.PendingChange{
		Type:        models.ChangeTypeStyle,
		TargetPath:  info.Path,
		Original:    original,
		Modified:    modified,
		Status:      models.StatusDraft,
		Author:      author,
		Description: description,
	}

	if err := config.DB.Create(change).Error; err != nil {
		return 0, fmt.Errorf("创建草稿失败: %v", err)
	}
	return change.ID, nil
}

// SubmitComponentDraft 将草稿提交审核
// 仅允许提交 draft 状态的变更
func SubmitComponentDraft(changeID uint) error {
	return updateChangeStatus(changeID, models.StatusDraft, models.StatusPendingReview, "")
}

// updateChangeStatus 通用状态流转，校验前置状态
func updateChangeStatus(changeID uint, fromStatus, toStatus, reviewer string) error {
	db := config.DB
	var change models.PendingChange
	if err := db.First(&change, changeID).Error; err != nil {
		return fmt.Errorf("变更不存在")
	}
	if change.Status != fromStatus {
		return fmt.Errorf("当前状态 %s 不允许此操作", change.Status)
	}

	updates := map[string]interface{}{
		"status": toStatus,
	}
	if reviewer != "" {
		updates["reviewer"] = reviewer
	}
	if toStatus == models.StatusApplied {
		updates["applied_at"] = gorm.Expr("CURRENT_TIMESTAMP")
	}

	if err := db.Model(&change).Updates(updates).Error; err != nil {
		return fmt.Errorf("状态更新失败: %v", err)
	}
	return nil
}
