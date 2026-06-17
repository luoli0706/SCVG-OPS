package models

import "time"

// 审核动作
const (
	ReviewActionApproved = "approved"
	ReviewActionRejected = "rejected"
)

// ChangeReview 审核记录
type ChangeReview struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	ChangeID  uint      `json:"change_id" gorm:"index"`                    // 关联 pending_changes.id
	Reviewer  string    `json:"reviewer" gorm:"size:64"`                   // 审核人 cn
	Action    string    `json:"action" gorm:"size:16"`                     // approved | rejected
	Comment   string    `json:"comment" gorm:"type:text"`                  // 审核意见
	CreatedAt time.Time `json:"created_at"`
}

// TableName 指定表名
func (ChangeReview) TableName() string {
	return "change_reviews"
}
