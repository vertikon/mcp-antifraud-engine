// Package tensor provides tensor operations for GLM-4.6
package transformer

import (
	"math"
	"math/rand"
)

// TensorOps provides tensor operations
type TensorOps struct{}

// Global tensor operations instance
var t = &TensorOps{}

// randn generates normally distributed random numbers
func (t *TensorOps) randn(shape ...int) *Tensor {
	size := 1
	for _, s := range shape {
		size *= s
	}

	data := make([]float64, size)
	for i := range data {
		// Box-Muller transform for normal distribution
		u1 := rand.Float64()
		u2 := rand.Float64()
		data[i] = math.Sqrt(-2.0*math.Log(u1)) * math.Cos(2.0*math.Pi*u2)
	}

	return &Tensor{Data: data, Shape: shape}
}

// zeros creates a zero tensor
func (t *TensorOps) zeros(shape ...int) *Tensor {
	size := 1
	for _, s := range shape {
		size *= s
	}

	data := make([]float64, size)
	return &Tensor{Data: data, Shape: shape}
}

// matmul performs matrix multiplication
func (t *TensorOps) matmul(a, b *Tensor) *Tensor {
	if len(a.Shape) < 2 || len(b.Shape) < 2 {
		return a // Fallback
	}

	rowsA := a.Shape[len(a.Shape)-2]
	colsA := a.Shape[len(a.Shape)-1]
	rowsB := b.Shape[len(b.Shape)-2]
	colsB := b.Shape[len(b.Shape)-1]

	if colsA != rowsB {
		return a // Fallback
	}

	result := make([]float64, rowsA*colsB)
	for i := 0; i < rowsA; i++ {
		for j := 0; j < colsB; j++ {
			sum := 0.0
			for k := 0; k < colsA; k++ {
				sum += a.Data[i*colsA+k] * b.Data[k*colsB+j]
			}
			result[i*colsB+j] = sum
		}
	}

	return &Tensor{Data: result, Shape: []int{rowsA, colsB}}
}

// reshape reshapes a tensor
func (t *TensorOps) reshape(a *Tensor, shape ...int) *Tensor {
	return &Tensor{Data: a.Data, Shape: shape}
}

// transpose transposes a tensor
func (t *TensorOps) transpose(a *Tensor, axes ...int) *Tensor {
	if len(a.Shape) != 2 || len(axes) != 4 {
		return a // Fallback
	}

	rows := a.Shape[0]
	cols := a.Shape[1]

	result := make([]float64, rows*cols)
	for i := 0; i < rows; i++ {
		for j := 0; j < cols; j++ {
			result[j*rows+i] = a.Data[i*cols+j]
		}
	}

	return &Tensor{Data: result, Shape: []int{cols, rows}}
}

// scale scales tensor elements
func (t *TensorOps) scale(a *Tensor, factor float64) *Tensor {
	result := make([]float64, len(a.Data))
	for i, v := range a.Data {
		result[i] = v * factor
	}
	return &Tensor{Data: result, Shape: a.Shape}
}

// mask applies mask to tensor
func (t *TensorOps) mask(a *Tensor, mask *Tensor) *Tensor {
	if len(a.Data) != len(mask.Data) {
		return a
	}

	result := make([]float64, len(a.Data))
	for i, v := range a.Data {
		if mask.Data[i] != 0 {
			result[i] = -1e9 // Large negative number
		} else {
			result[i] = v
		}
	}

	return &Tensor{Data: result, Shape: a.Shape}
}

// softmax applies softmax activation
func (t *TensorOps) softmax(a *Tensor, axis int) *Tensor {
	if len(a.Shape) == 0 {
		return a
	}

	// Simple softmax implementation
	result := make([]float64, len(a.Data))

	// Find max for numerical stability
	max := a.Data[0]
	for _, v := range a.Data {
		if v > max {
			max = v
		}
	}

	// Compute exp and sum
	sum := 0.0
	for i, v := range a.Data {
		exp := math.Exp(v - max)
		result[i] = exp
		sum += exp
	}

	// Normalize
	for i := range result {
		result[i] /= sum
	}

	return &Tensor{Data: result, Shape: a.Shape}
}

// add adds two tensors
func (t *TensorOps) add(a, b *Tensor) *Tensor {
	if len(a.Data) != len(b.Data) {
		return a
	}

	result := make([]float64, len(a.Data))
	for i := range a.Data {
		result[i] = a.Data[i] + b.Data[i]
	}

	return &Tensor{Data: result, Shape: a.Shape}
}

// mul multiplies two tensors element-wise
func (t *TensorOps) mul(a, b *Tensor) *Tensor {
	if len(a.Data) != len(b.Data) {
		return a
	}

	result := make([]float64, len(a.Data))
	for i := range a.Data {
		result[i] = a.Data[i] * b.Data[i]
	}

	return &Tensor{Data: result, Shape: a.Shape}
}
