package httpapi

// fallbackHTML 在内嵌资源不可用时兜底返回的极简页面。
const fallbackHTML = `<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>schemavault</title>
<style>body{font-family:ui-sans-serif,system-ui;margin:32px;background:#0f172a;color:#e2e8f0}
h1{font-size:22px}a{color:#7dd3fc}</style></head>
<body><h1>schemavault 运维页</h1>
<p><a href="/health">health</a> · <a href="/v1/subjects">subjects</a> · <a href="/v1/compat">compat</a></p>
</body></html>`

// endpointDoc 用于运维页与文档展示的接口说明。
var endpointDoc = []struct {
	Method string
	Path   string
	Desc   string
}{
	{"GET", "/health", "健康概要"},
	{"POST", "/v1/subjects", "登记版本"},
	{"GET", "/v1/subjects?subject=X", "列出版本"},
	{"POST", "/v1/compat", "兼容检查"},
	{"GET", "/v1/versions?subject=X&version=N", "读取版本"},
}
