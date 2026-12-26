//go:build integration && performance

package service_api

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	changeModel "DBAssistant/internal/change-service/model"
	"DBAssistant/pkg/middlerware/db"
	"DBAssistant/pkg/utils"
)

func (f *changeITFixture) seedAuditTask(t *testing.T, title string, status changeModel.AuditStatus, details []*changeModel.AuditTaskDetail) *changeModel.AuditTask {
	t.Helper()
	now := time.Now()
	task := &changeModel.AuditTask{
		ID:           utils.MustGetUID(),
		Title:        f.taskTitle(title),
		InstanceID:   f.instanceID,
		InstanceName: "change-it-instance",
		InstanceIp:   "127.0.0.1",
		SchemaName:   f.schema,
		DBType:       "MySQL",
		FileName:     "performance.sql",
		Type:         changeModel.ScriptTypeSQL,
		FileSize:     1024,
		AuditStatus:  status,
		CreatedBy:    "perf",
		Created_time: &now,
		Updated_time: &now,
	}
	if err := db.DB.Create(task).Error; err != nil {
		t.Fatalf("create performance task: %v", err)
	}
	for _, detail := range details {
		detail.AuditTaskId = task.ID
		if detail.ID == 0 {
			detail.ID = utils.MustGetUID()
		}
		if detail.CreatedBy == "" {
			detail.CreatedBy = "perf"
		}
		if detail.CreatedTime.IsZero() {
			detail.CreatedTime = now
		}
	}
	if len(details) > 0 {
		if err := db.DB.CreateInBatches(details, 500).Error; err != nil {
			t.Fatalf("create performance details: %v", err)
		}
	}
	return task
}

func (f *changeITFixture) waitExecutionCompletedDirect(t *testing.T, executionID string, timeout time.Duration) time.Duration {
	t.Helper()
	start := time.Now()
	deadline := start.Add(timeout)
	for {
		var status string
		query := fmt.Sprintf("SELECT status FROM %saudit_execution_task WHERE id = ?", f.prefix)
		if err := db.DB.Raw(query, executionID).Scan(&status).Error; err != nil {
			t.Fatalf("query execution status: %v", err)
		}
		switch status {
		case "COMPLETED":
			return time.Since(start)
		case "FAILED", "CANCELLED":
			t.Fatalf("execution %s ended with %s", executionID, status)
		}
		if time.Now().After(deadline) {
			t.Fatalf("execution %s did not complete within %s", executionID, timeout)
		}
		time.Sleep(time.Millisecond)
	}
}

func performancePercentile(sorted []time.Duration, percentile float64) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	index := int(float64(len(sorted)-1) * percentile)
	return sorted[index]
}

func logPerformance(t *testing.T, name string, durations []time.Duration, errors int, elapsed time.Duration) {
	t.Helper()
	if len(durations) == 0 {
		t.Fatalf("%s has no samples", name)
	}
	sorted := append([]time.Duration(nil), durations...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	var total time.Duration
	for _, duration := range sorted {
		total += duration
	}
	qps := 0.0
	if elapsed > 0 {
		qps = float64(len(sorted)) / elapsed.Seconds()
	}
	t.Logf("%s: samples=%d errors=%d min=%s p50=%s p95=%s p99=%s max=%s avg=%s qps=%.1f",
		name, len(sorted), errors, sorted[0],
		performancePercentile(sorted, 0.50),
		performancePercentile(sorted, 0.95),
		performancePercentile(sorted, 0.99),
		sorted[len(sorted)-1], total/time.Duration(len(sorted)), qps)
}

func TestChangeServicePerformance(t *testing.T) {
	f := newChangeITFixture(t)

	t.Run("upload_500_statements", func(t *testing.T) {
		var builder strings.Builder
		for i := 0; i < 500; i++ {
			builder.WriteString("SELECT ")
			builder.WriteString(fmt.Sprintf("%d", i+1))
			builder.WriteString(";\n")
		}
		script := builder.String()
		durations := make([]time.Duration, 0, 10)
		overallStart := time.Now()
		for i := 0; i < 10; i++ {
			start := time.Now()
			status, raw, _ := f.upload(fmt.Sprintf("perf upload %d", i), script)
			durations = append(durations, time.Since(start))
			if status != http.StatusOK {
				t.Fatalf("upload iteration %d: status=%d body=%s", i, status, raw)
			}
		}
		logPerformance(t, "upload 500 SQL statements", durations, 0, time.Since(overallStart))
		if got := performancePercentile(sortedDurations(durations), 0.95); got > 5*time.Second {
			t.Fatalf("upload p95=%s, want <=5s", got)
		}
	})

	t.Run("detail_list_5000_rows", func(t *testing.T) {
		details := make([]*changeModel.AuditTaskDetail, 0, 5000)
		for i := 0; i < 5000; i++ {
			statement := fmt.Sprintf("SELECT id FROM change_it_orders WHERE user_id = %d LIMIT 10;", i+1)
			sqlType := changeModel.SQLTypeDQL
			risk := changeModel.RiskLevelLow
			if i%2 == 0 {
				statement = fmt.Sprintf("UPDATE change_it_orders SET amount = 1.00 WHERE user_id = %d;", i+1)
				sqlType = changeModel.SQLTypeDML
				risk = changeModel.RiskLevelMedium
			}
			details = append(details, &changeModel.AuditTaskDetail{
				Statement:       statement,
				SQLType:         sqlType,
				TableName:       "change_it_orders",
				RiskLevel:       risk,
				AuditStatus:     changeModel.AuditStatusApproved,
				ExecutionStatus: changeModel.ExecutionStatusPending,
				AuditResult:     "未命中审核规则",
			})
		}
		task := f.seedAuditTask(t, "perf detail list", changeModel.AuditStatusApproved, details)

		measureDetails := func(name string, query url.Values, n int) ([]time.Duration, int) {
			durations := make([]time.Duration, 0, n)
			errors := 0
			overallStart := time.Now()
			for i := 0; i < n; i++ {
				start := time.Now()
				status, _, _ := f.getDetailsRaw(fmt.Sprintf("%d", task.ID), query)
				durations = append(durations, time.Since(start))
				if status != http.StatusOK {
					errors++
				}
			}
			logPerformance(t, name, durations, errors, time.Since(overallStart))
			if errors > 0 {
				t.Fatalf("%s errors=%d", name, errors)
			}
			if got := performancePercentile(sortedDurations(durations), 0.95); got > 500*time.Millisecond {
				t.Fatalf("%s p95=%s, want <=500ms", name, got)
			}
			return durations, errors
		}

		measureDetails("detail unfiltered page=1 pageSize=50", url.Values{"page": {"1"}, "pageSize": {"50"}}, 100)
		filteredQuery := url.Values{
			"page":            {"1"},
			"pageSize":        {"50"},
			"sqlType":         {"DML"},
			"keyword":         {"UPDATE"},
			"riskLevel":       {"MEDIUM"},
			"auditStatus":     {"APPROVED"},
			"executionStatus": {"PENDING"},
		}
		measureDetails("detail filtered 2500/5000", filteredQuery, 100)

		const workers = 20
		const perWorker = 20
		totalRequests := workers * perWorker
		latencies := make(chan time.Duration, totalRequests)
		errorsCh := make(chan int, workers)
		start := time.Now()
		var wg sync.WaitGroup
		for worker := 0; worker < workers; worker++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errorCount := 0
				for i := 0; i < perWorker; i++ {
					requestStart := time.Now()
					status, _, _ := f.getDetailsRaw(fmt.Sprintf("%d", task.ID), filteredQuery)
					latencies <- time.Since(requestStart)
					if status != http.StatusOK {
						errorCount++
					}
				}
				errorsCh <- errorCount
			}()
		}
		wg.Wait()
		close(latencies)
		close(errorsCh)
		elapsed := time.Since(start)
		allLatencies := make([]time.Duration, 0, totalRequests)
		for latency := range latencies {
			allLatencies = append(allLatencies, latency)
		}
		totalErrors := 0
		for errorCount := range errorsCh {
			totalErrors += errorCount
		}
		logPerformance(t, "concurrent filtered detail list", allLatencies, totalErrors, elapsed)
		if totalErrors > 0 {
			t.Fatalf("concurrent filtered requests errors=%d", totalErrors)
		}
		if got := performancePercentile(sortedDurations(allLatencies), 0.95); got > time.Second {
			t.Fatalf("concurrent filtered p95=%s, want <=1s", got)
		}
	})

	t.Run("rule_hits_2000_rows", func(t *testing.T) {
		details := make([]*changeModel.AuditTaskDetail, 0, 2000)
		for i := 0; i < 2000; i++ {
			details = append(details, &changeModel.AuditTaskDetail{
				Statement:       "SELECT 1;",
				SQLType:         changeModel.SQLTypeDQL,
				AuditStatus:     changeModel.AuditStatusApproved,
				ExecutionStatus: changeModel.ExecutionStatusPending,
				AuditResult:     "[警告] 性能规则A: 示例\n[提示] 性能规则B: 示例\n[警告] 性能规则A: 示例",
			})
		}
		task := f.seedAuditTask(t, "perf rule hits", changeModel.AuditStatusApproved, details)
		durations := make([]time.Duration, 0, 100)
		overallStart := time.Now()
		for i := 0; i < 100; i++ {
			start := time.Now()
			status, raw, env := f.getRuleHits(fmt.Sprintf("%d", task.ID))
			durations = append(durations, time.Since(start))
			if status != http.StatusOK {
				t.Fatalf("rule hits iteration %d: status=%d body=%s", i, status, raw)
			}
			if len(env.Data) == 0 {
				t.Fatalf("rule hits iteration %d returned empty data", i)
			}
		}
		logPerformance(t, "rule hits 2000 rows", durations, 0, time.Since(overallStart))
		if got := performancePercentile(sortedDurations(durations), 0.95); got > 500*time.Millisecond {
			t.Fatalf("rule hits p95=%s, want <=500ms", got)
		}
	})

	t.Run("audit_20_statements", func(t *testing.T) {
		details := make([]*changeModel.AuditTaskDetail, 0, 20)
		for i := 0; i < 20; i++ {
			details = append(details, &changeModel.AuditTaskDetail{
				Statement:       "SELECT 1;",
				SQLType:         changeModel.SQLTypeDQL,
				AuditStatus:     changeModel.AuditStatusPending,
				ExecutionStatus: changeModel.ExecutionStatusPending,
			})
		}
		task := f.seedAuditTask(t, "perf audit", changeModel.AuditStatusPending, details)
		durations := make([]time.Duration, 0, 3)
		overallStart := time.Now()
		for i := 0; i < 3; i++ {
			start := time.Now()
			status, raw, env := f.jsonRequest(f.router, http.MethodPost, "/tenant/api/v1/change/audit/task/run", map[string]string{"auditTaskId": fmt.Sprintf("%d", task.ID)}, nil)
			durations = append(durations, time.Since(start))
			if status != http.StatusOK {
				t.Fatalf("audit iteration %d: status=%d body=%s", i, status, raw)
			}
			audited := decodeITData[changeITTask](t, env)
			if audited.AuditStatus != "APPROVED" {
				t.Fatalf("audit iteration %d status=%s", i, audited.AuditStatus)
			}
		}
		logPerformance(t, "audit 20 statements", durations, 0, time.Since(overallStart))
		if got := performancePercentile(sortedDurations(durations), 0.95); got > 30*time.Second {
			t.Fatalf("audit p95=%s, want <=30s", got)
		}
	})

	t.Run("execute_single_statement", func(t *testing.T) {
		const iterations = 20
		durations := make([]time.Duration, 0, iterations)
		overallStart := time.Now()
		for i := 0; i < iterations; i++ {
			userID := f.nextUserID()
			task := f.seedAuditTask(t, fmt.Sprintf("perf execute %d", i), changeModel.AuditStatusApproved, []*changeModel.AuditTaskDetail{
				{
					Statement:       fmt.Sprintf("INSERT INTO change_it_orders (user_id, amount) VALUES (%d, 1.00);", userID),
					SQLType:         changeModel.SQLTypeDML,
					AuditStatus:     changeModel.AuditStatusApproved,
					ExecutionStatus: changeModel.ExecutionStatusPending,
				},
			})
			start := time.Now()
			execution := f.executeOK(t, fmt.Sprintf("%d", task.ID))
			f.waitExecutionCompletedDirect(t, execution.ID, 15*time.Second)
			durations = append(durations, time.Since(start))
		}
		logPerformance(t, "execute one INSERT statement", durations, 0, time.Since(overallStart))
		if got := performancePercentile(sortedDurations(durations), 0.95); got > 3*time.Second {
			t.Fatalf("execute p95=%s, want <=3s", got)
		}
	})
}

func sortedDurations(durations []time.Duration) []time.Duration {
	sorted := append([]time.Duration(nil), durations...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	return sorted
}
