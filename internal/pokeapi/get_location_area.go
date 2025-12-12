package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetLocationArea(location string) (LocationArea, error) {
	url := locationAreaURL + location
	// fmt.Println("The url is :", url)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationArea{}, fmt.Errorf("Error while creating reques: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationArea{}, fmt.Errorf("Error whhile making request: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	// fmt.Printf(string(data))
	if err != nil {
		return LocationArea{}, fmt.Errorf("Error while reading body: %w", err)
	}

	locationAreaResp := LocationArea{}
	err = json.Unmarshal(data, &locationAreaResp)
	if err != nil {
		return LocationArea{}, fmt.Errorf("Error while unmarshaling: %w", err)
	}
	return locationAreaResp, nil
}
