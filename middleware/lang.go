package middleware

import (
	"strings"

	"github.com/gogf/gf/v2/i18n/gi18n"
	"github.com/gogf/gf/v2/net/ghttp"
)

// MultiLangRegister 按客户端首选语言设置请求上下文，默认使用英文。
func MultiLangRegister(r *ghttp.Request) {
	first, _, _ := strings.Cut(r.Header.Get("Accept-Language"), ",")
	lang := strings.TrimSpace(first)
	serverLang := "en"
	if strings.EqualFold(lang, "zh") || strings.EqualFold(lang, "zh-CN") {
		serverLang = "zh-CN"
	}
	r.SetCtx(gi18n.WithLanguage(r.Context(), serverLang))
	r.Middleware.Next()
}
