package getter

import "github.com/tidwall/gjson"

func GetJson(data string, path string) string {
	result := gjson.Get(data, path)
	return result.String()
}
