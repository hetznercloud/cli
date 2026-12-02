package token

import (
	"strings"

	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
)

type (
	column    int
	usageUnit string
)

const (
	colUnits column = iota
	colUsageType
	colAmount
	colConsumptionNet
	colConsumptionGross
)

const (
	unitTokens usageUnit = "tokens"
	unitHours  usageUnit = "hours"
)

type usageRow struct {
	units            string
	usageType        string
	amount           string
	consumptionNet   string
	consumptionGross string
}

type usageRows []usageRow

func (rows usageRows) column(col column) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		switch col {
		case colUnits:
			out[i] = r.units
		case colUsageType:
			out[i] = r.usageType
		case colAmount:
			out[i] = r.amount
		case colConsumptionNet:
			out[i] = r.consumptionNet
		case colConsumptionGross:
			out[i] = r.consumptionGross
		}
	}
	return out
}

type usageTable struct {
	currency func() string
	cache    map[*hcloud.InferenceTokenModel]usageRows
}

func newUsageTable(currency func() string) *usageTable {
	return &usageTable{
		currency: currency,
		cache:    make(map[*hcloud.InferenceTokenModel]usageRows),
	}
}

func (t *usageTable) field(col column) func(*hcloud.InferenceTokenModel) string {
	return func(model *hcloud.InferenceTokenModel) string {
		return strings.Join(t.rows(model).column(col), "\n")
	}
}

func (t *usageTable) rows(model *hcloud.InferenceTokenModel) usageRows {
	if rows, ok := t.cache[model]; ok {
		return rows
	}
	rows := buildUsageRows(model.Usages.Unbatched, model.Usages.Batched, t.currency())
	t.cache[model] = rows
	return rows
}

type labeledUsage struct {
	label string
	usage *hcloud.InferenceTokenModelUsage
	unit  usageUnit
}

func buildUsageRows(
	unbatched hcloud.InferenceTokenModelUsageUnbatched,
	batched hcloud.InferenceTokenModelUsageBatched,
	currency string,
) usageRows {
	var rows usageRows
	rows = appendGroup(rows, "Unbatched", currency, []labeledUsage{
		{"Cached", unbatched.Cached, unitTokens},
		{"Input", unbatched.Input, unitTokens},
		{"Output", unbatched.Output, unitTokens},
		{"Hours", unbatched.Hours, unitHours},
	})
	rows = appendGroup(rows, "Batched", currency, []labeledUsage{
		{"Cached", batched.Cached, unitTokens},
		{"Input", batched.Input, unitTokens},
		{"Output", batched.Output, unitTokens},
		{"Hours", batched.Hours, unitHours},
	})
	return rows
}

func appendGroup(rows usageRows, units, currency string, entries []labeledUsage) usageRows {
	first := true
	for _, e := range entries {
		if e.usage == nil {
			continue
		}

		e.usage.Usage.Currency = currency
		r := usageRow{
			usageType:        e.label,
			amount:           e.usage.Amount,
			consumptionNet:   util.NetPrice(e.usage.Usage),
			consumptionGross: util.GrossPrice(e.usage.Usage),
		}
		if first {
			r.units = units
			first = false
		}
		rows = append(rows, r)
	}
	return rows
}
