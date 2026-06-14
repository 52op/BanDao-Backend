package db

import (
	"database/sql"
	"fmt"
)

// SeedCategories 插入默认分类
func SeedCategories(db *sql.DB) error {
	categories := []struct {
		slug      string
		name      string
		sortOrder int
	}{
		{"document", "文档工具", 0},
		{"image", "图片处理", 1},
		{"developer", "开发工具", 2},
		{"utility", "实用工具", 3},
	}

	for _, c := range categories {
		_, err := db.Exec(
			`INSERT OR IGNORE INTO categories (slug, name, sort_order) VALUES (?, ?, ?)`,
			c.slug, c.name, c.sortOrder,
		)
		if err != nil {
			return fmt.Errorf("插入分类 %s 失败: %w", c.slug, err)
		}
	}
	return nil
}

// SeedTools 插入默认工具
func SeedTools(db *sql.DB) error {
	tools := []struct {
		slug        string
		name        string
		description string
		icon        string
		category    string
		sortOrder   int
		needsUnlock bool
		processor   string
	}{
		{"pdf-split", "PDF 拆分提取", "选择页面，秒级拆分下载新 PDF", "FileText", "document", 0, false, "frontend"},
		{"image-compress", "图片压缩", "智能压缩图片，支持格式转换", "Image", "image", 1, true, "frontend"},
		{"text-cleaner", "文本助手", "文本去重、格式化、对比", "FileEdit", "developer", 2, false, "frontend"},
		{"watermark", "隐私水印", "证件照加水印，隐私保护", "Shield", "image", 3, false, "frontend"},
		{"svg-convert", "SVG 转图片", "SVG 转 PNG / JPG / WebP，支持倍率缩放", "FileImage", "image", 4, false, "frontend"},
		{"qr-code", "二维码生成器", "文本、链接转二维码，支持批量下载", "QrCode", "utility", 5, false, "frontend"},
		{"json-formatter", "JSON 格式化", "格式化、压缩、语法检查", "Code2", "developer", 6, false, "frontend"},
		{"markdown-preview", "Markdown 预览", "实时预览 Markdown，支持导出 HTML", "FileCode", "document", 7, false, "frontend"},
		{"pdf-merge", "PDF 合并", "多个 PDF 文件合并为一个", "FileText", "document", 8, false, "frontend"},
		{"image-crop", "图片裁剪", "裁剪、调整图片尺寸，支持批量下载", "Crop", "image", 9, false, "frontend"},
		{"pdf-to-word", "PDF 转 Word", "将 PDF 文件转换为 Word 文档，支持 DOCX/DOC", "FileText", "document", 10, false, "go"},
		{"word-to-pdf", "Word 转 PDF", "将 Word 文档转换为 PDF 文件", "FileText", "document", 11, false, "go"},
		{"excel-to-pdf", "Excel 转 PDF", "将 Excel 表格转换为 PDF 文件", "FileText", "document", 12, false, "go"},
		{"ppt-to-pdf", "PPT 转 PDF", "将 PowerPoint 演示文稿转换为 PDF", "FileText", "document", 13, false, "go"},
		{"format-convert", "格式转换", "支持 PDF/Word/Excel/PPT/HTML/RTF 等格式互转", "FileCode", "document", 14, false, "go"},
	}

	for _, t := range tools {
		unlock := 0
		if t.needsUnlock {
			unlock = 1
		}
		_, err := db.Exec(
			`INSERT OR IGNORE INTO tools (slug, name, description, icon, category_slug, sort_order, needs_unlock, processor)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			t.slug, t.name, t.description, t.icon, t.category, t.sortOrder, unlock, t.processor,
		)
		if err != nil {
			return fmt.Errorf("插入工具 %s 失败: %w", t.slug, err)
		}
	}
	return nil
}

// SeedSettings 插入默认站点设置
func SeedSettings(db *sql.DB) error {
	settings := []struct {
		key   string
		value string
	}{
		{"site_name", "办到"},
		{"site_description", "免费在线办公工具"},
		{"site_keywords", "办公,工具,PDF,图片,在线"},
	}

	for _, s := range settings {
		_, err := db.Exec(
			`INSERT OR IGNORE INTO site_settings (key, value) VALUES (?, ?)`,
			s.key, s.value,
		)
		if err != nil {
			return fmt.Errorf("插入设置 %s 失败: %w", s.key, err)
		}
	}
	return nil
}
