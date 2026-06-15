package domain

import "time"

type ResourceType string

const (
	ResourceBandwidth ResourceType = "BANDWIDTH"
	ResourceEnergy    ResourceType = "ENERGY"
)

type DelegationRecord struct {
	Delegator string
	Resource  ResourceType
	Count     int
}

type ScanRequest struct {
	Address   string
	StartTime time.Time
	EndTime   time.Time
}

type ScanResult struct {
	Address    string
	StartTime  time.Time
	EndTime    time.Time
	Records    []DelegationRecord
	TotalCount int
}
