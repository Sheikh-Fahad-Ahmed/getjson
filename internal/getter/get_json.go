package getter

import "github.com/tidwall/gjson"

func getJson(data string, path string) string {
	result := gjson.Get(data, path)
	return result.String()
}
