package firewall

import (
	"fmt"
	"time"

	"github.com/spf13/pflag"

	"github.com/hetznercloud/cli/internal/cmd/base"
	"github.com/hetznercloud/cli/internal/cmd/output"
	"github.com/hetznercloud/cli/internal/cmd/util"
	"github.com/hetznercloud/cli/internal/hcapi2"
	"github.com/hetznercloud/cli/internal/state"
	"github.com/hetznercloud/cli/internal/state/config"
	"github.com/hetznercloud/hcloud-go/v2/hcloud"
	"github.com/hetznercloud/hcloud-go/v2/hcloud/schema"
)

var ListCmd = &base.ListCmd[*hcloud.Firewall, schema.Firewall]{
	ResourceNamePlural: "Firewalls",
	JSONKeyGetByName:   "firewalls",
	DefaultColumns:     []string{"id", "name", "rules_count", "applied_to_count", "age"},
	SortOption:         config.OptionSortFirewall,
	SortFields:         []string{"id", "name", "created"},

	Fetch: func(s state.State, _ *pflag.FlagSet, listOpts hcloud.ListOpts, sorts []string) ([]*hcloud.Firewall, error) {
		opts := hcloud.FirewallListOpts{ListOpts: listOpts}
		if len(sorts) > 0 {
			opts.Sort = sorts
		}
		return s.Client().Firewall().AllWithOpts(s, opts)
	},

	OutputTable: func(t *output.Table[*hcloud.Firewall], _ hcapi2.Client) {
		t.
			AddAllowedFields(&hcloud.Firewall{}).
			AddFieldFn("rules_count", func(firewall *hcloud.Firewall) string {
				count := len(firewall.Rules)
				if count == 1 {
					return fmt.Sprintf("%d Rule", count)
				}
				return fmt.Sprintf("%d Rules", count)
			}).
			AddFieldFn("applied_to_count", func(firewall *hcloud.Firewall) string {
				servers := 0
				labelSelectors := 0
				for _, r := range firewall.AppliedTo {
					if r.Type == hcloud.FirewallResourceTypeLabelSelector {
						labelSelectors++
						continue
					}
					servers++
				}
				serversText := "Servers"
				if servers == 1 {
					serversText = "Server"
				}
				labelSelectorsText := "Label Selectors"
				if labelSelectors == 1 {
					labelSelectorsText = "Label Selector"
				}
				return fmt.Sprintf("%d %s | %d %s", servers, serversText, labelSelectors, labelSelectorsText)
			}).
			AddFieldFn("labels", func(firewall *hcloud.Firewall) string {
				return util.LabelsToString(firewall.Labels)
			}).
			AddFieldFn("created", func(firewall *hcloud.Firewall) string {
				return util.Datetime(firewall.Created)
			}).
			AddFieldFn("age", func(firewall *hcloud.Firewall) string {
				return util.Age(firewall.Created, time.Now())
			})
	},

	Schema: hcloud.SchemaFromFirewall,
}
