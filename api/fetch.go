package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func FetchJson(url string, target interface{}) error{
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("error making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status: %d", resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(target)
}