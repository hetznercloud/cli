## hcloud inference token create

[experimental] Create an Inference Token

### Synopsis

Create an Inference Token

Experimental: Support for the Inference API is experimental, breaking changes may occur within minor releases.
See https://github.com/hetznercloud/cli/issues/1560 for more details.


```
hcloud inference token create [options] --name <name> --type <type>
```

### Options

```
      --cost-cap string        Monthly cost cap of the Inference Token (excl. VAT)
  -h, --help[=true|false]      help for create
      --label stringToString   User-defined labels ('key=value') (can be specified multiple times) (default [])
      --name string            Name of the Inference Token (required)
  -o, --output stringArray     output options: json|yaml
      --type string            ID or name of the Inference Token's Type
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

* [hcloud inference token](hcloud_inference_token.md)	 - [experimental] Manage Inference Tokens

