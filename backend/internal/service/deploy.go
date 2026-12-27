package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"devops-sphere/backend/internal/model"
	"devops-sphere/backend/internal/repository"
	"devops-sphere/backend/pkg/errs"
)

// ArtifactService 制品管理
type ArtifactService struct {
	repo *repository.Repository
	root string
}

// NewArtifactService 创建制品服务，root 为制品文件存储根目录
func NewArtifactService(repo *repository.Repository, root string) *ArtifactService {
	return &ArtifactService{repo: repo, root: root}
}

// List 分页查询制品
func (s *ArtifactService) List(projectID uint, page, size int) ([]model.Artifact, int64, error) {
	return s.repo.ListArtifacts(projectID, page, size)
}

// ArtifactInput 制品登记参数
type ArtifactInput struct {
	ProjectID     uint
	PipelineRunID uint
	Name          string
	Version       string
	FilePath      string
	Size          int64
	Checksum      string
	CreatedBy     string
}

// Create 手工登记制品
func (s *ArtifactService) Create(in ArtifactInput) (*model.Artifact, error) {
	if in.Name == "" || in.Version == "" {
		return nil, errs.BadRequest("制品名称与版本不能为空")
	}
	if _, err := s.repo.FindProject(in.ProjectID); err != nil {
		return nil, errs.NotFound("项目不存在")
	}
	artifact := &model.Artifact{
		ProjectID:     in.ProjectID,
		PipelineRunID: in.PipelineRunID,
		Name:          in.Name,
		Version:       in.Version,
		FilePath:      in.FilePath,
		Size:          in.Size,
		Checksum:      in.Checksum,
		CreatedBy:     in.CreatedBy,
	}
	if err := s.repo.CreateArtifact(artifact); err != nil {
		return nil, errs.Internal("登记制品失败", err)
	}
	return artifact, nil
}

// Upload 保存上传的制品文件并登记制品记录
func (s *ArtifactService) Upload(projectID uint, name, version, fileName string, reader io.Reader, createdBy string) (*model.Artifact, error) {
	name = strings.TrimSpace(name)
	version = strings.TrimSpace(version)
	if name == "" || version == "" {
		return nil, errs.BadRequest("制品名称与版本不能为空")
	}
	if fileName == "" {
		return nil, errs.BadRequest("请选择要上传的文件")
	}
	if _, err := s.repo.FindProject(projectID); err != nil {
		return nil, errs.NotFound("项目不存在")
	}

	dir := filepath.Join(s.root, "artifacts", fmt.Sprintf("project-%d", projectID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, errs.Internal("创建制品目录失败", err)
	}
	// 文件名加时间戳前缀，避免同名文件相互覆盖
	target := filepath.Join(dir, fmt.Sprintf("%d-%s", time.Now().UnixNano(), filepath.Base(fileName)))
	file, err := os.Create(target)
	if err != nil {
		return nil, errs.Internal("创建制品文件失败", err)
	}
	hash := sha256.New()
	written, copyErr := io.Copy(io.MultiWriter(file, hash), reader)
	closeErr := file.Close()
	if copyErr != nil {
		_ = os.Remove(target)
		return nil, errs.Internal("写入制品文件失败", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(target)
		return nil, errs.Internal("写入制品文件失败", closeErr)
	}

	artifact := &model.Artifact{
		ProjectID: projectID,
		Name:      name,
		Version:   version,
		FilePath:  target,
		Size:      written,
		Checksum:  hex.EncodeToString(hash.Sum(nil)),
		CreatedBy: createdBy,
	}
	if err := s.repo.CreateArtifact(artifact); err != nil {
		_ = os.Remove(target)
		return nil, errs.Internal("登记制品失败", err)
	}
	return artifact, nil
}

// Deployer 部署执行接口，Docker / Kubernetes 实现可按需扩展
type Deployer interface {
	Deploy(ctx context.Context, deployment *model.Deployment) error
}

// mockDeployer 默认模拟执行器，真实环境可替换为 Helm/Kubectl/Docker 实现
type mockDeployer struct{}

func (mockDeployer) Deploy(ctx context.Context, deployment *model.Deployment) error {
	select {
	case <-time.After(3 * time.Second):
		slog.Info("部署执行完成（mock）", "deploymentId", deployment.ID, "type", deployment.DeployType)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// DeploymentService 部署与回滚
type DeploymentService struct {
	repo     *repository.Repository
	deployer Deployer
}

// NewDeploymentService 创建部署服务
func NewDeploymentService(repo *repository.Repository, deployer Deployer) *DeploymentService {
	if deployer == nil {
		deployer = mockDeployer{}
	}
	return &DeploymentService{repo: repo, deployer: deployer}
}

// DeploymentInput 部署参数
type DeploymentInput struct {
	ProjectID     uint
	EnvironmentID uint
	PipelineRunID uint
	ArtifactID    uint
	Version       string
	DeployType    string
	Remark        string
}

// Create 创建部署记录：生产环境需审批，其他环境自动执行
func (s *DeploymentService) Create(in DeploymentInput, operatorID uint, operatorName string) (*model.Deployment, error) {
	env, err := s.repo.FindEnvironment(in.EnvironmentID)
	if err != nil {
		return nil, errs.NotFound("环境不存在")
	}
	if in.ProjectID == 0 || env.ProjectID != in.ProjectID {
		return nil, errs.BadRequest("环境与项目不匹配")
	}
	if in.Version == "" {
		return nil, errs.BadRequest("部署版本不能为空")
	}
	deployType := in.DeployType
	if deployType == "" {
		deployType = model.DeployTypeDocker
	}
	if deployType != model.DeployTypeDocker && deployType != model.DeployTypeK8s {
		return nil, errs.BadRequest("不支持的部署方式")
	}
	deployment := &model.Deployment{
		ProjectID:     in.ProjectID,
		EnvironmentID: in.EnvironmentID,
		PipelineRunID: in.PipelineRunID,
		ArtifactID:    in.ArtifactID,
		Version:       in.Version,
		DeployType:    deployType,
		Status:        model.DeployStatusPending,
		OperatorID:    operatorID,
		OperatorName:  operatorName,
		Remark:        in.Remark,
	}
	if err := s.repo.CreateDeployment(deployment); err != nil {
		return nil, errs.Internal("创建部署记录失败", err)
	}
	// 生产环境需要人工审批后执行
	if env.Type != model.EnvTypeProd {
		go s.execute(deployment.ID)
	}
	return s.repo.FindDeployment(deployment.ID)
}

// Approve 审批通过并执行部署
func (s *DeploymentService) Approve(id, approverID uint, approverName string) error {
	deployment, err := s.repo.FindDeployment(id)
	if err != nil {
		return errs.NotFound("部署记录不存在")
	}
	if deployment.Status != model.DeployStatusPending {
		return errs.BadRequest("仅待审批的部署可执行审批")
	}
	now := time.Now()
	deployment.Status = model.DeployStatusApproved
	deployment.ApproverID = approverID
	deployment.ApproverName = approverName
	deployment.ApprovedAt = &now
	if err := s.repo.SaveDeployment(deployment); err != nil {
		return errs.Internal("更新部署状态失败", err)
	}
	go s.execute(id)
	return nil
}

// Rollback 回滚到最近一次成功部署的版本
func (s *DeploymentService) Rollback(id, operatorID uint, operatorName string) (*model.Deployment, error) {
	target, err := s.repo.FindDeployment(id)
	if err != nil {
		return nil, errs.NotFound("部署记录不存在")
	}
	list, _, err := s.repo.ListDeployments(repository.DeploymentFilter{
		ProjectID: target.ProjectID, EnvironmentID: target.EnvironmentID,
		Status: model.DeployStatusSuccess, Page: 1, Size: 1,
	})
	if err != nil {
		return nil, errs.Internal("查询历史部署失败", err)
	}
	if len(list) == 0 {
		return nil, errs.BadRequest("没有可回滚的成功部署版本")
	}
	last := list[0]
	deployment := &model.Deployment{
		ProjectID:     target.ProjectID,
		EnvironmentID: target.EnvironmentID,
		PipelineRunID: last.PipelineRunID,
		ArtifactID:    last.ArtifactID,
		Version:       last.Version,
		DeployType:    last.DeployType,
		Status:        model.DeployStatusPending,
		OperatorID:    operatorID,
		OperatorName:  operatorName,
		RollbackFrom:  id,
		Remark:        "回滚至版本 " + last.Version,
	}
	if err := s.repo.CreateDeployment(deployment); err != nil {
		return nil, errs.Internal("创建回滚记录失败", err)
	}
	_ = s.repo.UpdateDeploymentFields(id, map[string]any{"status": model.DeployStatusRolledBack})
	go s.execute(deployment.ID)
	return s.repo.FindDeployment(deployment.ID)
}

// execute 异步执行部署
func (s *DeploymentService) execute(id uint) {
	deployment, err := s.repo.FindDeployment(id)
	if err != nil {
		slog.Error("部署记录不存在", "deploymentId", id, "error", err)
		return
	}
	_ = s.repo.UpdateDeploymentFields(id, map[string]any{"status": model.DeployStatusDeploying})

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	status := model.DeployStatusSuccess
	if err := s.deployer.Deploy(ctx, deployment); err != nil {
		slog.Error("部署执行失败", "deploymentId", id, "error", err)
		status = model.DeployStatusFailed
	}
	_ = s.repo.UpdateDeploymentFields(id, map[string]any{"status": status})
}

// List 分页查询部署记录
func (s *DeploymentService) List(filter repository.DeploymentFilter) ([]model.Deployment, int64, error) {
	return s.repo.ListDeployments(filter)
}

// Get 查询部署详情
func (s *DeploymentService) Get(id uint) (*model.Deployment, error) {
	d, err := s.repo.FindDeployment(id)
	if err != nil {
		return nil, errs.NotFound("部署记录不存在")
	}
	return d, nil
}
