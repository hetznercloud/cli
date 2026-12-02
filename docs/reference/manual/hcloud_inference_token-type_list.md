## hcloud inference token-type list

[experimental] List Inference Token Types

### Synopsis

Displays a list of Inference Token Types.

Output can be controlled with the -o flag. Use -o noheader to suppress the
table header. Displayed columns and their order can be set with
-o columns=available,deprecated (see available columns below).

Columns:
 - available
 - deprecated
 - description
 - id
 - kind
 - name
 - price_hourly_gross
 - price_hourly_net
 - price_monthly_gross
 - price_monthly_net

Experimental: Support for the Inference API is experimental, breaking changes may occur within minor releases.
See https://github.com/hetznercloud/cli/issues/1560 for more details.


```
hcloud inference token-type list [options]
```

### Options

```
  -h, --help[=true|false]    help for list
  -o, --output stringArray   output options: noheader|columns=...|json|yaml
  -l, --selector string      Selector to filter by labels
  -s, --sort strings         Determine the sorting of the result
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

* [hcloud inference token-type](hcloud_inference_token-type.md)	 - [experimental] View Token Types

