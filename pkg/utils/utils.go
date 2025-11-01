package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
)

// ParseBody parses the request body into the given interface
func ParseBody(r *http.Request, x interface{}) {
	if body, err := io.ReadAll(r.Body); err == nil {
		if err := json.Unmarshal([]byte(body), x); err != nil {
			return
		}
	}
}

func SetHeader(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
}

func StrToInt64(s string) int64 {
	val, err := strconv.ParseInt(s, 0, 64)
	if err != nil {
		fmt.Printf("Error while parsing %v\n", s)
		return -1
	}
	return val
}
