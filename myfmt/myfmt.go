package myfmt

import "goprimer/mystrconv"

func Sprint(v any) string {

	switch v := v.(type) {
	case nil:
		return "<nil>"
	case error:
		return v.Error()
	case string:
		return v
	case bool:
		if v {
			return "true"
		} else {
			return "false"
		}
	case int:
		str, _ := mystrconv.FormatInt(int64(v), 10)
		return str
	case int64:
		str, _ := mystrconv.FormatInt(v, 10)
		return str
	case uint64:
		str, _ := mystrconv.FormatUint(uint64(v), 10)
		return str
	case []byte:
		return string(v)
	default:
		return "%!(unsupported type)"
	}

}
