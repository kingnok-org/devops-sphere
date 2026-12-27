//go:build !ext

package main

import (
	"devops-sphere/backend/internal/extension"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/crypto"
	"devops-sphere/backend/pkg/jwt"
)

// buildExtension 未启用扩展模块时返回空实现。
func buildExtension(_ *repository.Repository, _ *crypto.Cipher, _ *jwt.Manager) extension.Extension {
	return extension.Noop()
}
