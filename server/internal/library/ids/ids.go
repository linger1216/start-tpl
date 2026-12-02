// Package ids 生成与旧库一致的 nanoid(21 位 URL 安全字符)。
package ids

import gonanoid "github.com/matoous/go-nanoid/v2"

// New 生成 21 位业务主键。
func New() string {
	return gonanoid.Must()
}
