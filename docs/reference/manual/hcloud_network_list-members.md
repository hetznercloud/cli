## hcloud network list-members

List Network Members

### Synopsis

Displays a list of Network Members.

Output can be controlled with the -o flag. Use -o noheader to suppress the
table header. Displayed columns and their order can be set with
-o columns=alias_ips,id (see available columns below).

Columns:
 - alias_ips
 - id
 - ip
 - status
 - subnet
 - type

```
hcloud network list-members [options] <network>
```

### Options

```
  -h, --help[=true|false]    help for list-members
  -o, --output stringArray   output options: noheader|columns=...|json|yaml
  -l, --selector string      Selector to filter by labels
  -s, --sort strings         Determine the sorting of the result. Allowed fields: id, type, status, ip, each optionally followed by :asc or :desc
      --status strings       Only Members with one of these statuses are displayed
      --subnet strings       Only Members attached to one of these subnets are displayed
      --type strings         Only Members with one of these types are displayed
```

### Options inherited from parent commands

```
      --config string                           Config file path (default "~/.config/hcloud/cli.toml")
      --context string                          Currently active context
      --debug[=true|false]                      Enable debug output
      --debug-file string                       File to write debug output to
      --endpoint string                         Hetzner Cloud API endpoint (default "https://api.hetzner.cloud/v1")
      --hetzner-endpoint string                 Hetzner API endpoint (default "https://api.hetzner.com/v1")
      --http-timeout duration                   Timeout for HTTP requests (default 0 = no timeout)
      --no-experimental-warnings[=true|false]   If true, experimental warnings are not shown
      --poll-interval duration                  Interval at which to poll information, for example action progress (default 500ms)
      --quiet[=true|false]                      If true, only print error messages
```

### SEE ALSO

* [hcloud network](hcloud_network.md)	 - Manage Networks

