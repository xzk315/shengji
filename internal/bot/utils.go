package bot

import (
	"math"
	"math/rand"
)

// SoftmaxMasked 计算 mask 后的 softmax 概率
func SoftmaxMasked(logits []float64, n int, getMask func(int) bool) []float32 {
	if n <= 0 {
		n = len(logits)
	}
	maxv := -math.MaxFloat64
	for i := 0; i < n && i < len(logits); i++ {
		if !getMask(i) {
			continue
		}
		if logits[i] > maxv {
			maxv = logits[i]
		}
	}
	out := make([]float32, n)
	if maxv == -math.MaxFloat64 {
		return out
	}
	sum := 0.0
	tmp := make([]float64, n)
	for i := 0; i < n && i < len(logits); i++ {
		if !getMask(i) {
			continue
		}
		v := math.Exp(logits[i] - maxv)
		tmp[i] = v
		sum += v
	}
	if sum <= 0 {
		return out
	}
	inv := 1.0 / sum
	for i := 0; i < n; i++ {
		if !getMask(i) {
			continue
		}
		out[i] = float32(tmp[i] * inv)
	}
	return out
}

// SampleFromPi 从概率分布中采样，返回索引
func SampleFromPi(pi []float32, n int, getMask func(int) bool, rng *rand.Rand) int {
	if rng == nil {
		rng = rand.New(rand.NewSource(1))
	}
	r := rng.Float64()
	acc := 0.0
	last := -1
	for i := 0; i < n && i < len(pi); i++ {
		if !getMask(i) {
			continue
		}
		last = i
		acc += float64(pi[i])
		if r <= acc {
			return i
		}
	}
	return last
}

// LogSoftmax 返回 log-softmax
func LogSoftmax(logits []float64, n int, getMask func(int) bool) []float64 {
	if n <= 0 {
		n = len(logits)
	}
	maxv := -math.MaxFloat64
	for i := 0; i < n && i < len(logits); i++ {
		if !getMask(i) {
			continue
		}
		if logits[i] > maxv {
			maxv = logits[i]
		}
	}
	out := make([]float64, n)
	for i := range out {
		out[i] = -1e9
	}
	if maxv == -math.MaxFloat64 {
		return out
	}
	sum := 0.0
	for i := 0; i < n && i < len(logits); i++ {
		if !getMask(i) {
			continue
		}
		out[i] = logits[i] - maxv
		sum += math.Exp(out[i])
	}
	logSum := math.Log(sum)
	for i := 0; i < n; i++ {
		if !getMask(i) {
			continue
		}
		out[i] -= logSum
	}
	return out
}
