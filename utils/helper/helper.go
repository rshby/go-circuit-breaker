package helper

import "encoding/json"

func Dump(a any) string {
	marshal, err := json.Marshal(a)
	if err != nil {
		return ""
	}

	return string(marshal)
}
