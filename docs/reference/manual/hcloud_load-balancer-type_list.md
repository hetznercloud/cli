## hcloud load-balancer-type list

List Load Balancer Types

### Synopsis

Displays a list of Load Balancer Types.

Output can be controlled with the -o flag. Use -o noheader to suppress the
table header. Displayed columns and their order can be set with
-o columns=deprecated,description (see available columns below).

Columns:
 - deprecated
 - description
 - id
 - max_assigned_certificates
 - max_connections
 - max_services
 - max_targets
 - name

```
hcloud load-balancer-type list [options]
```

### Options

```
  -h, --help[=true|false]    help for list
  -o, --output stringArray   output options: noheader|columns=...|json|yaml
  -l, --selector string      Selector to filter by labels
  -s, --sort strings         Determine the sorting of the result. Allowed fields: id, name, max_connections, max_services, max_targets, max_assigned_certificates, each optionally followed by :asc or :desc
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

* [hcloud load-balancer-type](hcloud_load-balancer-type.md)	 - View Load Balancer Types

