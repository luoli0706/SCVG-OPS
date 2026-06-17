package services

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"scvg-ops/config"
	"scvg-ops/models"
)

// FileNode 文件树节点
type FileNode struct {
	Name     string     `json:"name"`
	Path     string     `json:"path"`
	IsDir    bool       `json:"isDir"`
	Children []FileNode `json:"children,omitempty"`
}

// sanitizePath 确保 path 在 root 内，防止路径穿越
func sanitizePath(root, rawPath string) (string, error) {
	clean := filepath.Clean(rawPath)
	clean = strings.TrimPrefix(clean, "/")
	clean = strings.TrimPrefix(clean, "\\")
	fullPath := filepath.Join(root, clean)

	absRoot, _ := filepath.Abs(root)
	absPath, _ := filepath.Abs(fullPath)

	if !strings.HasPrefix(absPath, absRoot) {
		return "", fmt.Errorf("路径超出允许范围")
	}
	return absPath, nil
}

// ReadFile 读取文件内容
func ReadFile(basePath, relPath string) (string, error) {
	fullPath, err := sanitizePath(basePath, relPath)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(fullPath)
	if err != nil {
		return "", fmt.Errorf("文件不存在")
	}
	if info.IsDir() {
		return "", fmt.Errorf("不能读取目录")
	}

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return "", fmt.Errorf("读取失败")
	}
	return string(data), nil
}

// ListKBTree 构建知识库文件树
func ListKBTree() ([]FileNode, error) {
	root := config.MainKBPath
	if _, err := os.Stat(root); os.IsNotExist(err) {
		return nil, fmt.Errorf("知识库路径不存在: %s", root)
	}
	return buildTree(root, "")
}

func buildTree(root, prefix string) ([]FileNode, error) {
	dir := root
	if prefix != "" {
		dir = filepath.Join(root, prefix)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var nodes []FileNode
	for _, entry := range entries {
		relPath := entry.Name()
		if prefix != "" {
			relPath = prefix + "/" + entry.Name()
		}

		if entry.IsDir() {
			children, err := buildTree(root, relPath)
			if err != nil {
				continue
			}
			nodes = append(nodes, FileNode{
				Name:     entry.Name(),
				Path:     relPath,
				IsDir:    true,
				Children: children,
			})
		} else if strings.HasSuffix(entry.Name(), ".md") {
			nodes = append(nodes, FileNode{
				Name:  entry.Name(),
				Path:  relPath,
				IsDir: false,
			})
		}
	}

	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].IsDir != nodes[j].IsDir {
			return nodes[i].IsDir
		}
		return nodes[i].Name < nodes[j].Name
	})

	return nodes, nil
}

// ComponentInfo 组件信息
type ComponentInfo struct {
	Name     string `json:"name"`
	Path     string `json:"path"`      // 相对 frontend/src/ 的路径
	Category string `json:"category"`  // component | view
	FullPath string `json:"full_path"` // 绝对路径
}

// ListComponents 扫描主站前端组件目录
func ListComponents() ([]ComponentInfo, error) {
	frontendSrc := filepath.Join(config.MainFrontendPath, "src")
	if _, err := os.Stat(frontendSrc); os.IsNotExist(err) {
		return nil, fmt.Errorf("前端源码路径不存在: %s", frontendSrc)
	}

	var components []ComponentInfo

	// 扫描 components/ 目录
	compDir := filepath.Join(frontendSrc, "components")
	if comps, err := scanVueDir(compDir, "components", models.CategoryComponent); err == nil {
		components = append(components, comps...)
	}

	// 扫描 views/ 目录
	viewDir := filepath.Join(frontendSrc, "views")
	if views, err := scanVueDir(viewDir, "views", models.CategoryView); err == nil {
		components = append(components, views...)
	}

	sort.Slice(components, func(i, j int) bool {
		if components[i].Category != components[j].Category {
			return components[i].Category < components[j].Category
		}
		return components[i].Name < components[j].Name
	})

	return components, nil
}

// scanVueDir 递归扫描目录下的 .vue 文件
func scanVueDir(absDir, relDir, category string) ([]ComponentInfo, error) {
	var out []ComponentInfo
	entries, err := os.ReadDir(absDir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		absPath := filepath.Join(absDir, entry.Name())
		relPath := filepath.Join(relDir, entry.Name())
		// 统一为正斜杠
		relPath = filepath.ToSlash(relPath)

		if entry.IsDir() {
			sub, err := scanVueDir(absPath, relPath, category)
			if err == nil {
				out = append(out, sub...)
			}
		} else if strings.HasSuffix(entry.Name(), ".vue") {
			name := strings.TrimSuffix(entry.Name(), ".vue")
			out = append(out, ComponentInfo{
				Name:     name,
				Path:     relPath,
				Category: category,
				FullPath: absPath,
			})
		}
	}
	return out, nil
}

// ResolveComponentPath 根据组件名查找其文件路径
func ResolveComponentPath(name string) (ComponentInfo, error) {
	components, err := ListComponents()
	if err != nil {
		return ComponentInfo{}, err
	}
	for _, c := range components {
		if c.Name == name {
			return c, nil
		}
	}
	return ComponentInfo{}, fmt.Errorf("组件不存在: %s", name)
}

// WriteFile 写入文件（用于应用变更）
func WriteFile(absPath, content string) error {
	parentDir := filepath.Dir(absPath)
	if err := os.MkdirAll(parentDir, 0755); err != nil {
		return fmt.Errorf("创建目录失败: %v", err)
	}
	if err := os.WriteFile(absPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("写入失败: %v", err)
	}
	return nil
}
