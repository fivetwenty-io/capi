# CF API V3 Versions

Which CF API V3 version each release of this module (fw-capi) targets, and
which capi-release contains that version. The
[import guide](import-go-library-usage.md#versioning) explains the three
version numbers and shows the last six months of this list.

Last evaluated: CF API V3 3.241.0 on 2026-12-29

| CF API V3 | Contained in capi-release | fw-capi |
|---|---|---|
| 3.241.0 | 1.256.0 (2026-12-29) | 3.241.0 and 3.241.1 (2026-12-29) |
| 3.239.0–3.240.0 | 1.254.0–1.255.0 (2026-12-04 to 2026-12-17) | 3.240.0, 3.240.1 and 3.240.2 (2026-12-24), 3.240.3 (2026-12-29) |
| 3.237.0–3.238.0 | 1.252.0–1.253.0 (2026-11-12 to 2026-12-01) | 3.238.0 (2026-12-01), 3.238.1 (2026-12-09), 3.238.2 (2026-12-24) |
| 3.230.0–3.236.0 | 1.245.0–1.251.0 (2026-09-04 to 2026-10-30) | 3.236.0 (2026-10-30), 3.236.1 (2026-11-11), 3.236.2 (2026-11-19) |
| 3.226.0–3.229.0 | 1.241.0–1.244.0 (2026-07-31 to 2026-09-03) | 3.229.0 and 3.229.1 (2026-09-03), 3.229.2 (2026-09-15) |
| 3.223.0–3.225.0 | 1.238.0–1.240.0 (2026-06-24 to 2026-07-16) | 3.225.0 (2026-07-16), 3.225.1 (2026-07-20) |
| 3.217.0–3.222.0 | 1.232.0–1.237.0 (2026-04-10 to 2026-06-09) | 3.222.1 (2026-06-14), 3.222.2 and 3.222.3 (2026-06-22), 3.222.4 (2026-06-26) |
| 3.216.0 | 1.231.0 (2026-03-24) | 3.216.0 (2026-03-31), 3.216.1 and 3.216.2 (2026-04-02), 3.216.3 (2026-04-11), 3.216.4 (2026-04-24), 3.216.5 (2026-05-26), 3.216.6 (2026-06-10) |
| 3.215.0 | 1.230.0 (2026-03-16) | 3.215.0 (2026-03-31) |
| 3.214.0 | 1.229.0 (2026-03-02) | 3.214.0 (2026-03-31) |
| 3.213.0 | 1.228.0 (2026-02-23) | 3.213.0 (2026-03-31) |
| 3.203.0–3.212.0 | 1.218.0–1.227.0 (2025-10-08 to 2026-02-18) | 3.212.0 (2026-02-25) |
| 3.200.0–3.202.0 | 1.215.0–1.217.0 (2025-08-19 to 2025-09-17) | 3.202.0 (2025-09-17), 3.202.1 and 3.202.2 (2026-02-25) |
| 3.199.0 | 1.214.0 (2025-08-11) | 3.199.0 (2025-08-23) |

- Versions evaluated together share a row, and the module targets the highest
  one in the row. Rows before 3.223.0 are grouped by tag number, because the
  changelog does not say which versions were evaluated together.
- A capi-release date is the day its GitHub release was published (UTC). An
  fw-capi date is the day it was tagged. Pre-release tags are left out.

## CF API V2

capi-release 1.255.0 (CF API V3 3.240.0) is the last one with the
`cc.temporary_enable_v2` property, which lets an operator turn CF API V2 back
on. capi-release 1.256.0 (CF API V3 3.241.0) removes the property, and V2 stays
off. This client uses only V3, so it works with V2 on or off.
