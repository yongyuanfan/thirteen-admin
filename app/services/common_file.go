package services

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"thirteen-admin/internal/utils/pathx"
)

const MaxUploadSize = 10 << 20

var allowedUploadExt = map[string]string{
	".jpg":  "image",
	".jpeg": "image",
	".png":  "image",
	".gif":  "image",
	".webp": "image",
	".pdf":  "pdf",
	".docx": "zip",
	".xlsx": "zip",
	".pptx": "zip",
	".zip":  "zip",
	".txt":  "text",
	".csv":  "text",
}

// FileService 本地文件上传下载。
type FileService struct {
	root string
}

// NewFileService 创建文件服务，根目录为项目下 profile。
func NewFileService() *FileService {
	root := filepath.Join(pathx.ResolveProjectRoot(), "profile")
	_ = os.MkdirAll(filepath.Join(root, "upload"), 0o755)
	return &FileService{root: root}
}

// SaveUpload 保存上传文件，返回相对路径与访问 URL 路径。
// 服务端校验扩展名、文件头与大小，不能依赖前端校验。
func (s *FileService) SaveUpload(filename string, size int64, r io.Reader) (fileName, newFileName, urlPath string, err error) {
	if size > MaxUploadSize {
		return "", "", "", fmt.Errorf("文件大小不能超过 %dMB", MaxUploadSize/1024/1024)
	}
	ext := strings.ToLower(filepath.Ext(filename))
	kind, ok := allowedUploadExt[ext]
	if !ok {
		return "", "", "", fmt.Errorf("不支持的文件类型: %s", ext)
	}
	reader := bufio.NewReader(r)
	head, err := reader.Peek(512)
	if err != nil && err != io.EOF && err != bufio.ErrBufferFull {
		return "", "", "", err
	}
	if err := validateUploadHead(kind, head); err != nil {
		return "", "", "", err
	}
	randBytes := make([]byte, 16)
	if _, err := rand.Read(randBytes); err != nil {
		return "", "", "", err
	}
	newFileName = hex.EncodeToString(randBytes) + ext
	relDir := filepath.Join("upload", time.Now().Format("2006/01/02"))
	absDir := filepath.Join(s.root, relDir)
	if err = os.MkdirAll(absDir, 0o755); err != nil {
		return "", "", "", err
	}
	absPath := filepath.Join(absDir, newFileName)
	f, err := os.Create(absPath)
	if err != nil {
		return "", "", "", err
	}
	defer f.Close()
	written, err := io.Copy(f, io.LimitReader(io.MultiReader(bytes.NewReader(head), reader), MaxUploadSize+1))
	if err != nil {
		return "", "", "", err
	}
	if written > MaxUploadSize {
		_ = os.Remove(absPath)
		return "", "", "", fmt.Errorf("文件大小不能超过 %dMB", MaxUploadSize/1024/1024)
	}
	fileName = filepath.ToSlash(filepath.Join("/profile", relDir, newFileName))
	urlPath = fileName
	return fileName, newFileName, urlPath, nil
}

func validateUploadHead(kind string, head []byte) error {
	contentType := strings.ToLower(http.DetectContentType(head))
	switch kind {
	case "image":
		if !strings.HasPrefix(contentType, "image/") {
			return fmt.Errorf("图片文件内容与扩展名不匹配")
		}
	case "pdf":
		if !bytes.HasPrefix(head, []byte("%PDF-")) {
			return fmt.Errorf("PDF 文件内容不合法")
		}
	case "zip":
		if len(head) < 4 || !bytes.Equal(head[:4], []byte{'P', 'K', 0x03, 0x04}) {
			return fmt.Errorf("压缩包/Office 文件内容不合法")
		}
	case "text":
		if !strings.HasPrefix(contentType, "text/") && contentType != "application/octet-stream" {
			return fmt.Errorf("文本文件内容不合法")
		}
	}
	return nil
}

// Resolve 解析可下载路径（防目录穿越）。
func (s *FileService) Resolve(name string) (string, error) {
	name = strings.TrimPrefix(name, "/profile/")
	name = strings.TrimPrefix(name, "profile/")
	abs := filepath.Join(s.root, filepath.Clean(name))
	if !pathx.IsUnderRoot(s.root, abs) {
		return "", fmt.Errorf("非法路径")
	}
	return abs, nil
}

// Root 返回文件根目录。
func (s *FileService) Root() string { return s.root }
