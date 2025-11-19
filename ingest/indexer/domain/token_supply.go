package domain

import (
	"time"

	"github.com/osmosis-labs/osmosis/oasismath"
)

type TokenSupply struct {
	Denom      string       `json:"denom"`
	Supply     oasismath.Int `json:"supply"`
	IngestedAt time.Time    `json:"ingested_at"`
}

type TokenSupplyOffset struct {
	Denom        string       `json:"denom"`
	SupplyOffset oasismath.Int `json:"supply_offset"`
	IngestedAt   time.Time    `json:"ingested_at"`
}
