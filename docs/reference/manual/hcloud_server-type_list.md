## hcloud server-type list

List Server Types

### Synopsis

Displays a list of Server Types.

Output can be controlled with the -o flag. Use -o noheader to suppress the
table header. Displayed columns and their order can be set with
-o columns=architecture,category (see available columns below).

Columns:
 - architecture
 - category
 - cores
 - cpu_type
 - deprecated
 - description
 - disk
 - id
 - included_traffic
 - location
 - location_available
 - location_recommended
 - memory
 - name
 - storage_type
 - traffic

```
hcloud server-type list [options]
```

### Options

```
  -h, --help[=true|false]    help for list
  -o, --output stringArray   output options: noheader|columns=...|json|yaml
  -l, --selector string      Selector to filter by labels
  -s, --sort strings         Determine the sorting of the result. Allowed fields: id, name, each optionally followed by :asc or :desc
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

* [hcloud server-type](hcloud_server-type.md)	 - View Server Types

