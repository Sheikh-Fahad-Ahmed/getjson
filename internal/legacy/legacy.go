package legacy

import "encoding/json"

func Legacy(data string) interface{} {
	var parsedData *interface{}
	err := json.Unmarshal([]byte(data), parsedData)
	if err != nil {
		panic(err)
	}

	return parsedData
}
