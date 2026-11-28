// Package htmlx 提供富文本白名单清洗，防止存储型 XSS。
package htmlx

import (
	"net/url"
	"strings"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

var allowedTags = map[string]struct{}{
	"p": {}, "br": {}, "div": {}, "span": {}, "strong": {}, "b": {}, "em": {}, "i": {},
	"u": {}, "s": {}, "del": {}, "ul": {}, "ol": {}, "li": {}, "h1": {}, "h2": {},
	"h3": {}, "h4": {}, "h5": {}, "h6": {}, "blockquote": {}, "pre": {}, "code": {},
	"a": {}, "img": {}, "hr": {}, "table": {}, "thead": {}, "tbody": {}, "tr": {},
	"th": {}, "td": {},
}

var allowedAttrs = map[string]map[string]struct{}{
	"a":   {"href": {}, "title": {}, "target": {}, "rel": {}},
	"img": {"src": {}, "alt": {}, "title": {}, "width": {}, "height": {}},
	"td":  {"colspan": {}, "rowspan": {}},
	"th":  {"colspan": {}, "rowspan": {}},
	"*":   {"class": {}},
}

// Sanitize 清洗 HTML 片段，返回安全的 HTML 字符串。
func Sanitize(input string) string {
	if strings.TrimSpace(input) == "" {
		return ""
	}
	nodes, err := html.ParseFragment(strings.NewReader(input), &html.Node{
		Type:     html.ElementNode,
		Data:     "div",
		DataAtom: atom.Div,
	})
	if err != nil {
		return ""
	}
	root := &html.Node{Type: html.ElementNode, Data: "div"}
	for _, node := range nodes {
		root.AppendChild(node)
	}
	sanitizeChildren(root)
	var b strings.Builder
	for child := root.FirstChild; child != nil; child = child.NextSibling {
		_ = html.Render(&b, child)
	}
	return b.String()
}

func sanitizeChildren(parent *html.Node) {
	for child := parent.FirstChild; child != nil; {
		next := child.NextSibling
		if child.Type == html.ElementNode {
			tag := strings.ToLower(child.Data)
			if _, ok := allowedTags[tag]; !ok {
				parent.RemoveChild(child)
				child = next
				continue
			}
			sanitizeAttrs(child)
			sanitizeChildren(child)
		}
		child = next
	}
}

func sanitizeAttrs(node *html.Node) {
	tag := strings.ToLower(node.Data)
	attrs := make([]html.Attribute, 0, len(node.Attr))
	for _, attr := range node.Attr {
		key := strings.ToLower(attr.Key)
		if strings.HasPrefix(key, "on") || key == "style" {
			continue
		}
		if !attrAllowed(tag, key) {
			continue
		}
		if key == "href" || key == "src" {
			if !safeURL(attr.Val) {
				continue
			}
		}
		if key == "target" && attr.Val != "_blank" {
			continue
		}
		attrs = append(attrs, attr)
	}
	node.Attr = attrs
	if tag == "a" && hasAttr(node, "target", "_blank") {
		filtered := node.Attr[:0]
		for _, attr := range node.Attr {
			if !strings.EqualFold(attr.Key, "rel") {
				filtered = append(filtered, attr)
			}
		}
		node.Attr = append(filtered, html.Attribute{Key: "rel", Val: "noopener noreferrer"})
	}
}

func attrAllowed(tag, key string) bool {
	if _, ok := allowedAttrs["*"][key]; ok {
		return true
	}
	if attrs, ok := allowedAttrs[tag]; ok {
		_, allowed := attrs[key]
		return allowed
	}
	return false
}

func hasAttr(node *html.Node, key, value string) bool {
	for _, attr := range node.Attr {
		if strings.EqualFold(attr.Key, key) && (value == "" || attr.Val == value) {
			return true
		}
	}
	return false
}

func safeURL(raw string) bool {
	value := strings.TrimSpace(raw)
	if value == "" {
		return false
	}
	if strings.HasPrefix(value, "/") || strings.HasPrefix(value, "./") || strings.HasPrefix(value, "../") || strings.HasPrefix(value, "#") {
		return true
	}
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	switch strings.ToLower(parsed.Scheme) {
	case "http", "https", "mailto", "tel":
		return true
	default:
		return false
	}
}
