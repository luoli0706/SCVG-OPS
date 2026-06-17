package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"scvg-ops/config"
	"scvg-ops/models"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// GraphNode 图谱节点
type GraphNode struct {
	ID           string   `json:"id"`            // 节点路径
	Path         string   `json:"path"`          // 相对路径
	Title        string   `json:"title"`         // 标题
	HeadingLevel int      `json:"heading_level"` // 标题层级
	ParentPath   string   `json:"parent_path"`   // 父节点路径
	IsDir        bool     `json:"is_dir"`
	Tags         []string `json:"tags"`
}

// GraphEdge 图谱关联
type GraphEdge struct {
	Source string `json:"source"` // 源节点路径
	Target string `json:"target"` // 目标节点（标题或路径）
	Type   string `json:"type"`   // link | wikilink
}

// KBGraph 知识图谱数据
type KBGraph struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

// ReadKBNode 读取知识库节点内容
// relPath 为相对 AI-data-source 的路径
func ReadKBNode(relPath string) (string, string, error) {
	content, err := ReadFile(config.MainKBPath, relPath)
	if err != nil {
		return "", "", err
	}
	return content, relPath, nil
}

// BuildKBGraph 扫描知识库目录，构建图谱数据并更新 kb_metadata 缓存
func BuildKBGraph() (*KBGraph, error) {
	root := config.MainKBPath
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return nil, fmt.Errorf("知识库路径不存在: %s", root)
	}

	graph := &KBGraph{
		Nodes: []GraphNode{},
		Edges: []GraphEdge{},
	}

	// 清空旧元数据缓存（重建）
	config.DB.Where("1=1").Delete(&models.KBMetadata{})

	err := filepath.Walk(root, func(absPath string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			return nil
		}
		if !strings.HasSuffix(info.Name(), ".md") {
			return nil
		}

		relPath, _ := filepath.Rel(root, absPath)
		relPath = filepath.ToSlash(relPath)

		// 索引文件不作为独立节点
		if info.Name() == "索引.md" {
			return nil
		}

		data, err := os.ReadFile(absPath)
		if err != nil {
			return nil
		}

		title, level, refs, tags := parseMarkdownMeta(string(data), relPath)
		parentPath := parentOf(relPath)

		node := GraphNode{
			ID:           relPath,
			Path:         relPath,
			Title:        title,
			HeadingLevel: level,
			ParentPath:   parentPath,
			Tags:         tags,
		}
		graph.Nodes = append(graph.Nodes, node)

		// 关联边
		for _, ref := range refs {
			graph.Edges = append(graph.Edges, GraphEdge{
				Source: relPath,
				Target: ref,
				Type:   "link",
			})
		}

		// 缓存元数据
		refsJSON, _ := json.Marshal(refs)
		tagsJSON, _ := json.Marshal(tags)
		meta := &models.KBMetadata{
			Path:         relPath,
			Title:        title,
			HeadingLevel: level,
			ParentPath:   parentPath,
			References:   string(refsJSON),
			Tags:         string(tagsJSON),
		}
		config.DB.Create(meta)

		return nil
	})
	if err != nil {
		return nil, err
	}

	return graph, nil
}

// parseMarkdownMeta 解析 Markdown，提取首个标题、引用和标签
func parseMarkdownMeta(content, relPath string) (title string, level int, refs, tags []string) {
	refs = []string{}
	tags = []string{}

	// 文件名兜底标题
	base := strings.TrimSuffix(filepath.Base(relPath), ".md")

	contentBytes := []byte(content)
	reader := text.NewReader(contentBytes)
	doc := goldmark.New().Parser().Parse(reader)

	level = 0
	title = base

	ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		// 首个标题作为节点标题
		if level == 0 {
			if h, ok := n.(*ast.Heading); ok {
				level = h.Level
				title = strings.TrimSpace(string(n.Text(contentBytes)))
				return ast.WalkContinue, nil
			}
		}

		// 提取链接
		if link, ok := n.(*ast.Link); ok {
			dest := string(link.Destination)
			if dest != "" {
				refs = append(refs, dest)
			}
		}

		return ast.WalkContinue, nil
	})

	// 提取 #标签
	tagRe := regexp.MustCompile(`(?:^|\s)#([^\s#]+)`)
	matches := tagRe.FindAllStringSubmatch(content, -1)
	seen := map[string]bool{}
	for _, m := range matches {
		tag := m[1]
		if !seen[tag] && !strings.HasPrefix(tag, "#") {
			tags = append(tags, tag)
			seen[tag] = true
		}
	}

	return title, level, refs, tags
}

// parentOf 计算父路径
func parentOf(relPath string) string {
	dir := filepath.ToSlash(filepath.Dir(relPath))
	if dir == "." || dir == "" {
		return ""
	}
	return dir
}

// SaveKBDraft 保存知识库修改草稿
func SaveKBDraft(relPath, modified, description, author string) (uint, error) {
	original, _, err := ReadKBNode(relPath)
	if err != nil {
		return 0, err
	}

	change := &models.PendingChange{
		Type:        models.ChangeTypeKB,
		TargetPath:  relPath,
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

// SubmitKBDraft 提交知识库草稿审核
func SubmitKBDraft(changeID uint) error {
	return updateChangeStatus(changeID, models.StatusDraft, models.StatusPendingReview, "")
}

// CreateKBNodeDraft 创建新知识库节点的草稿（original 为空）
func CreateKBNodeDraft(relPath, content, description, author string) (uint, error) {
	change := &models.PendingChange{
		Type:        models.ChangeTypeKB,
		TargetPath:  relPath,
		Original:    "", // 新建节点无原始内容
		Modified:    content,
		Status:      models.StatusDraft,
		Author:      author,
		Description: description,
		Metadata:    `{"action":"create"}`,
	}
	if err := config.DB.Create(change).Error; err != nil {
		return 0, fmt.Errorf("创建草稿失败: %v", err)
	}
	return change.ID, nil
}

// DeleteKBNodeDraft 创建删除知识库节点的草稿
func DeleteKBNodeDraft(relPath, description, author string) (uint, error) {
	original, _, err := ReadKBNode(relPath)
	if err != nil {
		return 0, err
	}
	change := &models.PendingChange{
		Type:        models.ChangeTypeKB,
		TargetPath:  relPath,
		Original:    original,
		Modified:    "", // 删除，modified 为空
		Status:      models.StatusDraft,
		Author:      author,
		Description: description,
		Metadata:    `{"action":"delete"}`,
	}
	if err := config.DB.Create(change).Error; err != nil {
		return 0, fmt.Errorf("创建草稿失败: %v", err)
	}
	return change.ID, nil
}
