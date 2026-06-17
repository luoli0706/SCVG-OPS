package models

import "time"

// KBMetadata 知识库元数据缓存
// 对应 AI-data-source 下的每个 Markdown 文件
type KBMetadata struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Path         string    `json:"path" gorm:"uniqueIndex;size:512"`        // 相对路径（不含 AI-data-source 前缀）
	Title        string    `json:"title" gorm:"size:256"`                   // 标题（Markdown 首个 # 提取）
	HeadingLevel int       `json:"heading_level"`                            // 标题层级（1-4）
	ParentPath   string    `json:"parent_path" gorm:"index;size:512"`       // 父节点路径
	References   string    `json:"references" gorm:"type:text"`             // JSON: 引用的其他节点路径列表
	Tags         string    `json:"tags" gorm:"type:text"`                   // JSON: 标签列表
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName 指定表名
func (KBMetadata) TableName() string {
	return "kb_metadata"
}
