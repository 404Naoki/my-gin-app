package entity

// HealthStatus はヘルスチェックのステータスを表す
type HealthStatus string

const (
	HealthStatusOK    HealthStatus = "ok"
	HealthStatusError HealthStatus = "error"
)

// HealthCheckResult はヘルスチェックの結果を表すエンティティ
type HealthCheckResult struct {
	Status  HealthStatus `json:"status"`
	Service string       `json:"service,omitempty"`
	Error   string       `json:"error,omitempty"`
}

// NewHealthCheckResult は正常なヘルスチェック結果を作成する
func NewHealthCheckResult(service string) *HealthCheckResult {
	return &HealthCheckResult{
		Status:  HealthStatusOK,
		Service: service,
	}
}

// NewHealthCheckError はエラーのヘルスチェック結果を作成する
func NewHealthCheckError(service string, err error) *HealthCheckResult {
	return &HealthCheckResult{
		Status:  HealthStatusError,
		Service: service,
		Error:   err.Error(),
	}
}

// IsHealthy はヘルスチェックが正常かを判定する
func (h *HealthCheckResult) IsHealthy() bool {
	return h.Status == HealthStatusOK
}