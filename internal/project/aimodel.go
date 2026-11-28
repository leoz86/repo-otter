package project

import (
	"path/filepath"
	"sort"
	"strings"

	"github.com/qiawen/repo-otter/internal/model"
)

// aiModelFormats are the file extensions that hold the weights of a model.
var aiModelFormats = map[string]string{
	".safetensors": "Safetensors",
	".gguf":        "GGUF",
	".ggml":        "GGUF",
	".pt":          "PyTorch",
	".pth":         "PyTorch",
	".ckpt":        "PyTorch",
	".onnx":        "ONNX",
	".npz":         "NumPy",
	".npy":         "NumPy",
	".pkl":         "Pickle",
	".joblib":      "Joblib",
	".msgpack":     "llama.cpp",
	".mlmodel":     "Core ML",
	".tflite":      "TFLite",
	".engine":      "TensorRT",
	".trt":         "TensorRT",
	".pb":          "TensorFlow",
	".caffemodel":  "Caffe",
	".keras":       "Keras",
	".h5":          "Keras",
	".pmml":        "PMML",
	".bit":         "Hugging Face",
}

// aiModelMinSize is the size a file of an ambiguous extension must have
// before it is taken for a model.
const aiModelMinSize = 64 << 20

// aiModelFormat tells which model a file holds, if any.
func AIModelFormat(name string, size int64) string {
	ext := strings.ToLower(filepath.Ext(name))
	lower := strings.ToLower(name)

	if ext == ".bin" {
		// A .bin file is anything; the big ones are usually weights.
		if size < aiModelMinSize {
			return ""
		}
		if !strings.Contains(lower, "model") && !strings.Contains(lower, "weight") &&
			!strings.Contains(lower, "pytorch") && !strings.Contains(lower, "checkpoint") {
			return ""
		}
		return "PyTorch"
	}
	if format, ok := aiModelFormats[ext]; ok {
		return format
	}
	if strings.Contains(lower, "pytorch_model") || strings.Contains(lower, "adapter_model") {
		return "PyTorch"
	}
	return ""
}

// aiModelFormatsIn lists the kinds of the models a project holds, the ones
// it holds most of first.
func AIModelFormatsIn(models []model.AIModel) []string {
	counts := map[string]int{}
	order := []string{}
	for _, model := range models {
		if _, ok := counts[model.Format]; !ok {
			order = append(order, model.Format)
		}
		counts[model.Format]++
	}
	sort.SliceStable(order, func(i, j int) bool {
		if counts[order[i]] != counts[order[j]] {
			return counts[order[i]] > counts[order[j]]
		}
		return order[i] < order[j]
	})
	return order
}
