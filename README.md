# evaldiff

Compare two evaluation runs and flag the cases that regressed.

You change a prompt, rerun the eval set, and need to know what broke before shipping. `evaldiff` reads two run files, matches cases by id, and prints the delta. Two files in, one report out, no database.

## Quick start

```
git clone https://github.com/gqx0/evaldiff
cd evaldiff
go build -o evaldiff .
./evaldiff base.json new.json --threshold 0.02
```

## Run file format

Each run is a JSON document with a model label and a flat list of cases.

```
{
  "model": "webhook-extract-v3",
  "cases": [
    {"id": "stripe-invoice", "passed": true, "score": 0.94},
    {"id": "github-push", "passed": false, "score": 0.41}
  ]
}
```

## Flags

| flag | default | what it does |
| --- | --- | --- |
| `--threshold N` | `0.02` | smallest absolute score delta worth reporting |
| `--json` | off | print the report as JSON instead of text |
| `-h`, `--help` | | print usage and exit |

Case ids must be unique per file. A pass-to-fail flip is always reported; a score drop is only reported when it meets the threshold.

## Output

```
evaldiff threshold=0.0200
base webhook-extract-v2 (128 cases) -> new webhook-extract-v3 (128 cases)
regressed=1 dropped=2 fixed=0 improved=1 added=0 removed=0
regressed  stripe-invoice               0.9400 -> 0.7100 (-0.2300) passed=true->false
```

## Exit codes

| code | meaning |
| --- | --- |
| `0` | no regressions or threshold drops |
| `1` | at least one regressed or dropped case |
| `2` | bad arguments or unreadable run file |

## Tests

```
go test ./...
```

Stdlib only. The diff engine is a single pass over both case lists.
