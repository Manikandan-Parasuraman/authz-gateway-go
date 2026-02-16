package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type OPAClient struct {
	BaseURL string
	Client  *http.Client
}

func NewOPAClient(baseURL string) *OPAClient {
	return &OPAClient{
		BaseURL: baseURL,
		Client: &http.Client{
			Timeout: 2 * time.Second,
		},
	}
}

type opaRequest struct {
	Input any `json:"input"`
}

type opaResponse struct {
	Result bool `json:"result"`
}

func (o *OPAClient) Check(ctx *gin.Context, input map[string]any) (bool, error) {
	body, err := json.Marshal(opaRequest{Input: input})
	if err != nil {
		return false, err
	}

	url := fmt.Sprintf("%s/v1/data/authz/allow", o.BaseURL)

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewBuffer(body))
	if err != nil {
		return false, err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := o.Client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return false, fmt.Errorf("OPA returned non-200: %d", resp.StatusCode)
	}

	var out opaResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return false, err
	}

	return out.Result, nil
}
