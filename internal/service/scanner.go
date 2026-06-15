package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/fbsobreira/gotron-sdk/pkg/address"

	"github.com/alex/tron-resource-scanner/internal/domain"
	"github.com/alex/tron-resource-scanner/internal/trongrid"
)

const delegateResourceContract = "DelegateResourceContract"

var tronAddressPattern = regexp.MustCompile(`^T[1-9A-HJ-NP-Za-km-z]{33}$`)

type Scanner struct {
	tronGrid *trongrid.Client
}

func NewScanner(tronGrid *trongrid.Client) *Scanner {
	return &Scanner{tronGrid: tronGrid}
}

func (s *Scanner) Scan(ctx context.Context, addressStr string, duration time.Duration) (*domain.ScanResult, error) {
	addressStr = strings.TrimSpace(addressStr)
	if !tronAddressPattern.MatchString(addressStr) {
		return nil, fmt.Errorf("invalid TRON address: %s", addressStr)
	}

	endTime := time.Now().UTC()
	startTime := endTime.Add(-duration)

	txs, err := s.tronGrid.FetchTransactions(
		ctx,
		addressStr,
		startTime.UnixMilli(),
		endTime.UnixMilli(),
	)
	if err != nil {
		return nil, fmt.Errorf("fetch transactions: %w", err)
	}

	type key struct {
		delegator string
		resource  domain.ResourceType
	}
	counts := make(map[key]int)

	for _, tx := range txs {
		for _, contract := range tx.RawData.Contract {
			if contract.Type != delegateResourceContract {
				continue
			}

			receiver, err := normalizeAddress(contract.Parameter.Value.ReceiverAddress)
			if err != nil {
				continue
			}
			if receiver != addressStr {
				continue
			}

			delegator, err := normalizeAddress(contract.Parameter.Value.OwnerAddress)
			if err != nil {
				continue
			}

			resource := domain.ResourceType(strings.ToUpper(contract.Parameter.Value.Resource))
			if resource != domain.ResourceBandwidth && resource != domain.ResourceEnergy {
				continue
			}

			counts[key{delegator: delegator, resource: resource}]++
		}
	}

	records := make([]domain.DelegationRecord, 0, len(counts))
	total := 0
	for k, count := range counts {
		records = append(records, domain.DelegationRecord{
			Delegator: k.delegator,
			Resource:  k.resource,
			Count:     count,
		})
		total += count
	}

	return &domain.ScanResult{
		Address:    addressStr,
		StartTime:  startTime,
		EndTime:    endTime,
		Records:    records,
		TotalCount: total,
	}, nil
}

func normalizeAddress(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", fmt.Errorf("empty address")
	}
	if tronAddressPattern.MatchString(raw) {
		return raw, nil
	}
	addr, err := address.HexToAddress(raw)
	if err != nil {
		return "", err
	}
	return addr.String(), nil
}
