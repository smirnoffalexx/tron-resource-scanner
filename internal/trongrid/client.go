package trongrid

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const defaultPageSize = 200

type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

type Transaction struct {
	TxID           string    `json:"txID"`
	BlockTimestamp int64     `json:"block_timestamp"`
	RawData        RawData   `json:"raw_data"`
}

type RawData struct {
	Contract []Contract `json:"contract"`
}

type Contract struct {
	Type      string    `json:"type"`
	Parameter Parameter `json:"parameter"`
}

type Parameter struct {
	Value ContractValue `json:"value"`
}

type ContractValue struct {
	OwnerAddress    string `json:"owner_address"`
	ReceiverAddress string `json:"receiver_address"`
	Resource        string `json:"resource"`
	Balance         int64  `json:"balance"`
}

type transactionsResponse struct {
	Success bool          `json:"success"`
	Data    []Transaction `json:"data"`
	Meta    struct {
		Fingerprint string `json:"fingerprint"`
	} `json:"meta"`
}

func (c *Client) FetchTransactions(ctx context.Context, address string, minTimestamp, maxTimestamp int64) ([]Transaction, error) {
	var all []Transaction
	fingerprint := ""

	for {
		page, nextFingerprint, err := c.fetchPage(ctx, address, minTimestamp, maxTimestamp, fingerprint)
		if err != nil {
			return nil, err
		}
		all = append(all, page...)

		if nextFingerprint == "" || len(page) == 0 {
			break
		}
		fingerprint = nextFingerprint
	}

	return all, nil
}

func (c *Client) fetchPage(ctx context.Context, address string, minTimestamp, maxTimestamp int64, fingerprint string) ([]Transaction, string, error) {
	endpoint := fmt.Sprintf("%s/v1/accounts/%s/transactions", c.baseURL, url.PathEscape(address))

	q := url.Values{}
	q.Set("limit", strconv.Itoa(defaultPageSize))
	q.Set("only_confirmed", "true")
	q.Set("order_by", "block_timestamp,desc")
	q.Set("min_timestamp", strconv.FormatInt(minTimestamp, 10))
	q.Set("max_timestamp", strconv.FormatInt(maxTimestamp, 10))
	if fingerprint != "" {
		q.Set("fingerprint", fingerprint)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return nil, "", fmt.Errorf("create request: %w", err)
	}
	if c.apiKey != "" {
		req.Header.Set("TRON-PRO-API-KEY", c.apiKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("trongrid returned status %d: %s", resp.StatusCode, truncate(string(body), 256))
	}

	var result transactionsResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, "", fmt.Errorf("decode response: %w", err)
	}

	return result.Data, result.Meta.Fingerprint, nil
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
