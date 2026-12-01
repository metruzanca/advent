# Puzzle catalog data

This directory holds the data shipped inside every `advent` binary.

| File | Contents |
|---|---|
| `puzzles.csv` | 262 puzzles (2015-2025), 22 category flags, timing metrics, description and solution sizes, megathread links |
| `categories.toml` | the 22 category codes with display names, aliases, and rubrics |

## Source

Both files come from u/Boojum's annual "A Categorization and Mega-Guide"
series on r/adventofcode, specifically the 2026 edition,
[524 Stars: A Categorization and Mega-Guide](https://www.reddit.com/r/adventofcode/comments/1y6khlt/).

The timings are derived by the author from
[topaz/aoc-tmp-stats](https://github.com/topaz/aoc-tmp-stats), Topaz's aggregated
and anonymized solve-time dataset. With `group_size` 10, each datapoint is the
average number of seconds for the next-fastest 10 stars, so:

- `P1Lead` / `P2Lead`: average seconds for the **first 10** solvers of part one
  and part two. These are the numbers in parentheses in the guide and the sort
  key for its per-category lists.
- `P2Trail`: average seconds for stars 2491-2500, i.e. roughly the time of the
  2500th part-two star. Used for the "quickest puzzles" lists.

Neither is "how long a human takes". The leading solvers are extremely fast and
the leading number is deliberately resilient to the tiny early-year cohorts.

## Refreshing

`puzzles.csv` is checked in verbatim so the build needs no network access. The
author publishes the same data as a CSV behind an LZMA-compressed paste link in
the post body. To regenerate:

```sh
# 1. Pull the post body (any Reddit mirror works; api.pullpush.io and
#    arctic-shift.photon-reddit.com are the reliable ones).
# 2. Extract the https://topaz.github.io/paste/#<payload> link.
# 3. Decode it:
python3 - <<'EOF'
import base64, lzma, re, sys
frag = open('frag.txt').read().strip()
raw = base64.b64decode(frag + '=' * (-len(frag) % 4))
props, dict_size, _ = raw[0], int.from_bytes(raw[1:5], 'little'), int.from_bytes(raw[5:13], 'little')
d = lzma.LZMADecompressor(format=lzma.FORMAT_RAW,
                          filters=[{'id': lzma.FILTER_LZMA1, 'dict_size': dict_size,
                                    'lc': props % 9, 'lp': props // 9 % 5, 'pb': props // 45}])
sys.stdout.buffer.write(d.decompress(raw[13:]))
EOF
```

Then update `categories.toml` from the guide's six "By Category" comments and
refresh the sha256 in this file. The catalog test asserts the row count, the
year range, and that every CSV flag has a matching category entry, so a bad
refresh fails in CI rather than at runtime.

Current checksum:

```
71dbe5365d49d7bc995b7655884dcb5ef721eef7d478f2f22a2d558137200ccc  puzzles.csv
```
