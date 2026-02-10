package helper

import "strconv"

type Numeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func Number[T Numeric](v any) T {
	var zero T
	if v == nil {
		return zero
	}

	switch val := v.(type) {
	case string:
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return T(f)
		}

		return zero
	case int:
		return T(val)
	case int8:
		return T(val)
	case int16:
		return T(val)
	case int32:
		return T(val)
	case int64:
		return T(val)
	case uint:
		return T(val)
	case uint8:
		return T(val)
	case uint16:
		return T(val)
	case uint32:
		return T(val)
	case uint64:
		return T(val)
	case float32:
		return T(val)
	case float64:
		return T(val)
	case bool:
		if val {
			return T(1)
		}
		return T(0)
	default:
		return zero
	}
}
