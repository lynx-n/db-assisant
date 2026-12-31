package provision

import (
	"fmt"
	"reflect"
	"sort"

	model "DBAssistant/internal/instance-service/models"
)

type OptionType string

const (
	OptionTypeString     OptionType = "string"
	OptionTypeInt        OptionType = "int"
	OptionTypeBool       OptionType = "bool"
	OptionTypeStringList OptionType = "stringList"
	OptionTypeObject     OptionType = "object"
)

type OptionSpec struct {
	Type        OptionType `json:"type"`
	Required    bool       `json:"required,omitempty"`
	Default     any        `json:"default,omitempty"`
	Enum        []any      `json:"enum,omitempty"`
	Min         *int64     `json:"min,omitempty"`
	Max         *int64     `json:"max,omitempty"`
	Description string     `json:"description,omitempty"`
}

type OptionValidator func(options map[string]any, req *model.CreateInstanceRequest) error

// ValidateOptions 校验并规范化 Provider 声明的专属参数。
func ValidateOptions(caps ProviderCapabilities, options map[string]any) (map[string]any, error) {
	result := make(map[string]any)
	keys := make([]string, 0, len(caps.OptionKeys))
	for key := range caps.OptionKeys {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		spec := caps.OptionKeys[key]
		value, ok := options[key]
		if !ok || value == nil {
			if spec.Default != nil {
				value = spec.Default
			} else if spec.Required {
				return nil, fmt.Errorf("缺少必填参数 %s", key)
			} else {
				continue
			}
		}
		normalized, err := normalizeOptionValue(key, spec, value)
		if err != nil {
			return nil, err
		}
		if err := validateOptionConstraints(key, spec, normalized); err != nil {
			return nil, err
		}
		result[key] = normalized
	}
	for key := range options {
		if _, ok := caps.OptionKeys[key]; !ok {
			return nil, fmt.Errorf("未知参数 %s", key)
		}
	}
	return result, nil
}

func normalizeOptionValue(key string, spec OptionSpec, value any) (any, error) {
	switch spec.Type {
	case OptionTypeString:
		v, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("参数 %s 必须是 string", key)
		}
		return v, nil
	case OptionTypeInt:
		switch v := value.(type) {
		case int:
			return int64(v), nil
		case int32:
			return int64(v), nil
		case int64:
			return v, nil
		case float64:
			if float64(int64(v)) != v {
				return nil, fmt.Errorf("参数 %s 必须是整数", key)
			}
			return int64(v), nil
		default:
			return nil, fmt.Errorf("参数 %s 必须是整数", key)
		}
	case OptionTypeBool:
		v, ok := value.(bool)
		if !ok {
			return nil, fmt.Errorf("参数 %s 必须是 bool", key)
		}
		return v, nil
	case OptionTypeStringList:
		switch v := value.(type) {
		case []string:
			return append([]string(nil), v...), nil
		case []any:
			result := make([]string, 0, len(v))
			for _, item := range v {
				text, ok := item.(string)
				if !ok {
					return nil, fmt.Errorf("参数 %s 必须是字符串数组", key)
				}
				result = append(result, text)
			}
			return result, nil
		default:
			return nil, fmt.Errorf("参数 %s 必须是字符串数组", key)
		}
	case OptionTypeObject:
		v, ok := value.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("参数 %s 必须是 object", key)
		}
		return v, nil
	default:
		return nil, fmt.Errorf("参数 %s 的类型声明不支持: %s", key, spec.Type)
	}
}

func validateOptionConstraints(key string, spec OptionSpec, value any) error {
	if spec.Required && value == nil {
		return fmt.Errorf("缺少必填参数 %s", key)
	}
	if len(spec.Enum) > 0 {
		matched := false
		for _, allowed := range spec.Enum {
			if reflect.DeepEqual(value, allowed) {
				matched = true
				break
			}
		}
		if !matched {
			return fmt.Errorf("参数 %s 不在允许值范围内", key)
		}
	}
	if n, ok := value.(int64); ok {
		if spec.Min != nil && n < *spec.Min {
			return fmt.Errorf("参数 %s 不能小于 %d", key, *spec.Min)
		}
		if spec.Max != nil && n > *spec.Max {
			return fmt.Errorf("参数 %s 不能大于 %d", key, *spec.Max)
		}
	}
	return nil
}
