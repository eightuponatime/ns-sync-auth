package metrics

import (
	"sync"
	"time"
)

type Metrics struct {
	Phase1Times     []float64
	Phase2Times     []float64
	Phase3Times     []float64
	TotalTimes      []float64
	BufferSizes     []int
	BlockedRequests int
	TotalRequests   int
	mu              sync.Mutex
}

func New() *Metrics {
	return &Metrics{
		Phase1Times: make([]float64, 0),
		Phase2Times: make([]float64, 0),
		Phase3Times: make([]float64, 0),
		TotalTimes:  make([]float64, 0),
		BufferSizes: make([]int, 0),
	}
}

func (m *Metrics) RecordPhase1(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Phase1Times = append(m.Phase1Times, duration.Seconds())
}

func (m *Metrics) RecordPhase2(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Phase2Times = append(m.Phase2Times, duration.Seconds())
}

func (m *Metrics) RecordPhase3(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Phase3Times = append(m.Phase3Times, duration.Seconds())
}

func (m *Metrics) RecordTotal(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TotalTimes = append(m.TotalTimes, duration.Seconds())
}

func (m *Metrics) RecordBufferSize(size int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.BufferSizes = append(m.BufferSizes, size)
}

func (m *Metrics) IncrementTotal() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TotalRequests++
}

func (m *Metrics) IncrementBlocked() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.BlockedRequests++
}

func (m *Metrics) GetSnapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	return Snapshot{
		TotalRequests:       m.TotalRequests,
		BlockedRequests:     m.BlockedRequests,
		BlockingProbability: m.getBlockingProbability(),
		AvgPhase1Time:       average(m.Phase1Times),
		AvgPhase2Time:       average(m.Phase2Times),
		AvgPhase3Time:       average(m.Phase3Times),
		AvgTotalTime:        average(m.TotalTimes),
		AvgBufferSize:       averageInt(m.BufferSizes),
	}
}

type Snapshot struct {
	TotalRequests       int     `json:"total_requests"`
	BlockedRequests     int     `json:"blocked_requests"`
	BlockingProbability float64 `json:"blocking_probability"`
	AvgPhase1Time       float64 `json:"avg_phase1_time"`
	AvgPhase2Time       float64 `json:"avg_phase2_time"`
	AvgPhase3Time       float64 `json:"avg_phase3_time"`
	AvgTotalTime        float64 `json:"avg_total_time"`
	AvgBufferSize       float64 `json:"avg_buffer_size"`
}

func (m *Metrics) getBlockingProbability() float64 {
	if m.TotalRequests == 0 {
		return 0
	}
	return float64(m.BlockedRequests) / float64(m.TotalRequests)
}

func average(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

func averageInt(values []int) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0
	for _, v := range values {
		sum += v
	}
	return float64(sum) / float64(len(values))
}
