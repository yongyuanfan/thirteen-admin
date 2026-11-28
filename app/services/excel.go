package services

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"
)

// WriteCSV 写出 CSV 下载（兼容前端 blob 下载）。
func WriteCSV(ctx *gin.Context, filename string, headers []string, rows [][]string) {
	var buf bytes.Buffer
	// UTF-8 BOM，便于 Excel 打开
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(&buf)
	_ = w.Write(headers)
	for _, row := range rows {
		safe := make([]string, len(row))
		for i, cell := range row {
			safe[i] = csvSafe(cell)
		}
		_ = w.Write(safe)
	}
	w.Flush()

	name := filename
	if name == "" {
		name = "export.csv"
	}
	ctx.Header("Content-Type", "application/vnd.ms-excel;charset=utf-8")
	ctx.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.QueryEscape(name)))
	ctx.Header("download-filename", url.QueryEscape(name))
	ctx.Data(200, "application/vnd.ms-excel;charset=utf-8", buf.Bytes())
}

// csvSafe 防止 Excel 把单元格内容当作公式执行（CSV 公式注入）。
func csvSafe(value string) string {
	trimmed := strings.TrimLeft(value, " \t\r\n")
	if trimmed == "" {
		return value
	}
	switch trimmed[0] {
	case '=', '+', '-', '@':
		return "'" + value
	default:
		return value
	}
}
