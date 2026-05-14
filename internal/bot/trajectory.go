package bot

import (
	"encoding/json"
	"math"
	"upgrade-lan/internal/game"
)

// StepRecord 单步经验记录
type StepRecord struct {
	GameID   int64       `json:"gameId"`
	Step     int         `json:"step"`
	Seat     int         `json:"seat"`
	Phase    string      `json:"phase"`

	Obs      []float32   `json:"obs"`
	Mask     []float32   `json:"mask"`
	CandFeat [][]float32 `json:"cand_feat"`
	Pi       []float32   `json:"pi"`
	LogProb  float64     `json:"logp"`
	Value    float64     `json:"value"`
	Action   int         `json:"a"`

	Reward   float64     `json:"reward"`
	Ret      float64     `json:"ret"`
	Adv      float64     `json:"adv"`
}

// StepRecords 单局轨迹
type StepRecords struct {
	GameID int64
	Steps  []StepRecord
}

// NewStepRecords 创建轨迹
func NewStepRecords(gameID int64) *StepRecords {
	return &StepRecords{GameID: gameID}
}

// Add 添加一步经验
func (r *StepRecords) Add(step int, seat int, phase game.Phase, obs []float32, mask []float32,
	candFeat [][]float32, pi []float32, logProb float64, action int) {
	r.Steps = append(r.Steps, StepRecord{
		GameID:   r.GameID,
		Step:     step,
		Seat:     seat,
		Phase:    string(phase),
		Obs:      obs,
		Mask:     mask,
		CandFeat: candFeat,
		Pi:       pi,
		LogProb:  logProb,
		Action:   action,
	})
}

// SetValues 设置每步的 value 预测
func (r *StepRecords) SetValues(values []float64) {
	for i := range r.Steps {
		if i < len(values) {
			r.Steps[i].Value = values[i]
		}
	}
}

// SetRewards 设置每步的即时奖励
func (r *StepRecords) SetRewards(rewards []float64) {
	for i := range r.Steps {
		if i < len(rewards) {
			r.Steps[i].Reward = rewards[i]
		}
	}
}

// ComputeGAE 计算 GAE 优势和回报 (gamma=0.99, lambda=0.95)
func (r *StepRecords) ComputeGAE(gamma, lambda float64) {
	n := len(r.Steps)
	if n == 0 {
		return
	}

	lastGAE := 0.0
	for t := n - 1; t >= 0; t-- {
		nextV := 0.0
		if t+1 < n {
			nextV = r.Steps[t+1].Value
		}
		delta := r.Steps[t].Reward + gamma*nextV - r.Steps[t].Value
		lastGAE = delta + gamma*lambda*lastGAE
		r.Steps[t].Adv = lastGAE
		r.Steps[t].Ret = lastGAE + r.Steps[t].Value
	}
}

// ToJSON 序列化所有步骤
func (r *StepRecords) ToJSON() [][]byte {
	out := make([][]byte, 0, len(r.Steps))
	for _, s := range r.Steps {
		b, _ := json.Marshal(s)
		out = append(out, b)
	}
	return out
}

// GetLogProb 获取动作的 log probability
func GetLogProb(logitsOrPi interface{}, action int, n int, getMask func(int) bool) float64 {
	switch v := logitsOrPi.(type) {
	case []float64:
		logps := LogSoftmax(v, n, getMask)
		if action < 0 || action >= len(logps) || !getMask(action) {
			return -1e9
		}
		return logps[action]
	case []float32:
		if action < 0 || action >= len(v) || !getMask(action) {
			return -1e9
		}
		p := v[action]
		if p <= 0 {
			return -1e9
		}
		return math.Log(float64(p))
	}
	return -1e9
}
