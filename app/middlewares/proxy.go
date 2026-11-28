package middlewares

import (
	"net"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

var trustedNets []*net.IPNet

// SetTrustedProxyNets 记录可透传转发头的代理网段。空列表表示不信任任何代理。
func SetTrustedProxyNets(values []string) {
	nets := make([]*net.IPNet, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if !strings.Contains(value, "/") {
			ip := net.ParseIP(value)
			if ip == nil {
				continue
			}
			bits := 32
			if ip.To4() == nil {
				bits = 128
			}
			value = value + "/" + itoa(bits)
		}
		_, network, err := net.ParseCIDR(value)
		if err != nil {
			continue
		}
		nets = append(nets, network)
	}
	trustedNets = nets
}

// RequestIsHTTPS 仅在直连 TLS，或来源是可信代理且声明 https 时返回 true。
func RequestIsHTTPS(c *gin.Context) bool {
	if c.Request.TLS != nil {
		return true
	}
	if !peerTrusted(c.Request) {
		return false
	}
	return strings.EqualFold(c.GetHeader("X-Forwarded-Proto"), "https")
}

func peerTrusted(r *http.Request) bool {
	if len(trustedNets) == 0 || r == nil {
		return false
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	for _, network := range trustedNets {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
