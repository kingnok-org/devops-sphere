//go:build ext

package main

import (
	"devops-sphere/backend/ext"
	"devops-sphere/backend/internal/extension"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/crypto"
	"devops-sphere/backend/pkg/jwt"
)

// buildExtension 装配扩展模块。
// 编译命令：go build -tags ext ./cmd/server
func buildExtension(repo *repository.Repository, cipher *crypto.Cipher, jwtMgr *jwt.Manager) extension.Extension {
	return ext.New(repo, cipher, jwtMgr)
}
