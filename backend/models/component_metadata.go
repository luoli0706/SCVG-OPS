package models

import "time"

// 组件分类
const (
	CategoryComponent = "component" // frontend/src/components/
	CategoryView      = "view"      // frontend/src/views/
)

// ComponentMetadata 组件元数据缓存
// 对应主站 frontend 下的每个 Vue SFC 文件
type ComponentMetadata struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Path         string    `json:"path" gorm:"uniqueIndex;size:512"`        // 相对路径（相对 frontend/src/）
	Name         string    `json:"name" gorm:"index;size:128"`              // 组件名（文件名去 .vue）
	Props        string    `json:"props" gorm:"type:text"`                  // JSON: props 定义
	CSSVariables string    `json:"css_variables" gorm:"type:text"`          // JSON: 使用的 CSS 变量列表
	Category     string    `json:"category" gorm:"index;size:16"`           // component | view
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName 指定表名
func (ComponentMetadata) TableName() string {
	return "component_metadata"
}
