package models

import "time"

// 变更类型
const (
	ChangeTypeStyle = "style" // Vue 组件样式变更
	ChangeTypeKB    = "kb"    // 知识库内容变更
)

// 变更状态流转：draft → pending_review → approved/rejected → applied
const (
	StatusDraft         = "draft"
	StatusPendingReview = "pending_review"
	StatusApproved      = "approved"
	StatusRejected      = "rejected"
	StatusApplied       = "applied"
)

// PendingChange 待审核变更草稿
type PendingChange struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Type        string    `json:"type" gorm:"index;size:16"`                          // style | kb
	TargetPath  string    `json:"target_path" gorm:"index;size:512"`                  // 目标文件路径
	Original    string    `json:"original" gorm:"type:text"`                          // 原始内容
	Modified    string    `json:"modified" gorm:"type:text"`                          // 修改后内容
	Status      string    `json:"status" gorm:"index;size:32;default:draft"`          // 变更状态
	Author      string    `json:"author" gorm:"index;size:64"`                        // 操作者 cn 或 ai-视小姬
	Reviewer    string    `json:"reviewer" gorm:"size:64"`                            // 审核人
	Description string    `json:"description" gorm:"type:text"`                       // 变更说明
	Metadata    string    `json:"metadata" gorm:"type:text"`                          // JSON: 关联影响等
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	AppliedAt   *time.Time `json:"applied_at"`                                         // 应用时间
}

// TableName 指定表名
func (PendingChange) TableName() string {
	return "pending_changes"
}
