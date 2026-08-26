package frontend

import "embed"

// Files 包含无构建依赖的中文运维界面静态资源，由主程序通过 HTTP 提供。
//
//go:embed index.html styles.css app.js
var Files embed.FS
