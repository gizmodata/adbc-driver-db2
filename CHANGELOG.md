# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.3.3] - 2026-12-21

### Fixed

- **Db2 for i: "row decoder out of sync" on queries over catalog views such as `QSYS2.SYSTABLES`.** When a column's CCSID differs from the connection's (there CCSID 28709, the single-byte part of 937), Db2 for i describes it with an MDD + SDA override. The driver took the SDA's FD:OCA representation byte (0x11) as the column's DRDA type, which read it as a nullable zoned decimal; the type now comes from the MDD (VARCHAR) as the DRDA spec and Derby have it. CCSID 28709 is also decoded as code page 37 instead of falling back to Latin-1 ([#14](https://github.com/gizmodata/adbc-driver-db2/issues/14); thanks to [@Dylan-M](https://github.com/Dylan-M) for the report and trace).

## [0.3.2] - 2026-12-14

### Fixed

- **Db2 for i: numeric parameters arrived byte-swapped** (`CAST(? AS INTEGER)` bound to 7 came back as 117440512). The driver declares little-endian client data (`QTDSQLX86`) in ACCRDB but wrote `SMALLINT`/`INTEGER`/`BIGINT`/`REAL`/`DOUBLE` parameters in the *server's* byte order, so every big-endian server (Db2 for i, z/OS, Db2 on AIX) read them reversed. Parameters now always follow the declared client representation ([#12](https://github.com/gizmodata/adbc-driver-db2/issues/12)).
- **Db2 for i: `DATE`, `TIME` and `TIMESTAMP` columns failed Arrow conversion** ("cannot store string in Arrow timestamp[us]"). These values arrive as EBCDIC text from Db2 for i and z/OS and were read as ASCII; they are now decoded from EBCDIC when the bytes are EBCDIC. The USA (`mm/dd/yyyy`, `hh:mm AM`) and EUR (`dd.mm.yyyy`, `hh.mm.ss`) formats are read too, and a datetime in a format the driver cannot read is now a clear error naming the type, not a string handed to Arrow ([#13](https://github.com/gizmodata/adbc-driver-db2/issues/13)).

### Changed

- The "row decoder out of sync" error now names the server product and each column's FD:OCA type and length (no data), so a report without a trace says what was being decoded ([#14](https://github.com/gizmodata/adbc-driver-db2/issues/14)).
- **Dependencies**: toolchain Go 1.27.5 (`go.mod` and CI; the `go` directive stays 1.26.7); golang.org/x/sys v0.51.0, x/mod v0.44.0, x/tools v0.54.0, x/exp to 2026-12-14, google/flatbuffers v26.12.11, zeebo/xxh3 v1.2.0, OpenTelemetry v1.48.0; astral-sh/setup-uv v10.4.2; the adbc-drivers.org validation suite moved to f52b8ce; the test extras accept duckdb 2.0.1 again (Query.Farm now publishes `adbc_scanner` for it).

## [0.3.1] - 2026-11-24

### Fixed

- **Non-Latin text in UTF-8 character columns came back as mojibake.** `CHAR`/`VARCHAR`/`LONG VARCHAR` and character `CLOB` data in a CCSID 1208 (or 0) column went through `decodeMixed`, which also tries an EBCDIC reading and keeps the more "readable" one; for Chinese, Japanese or Korean text the EBCDIC reading won (`中文` came back as `U½ÝWog`). Column data whose CCSID is 1208 is now returned as is when it is valid UTF-8; only bytes that are not valid UTF-8 still go through the old heuristic. Character LOBs on a server whose single-byte CCSID is EBCDIC (Db2 for z/OS, Db2 for i) keep the old decoding, since short EBCDIC text can also be valid UTF-8. DDM-level text (SQLCA message tokens) is unchanged ([#9](https://github.com/gizmodata/adbc-driver-db2/issues/9); thanks to [@shkey](https://github.com/shkey) for the report and fix in [#10](https://github.com/gizmodata/adbc-driver-db2/pull/10)).

## [0.3.0] - 2026-11-20

Option names now follow the [ADBC driver style guide](https://adbc-drivers.org/building-drivers/style-guide.html).
The old names keep working, with a deprecation warning.

### Changed

- **Option names**: every driver-specific option moved from `adbc.db2.*` (the `adbc.` prefix is reserved for the ADBC specification's own options) to the `db2.` vendor prefix, grouped as the style guide asks: query behaviour under `db2.query.*`, bulk ingest under `db2.ingest.*`, plus `db2.tls.*`, `db2.auth.*`, `db2.session.*` and `db2.package.*`. Specification options (`uri`, `username`, `password`, `adbc.connection.*`, `adbc.statement.*`, `adbc.ingest.*`) are unchanged. Old name → new name:
  - `adbc.db2.host` → `db2.host`
  - `adbc.db2.port` → `db2.port`
  - `adbc.db2.database` → `db2.database`
  - `adbc.db2.tls` → `db2.tls`
  - `adbc.db2.tls.ca_cert` → `db2.tls.ca_cert`
  - `adbc.db2.tls.skip_verify` → `db2.tls.skip_verify`
  - `adbc.db2.security_mechanism` → `db2.auth.security_mechanism`
  - `adbc.db2.security_mechanism_active` → `db2.auth.security_mechanism_active`
  - `adbc.db2.current_schema` → `db2.session.current_schema`
  - `adbc.db2.application_name` → `db2.session.application_name`
  - `adbc.db2.connect_timeout` → `db2.connect_timeout_seconds`
  - `adbc.db2.query_block_size` → `db2.query.block_size`
  - `adbc.db2.batch_size` → `db2.query.batch_rows`
  - `adbc.db2.batch_bytes` → `db2.query.batch_bytes`
  - `adbc.db2.trace` → `db2.trace`
  - `adbc.db2.trace_file` → `db2.trace.file`
  - `adbc.db2.package` → `db2.package`
  - `adbc.db2.no_auto_bind` → `db2.package.no_auto_bind`
  - `adbc.db2.ingest.varchar_length` → `db2.ingest.varchar_length`
  - `adbc.db2.ingest.batch_rows` → `db2.ingest.batch_rows`
- **Error messages** start with the driver's slug, `[db2] …`, as the style guide asks (they started with `db2: `, `[Db2] ` or nothing).
- **URI parameters**: `batch_rows`, `block_size` and `connect_timeout_seconds` are accepted alongside `batch_size`, `query_block_size` and `connect_timeout`, matching the new option names. A URI that sets one setting to two different values, under two names (`tls`/`ssl`, `secmec`/`security_mechanism`, `batch_size`/`batch_rows`, …), two spellings (`TLS`/`tls`) or one name twice, is now refused with `INVALID_ARGUMENT` naming the parameters (never their values); before, which one won was random. The same value twice is fine.
- **Upgrade note, current schema**: `db2.session.current_schema` (`adbc.db2.current_schema`) and `?schema=` were ignored before 0.3.0 and are now applied when the connection opens. The schema must exist, or the connect fails with `NOT_FOUND` (`[db2] schema "X" does not exist`), the same check `adbc.connection.db_schema` makes; the name is used as given (quoted), so `schema=sales` means the lower-case schema `sales`. Remove the option, or fix its case, if a connection that worked on 0.2 now fails.
- **Python**: `DatabaseOptions` carries the new names (member names unchanged) and gains `TRACE_FILE`, `PACKAGE` and `NO_AUTO_BIND`; `ConnectionOptions.SECURITY_MECHANISM_ACTIVE` and `StatementOptions.INGEST_VARCHAR_LENGTH` / `INGEST_BATCH_ROWS` replace the reserved placeholders. The `dbapi.connect` docstring no longer names options this driver doesn't have.
- **README and PyPI page**: a badge stating the driver follows the ADBC driver style guide. The PyPI page (`python/README.md`) carries the repository README's branding (badge row with PyPI version, Python versions and downloads, tagline, GizmoData footer and trademark line), with absolute links and image URLs so PyPI shows them, and an Options section.
- **PyPI page**: the package's description on PyPI is now its own Python-only page, `python/README.md` (install, requirements, connect and query, streaming, loading the driver by name), linking to the repository README for other languages, the one-line installer and the full reference; the repository README keeps everything. `python/tests/test_pypi_readme.py` runs every Python example on that page against the live database.
- **README**: installing without Python is one line, `curl https://install.adbc.gizmodata.com/db2 | sh` (Linux, macOS) or `irm https://install.adbc.gizmodata.com/db2.ps1 | iex` (Windows): it installs the release's shared library, checked against its `SHA256SUMS`, and a `db2` driver manifest, so any ADBC driver manager loads it as `driver = "db2"` ([gizmodata/adbc-install](https://github.com/gizmodata/adbc-install)).
- **CI**: a change that touches only documentation (`*.md`, `docs/`, `LICENSE`, `NOTICE`) skips the build and test jobs, and one job, `CI result`, reports on every run and is the only required check. The glibc-2.28 install check retries `dnf install` with fresh metadata, so a mirror serving a broken `repomd.xml` can't fail a build.
- **Dependencies**: Apache Arrow Go v18.8.0 → v18.9.0, klauspost/compress v1.20.0 → v1.20.5, pierrec/lz4 v4.1.29 → v4.1.33, go.yaml.in/yaml v3.0.5 → v3.0.6, golang.org/x/tools v0.52.1-pre → v0.53.0, golang.org/x/exp to 2026-11-20; `toolchain go1.27.4` in `go.mod` (the `go` directive stays 1.26.7) and Go 1.27.4 in CI; zig 0.17.1 for the glibc-2.17 Linux builds; test extras hardcharger[adbc] ≥ 2.13.3 and duckdb ≠ 2.0.1 (released today, and Query.Farm has no `adbc_scanner` build for it yet); the adbc-drivers.org validation suite moved to e4c18a5.

### Fixed

- On Windows, the driver manifest that `python -m adbc_driver_db2 install-manifest` writes also names the library under `windows_<arch>_mingw`, the key R's `adbcdrivermanager` (built with MinGW) looks up, so loading the driver by name from R on Windows works ([gizmodata/adbc-install#10](https://github.com/gizmodata/adbc-install/issues/10)). Run it again to update an existing manifest.
- **Current schema on connect**: `db2.session.current_schema` (formerly `adbc.db2.current_schema`) and the URI's `schema=` parameter were parsed but never applied; the connection now checks the schema exists and runs `SET CURRENT SCHEMA` when it opens, as documented (see the upgrade note above).
- **Security: passwords in URIs.** A URI that fails to parse was echoed whole in the error, password included (`[db2] invalid URI "db2://admin:Pa%ss%word@…"`), and a password with an unencoded `/` could surface in an "invalid port" error. Errors now describe the problem without quoting the URI. Reading the `uri` option back (`GetOption("uri")`) returned the password; it now returns the URI with the password, in the user info and in `password=`/`pwd=` parameters, shown as `xxxxx` (a URI that does not parse is not returned).
- **Tracing**: `db2.trace=false` (or `?trace=false`) together with a trace file turned tracing on or off at random; an explicit trace setting now always decides, and a trace file alone still turns tracing on.

### Deprecated

- The `adbc.db2.*` names above still work, both to set an option and to read it back with GetOption. The first use of each old name in a process writes one line to stderr, `[db2] option "adbc.db2.batch_size" is deprecated; use "db2.query.batch_rows"`; the line names the keys only, never the value. When one call (the options given to `NewDatabase`/`db_kwargs`, or one `SetOptions`) carries both names, the new one wins, whatever the order; across separate `SetOption` calls the last write wins, under either name, and every value is validated. Errors about an old name name the key you wrote.

## [0.2.6] - 2026-11-09

### Changed

- **README**: the PyPI page shows the ADBC conformance badge: the adbc-drivers.org validation suite runs in CI, and every release waits for it.

No code changes.

## [0.2.5] - 2026-11-09

The shared library and wheels now follow the
[ADBC shared-library requirements](https://adbc-drivers.org/building-drivers/shared-library-requirements.html),
and the wheels' platform tags describe the library inside them.

### Fixed

- **The 0.2.4 Linux and macOS wheels were tagged wrong.** The Linux wheels said
  `manylinux2014` (glibc 2.17), but their library needed glibc 2.34, so pip installed them on
  RHEL/Oracle Linux/AlmaLinux 8 and similar, where the driver then failed to load
  (``version `GLIBC_2.32' not found``). The macOS wheel said `macosx_12_0_universal2`, but its
  library is arm64-only and built with Go 1.27, which supports macOS 13 and later. The Linux
  library is now built against glibc 2.17 (`zig cc`), the macOS wheel is tagged
  `macosx_13_0_arm64` (its library's minimum is 13.0), and CI checks the glibc ceiling, the
  macOS minimum and every wheel's tag, and installs and loads the Linux wheels on AlmaLinux 8.
- **The library exports only `Adbc*` symbols**, plus the deprecated `Db2DriverInit`. It also
  exported ~70-250 internal names (`Db2DatabaseNew` and the rest of the Go wrapper, cgo glue such
  as `_cgo_*` and `crosscall2`). `scripts/checkexports` verifies the exports on every platform in CI.

### Changed

- **The GitHub Release attaches `libadbc_driver_db2-<os>-<arch>.tar.gz` archives** (with a
  `.sha256` each, and `SHA256SUMS`) holding `libadbc_driver_db2.so`/`.dylib`/`.dll`, `LICENSE`
  and `NOTICE`, instead of bare libraries named `libadbc_driver_db2-<os>-<arch>.<ext>`. The
  ADBC driver manager derives the entrypoint from the file name, so the old names pointed it at
  `AdbcDriverDb2LinuxAmd64Init` and the like.
- The Python package, the driver manifest written by `install-manifest`, the README and the tests
  use the entrypoint `AdbcDriverDb2Init` (the one the driver manager derives from the file name).

### Deprecated

- The `Db2DriverInit` entrypoint. It still works (existing manifests and code keep loading),
  and will be removed in 1.0. Use `AdbcDriverDb2Init`, or leave the entrypoint out.

## [0.2.4] - 2026-11-09

The driver now passes the open [ADBC validation suite](https://github.com/adbc-drivers/validation)
against a real Db2, and the suite runs in CI as a release gate. It found the bugs below.

### Fixed

- **LOB values in NOT NULL columns lost their first byte.** A `BLOB`/`CLOB` read from a
  NOT NULL column (or expression, e.g. `CAST(... AS BLOB)`) came back without its first byte:
  the driver stripped a null-indicator byte that DRDA only sends for nullable LOB columns.
- **Empty LOBs** (`BX''`, `''` as `BLOB`/`CLOB`) failed the fetch ("cannot store drda.LobRef")
  or came back as the text `{true}`; they now read back as empty values.
- **`CHAR`/`VARCHAR`/`LONG VARCHAR FOR BIT DATA` columns are Arrow `binary`**, as their bytes
  are not text. They were `utf8` columns holding invalid UTF-8.
- **Time-zone-aware timestamps are bound and ingested as UTC.** They were stored as wall time in
  the Arrow type's display zone, so the stored value depended on display metadata (and
  `9999-12-31 23:59:59 UTC` overflowed in `Asia/Tokyo`).
- **An Arrow time with a fractional second is refused** when binding to Db2 `TIME` (whole-second
  precision) instead of being silently truncated.
- Bulk ingest: values longer than a `VARCHAR` can hold (32,672 bytes) get a `CLOB`/`BLOB` column
  instead of failing every row with SQL0302N; a negative decimal scale (`decimal(2,-2)`) becomes
  `DECIMAL(4,0)` holding the same values (it produced invalid DDL); `create` on an existing table fails with `ALREADY_EXISTS` (was `INTERNAL`); appending
  data with a column the table lacks fails with `ALREADY_EXISTS` before inserting (was a
  `NOT_FOUND` from the INSERT); appending to a missing table is `NOT_FOUND`.
- `GetObjects` lists `CHECK` constraints (it read only `SYSCAT.KEYCOLUSE`, which has none).
- An unknown database option is refused with `NOT_IMPLEMENTED` instead of being ignored, so a
  misspelled option fails (standard `adbc.connection.*`/`adbc.statement.*` keys are still
  accepted on the database). Setting `adbc.connection.db_schema` to a schema that does not exist
  fails with `NOT_FOUND` (Db2 accepts it silently).
- `GetInfo` reports the linked arrow-go release (e.g. `v18.8.0`) as the driver's Arrow version,
  not `arrow-go/v18`.

### Added

- `validation/`: the ADBC validation suite (pinned by commit; a test dependency only) with this
  driver's Db2 quirks and per-case query overrides, each with its reason. A new CI job runs it
  against a Db2 container, and the PyPI publish and GitHub Release now wait on it. It fails,
  never skips, when the server is unreachable or nothing passes.

### Changed

- Dependencies: golang.org/x/{exp,mod,sync,sys,tools}, goccy/go-json 0.12.0 and
  klauspost/cpuid 2.4.2 (arrow-go 18.8.0 and arrow-adbc 1.13.0 are already the latest; CI's
  Go 1.27.3 is the latest release). Test extras: pytest 9.2, pandas 3.1.1, Hardcharger 2.10;
  build backend setuptools 84.2.1. The runtime floors (`adbc-driver-manager`, `pyarrow`) and
  Python 3.10 support are unchanged.

## [0.2.3] - 2026-10-27

### Added

- Python 3.15: tested in CI (every OS the tests run on) and listed in the package classifiers.
  Every dependency, test extras included, installs on it.

## [0.2.2] - 2026-10-27

### Changed

- The README's cross-tool examples and the cross-tool tests use
  [Hardcharger](https://gizmodata.com/hardcharger) (GizmoData's DuckDB 2.0 server) instead of
  GizmoSQL: Db2 → Hardcharger streaming ingest, and `adbc_scanner` reads and writes run both
  inside a Hardcharger server and in an embedded DuckDB. Test settings are now
  `ADBC_DB2_TEST_HARDCHARGER_*`; without them the tests start a server from the `hardcharger`
  PyPI package (`pip install -e ".[test,hardcharger]"`). The driver itself is unchanged.
- README: `adbc_scanner` for DuckDB 2.0 and later (and so Hardcharger) installs from the Query.Farm
  extension repository, and its function API takes the attached database's name
  (`adbc_scan('db2', ...)`); the extension removed `adbc_connect` / `adbc_disconnect`, which the
  old example and tests still used. Batch sizing is described against Hardcharger's 64 MiB ingest
  message limit.
- Dependencies: arrow-adbc Go 1.13.0 (was 1.12.0), arrow-go 18.8.0 (was 18.7.0) and their
  dependencies. CI builds with Go 1.27.3 (was 1.26.7; the module's Go 1.26 floor is unchanged).
  Test extras: pytest 9.1, DuckDB 2.0 and pandas 3.1 (Python 3.10 keeps their last releases for
  it). The runtime floors (`adbc-driver-manager`, `pyarrow`) are unchanged, so the wheel still
  installs next to older versions.

## [0.2.1] - 2026-09-30

### Fixed

- **SQL0805N (package not found) now says why the package could not be
  created.** When the dynamic-SQL package (default `NULLID.SYSSH200`) is
  missing, as on Db2 for i / z/OS, the driver binds it automatically; if
  that bind failed (e.g. SQL0552N, no authority to bind, or the `NULLID`
  library missing on Db2 for i), the failure was swallowed and only a
  bare `SQLCODE=-805 ... NULLID.SYSSH200` reached the caller. The error
  now includes the bind failure plus remediation (have a DBA create the
  package, or set `adbc.db2.package` to a collection you may bind in),
  and ADBC errors keep context wrapped around the SQLCA.
- Bind failures report the server's SQLCA (the actual reason) instead
  of the generic `BGNBNDRM` reply message.
- Multi-token SQLCA messages from Db2 LUW (tokens separated by `0xFF`)
  are no longer decoded as EBCDIC garbage (`+!âñ+à` → `NOBIND, BIND`).

## [0.2.0] - 2026-09-01

### Fixed

- **Security — an explicit `adbc.db2.security_mechanism` now fails
  closed.** Previously, when the server refused the configured SECMEC,
  the driver silently renegotiated with whatever the server offered — so
  explicitly requesting `9` (Diffie-Hellman encrypted credentials)
  against a server that only accepts `3` transmitted the password in
  cleartext anyway. Now an explicitly configured mechanism errors with
  "refusing to downgrade" instead; the automatic default (no option set)
  still negotiates the strongest mechanism the server offers. Verified
  at the wire-byte level (`test_security.py`) — with an explicit
  `secmec=9` the password never leaves the client.

### Added

- Read-only connection option `adbc.db2.security_mechanism_active`
  reporting the SECMEC actually negotiated for the session (e.g. `"9"`,
  `"3"`), plus `adbc.db2.batch_size` / `adbc.db2.batch_bytes` are now
  readable via `GetOption`.
- Documentation: SECMEC protects credentials only — data in transit is
  protected by TLS, not by the DRDA security mechanism.

### Changed

- `adbc.db2.batch_bytes` now defaults to **8 MiB** (was unlimited), so a
  single Arrow record batch always fits under common transport limits —
  in particular Flight SQL's 16 MiB gRPC message cap when streaming wide
  tables straight into `adbc_ingest` on another driver. Batches are
  still capped at `batch_size` rows (default 65,536); set
  `batch_bytes=0` to restore unlimited batches.
- CI: semver pre-release tags (e.g. `v1.0.0-rc1`) now create pre-release
  GitHub Releases.

## [0.1.12] - 2026-08-28

### Added
- `batch_bytes` URI parameter / `adbc.db2.batch_bytes` option: approximate
  upper bound on bytes per Arrow record batch (default 0 = only `batch_size`
  applies), mirroring the Oracle driver. Wide tables streamed into GizmoSQL
  (`adbc_ingest(data=cursor.fetch_record_batch())`) previously overflowed
  the Flight SQL client's 16 MiB gRPC message cap with the default
  65,536-row batches; `?batch_bytes=8388608` now keeps every batch under it
  regardless of row width. Verified end-to-end against live Db2 + GizmoSQL.

### Changed
- README: document tuning `batch_bytes` / `batch_size` when streaming wide
  tables into GizmoSQL.

## [0.1.11] - 2026-08-27

### Added

- README + `test_adbc_scanner.py`: document and test writing back to Db2
  through the attached catalog with plain SQL (`USE db2.<schema>;
  CREATE TABLE ... AS SELECT`) and via the `adbc_insert()` function — both
  verified against a live Db2 server.

## [0.1.10] - 2026-08-27

### Added

- `NOTICE` file strengthened with an explicit no-confidential-materials /
  independent-reimplementation statement and a trademark section; it now
  ships inside the wheel (`dist-info/licenses/`).
- README "Provenance & licensing" and "Trademarks" sections and a
  not-affiliated-with-IBM disclaimer.

## [0.1.9] - 2026-08-27

### Fixed
- Db2 for i result descriptors (SQLDARD) were parsed as having no columns,
  which produced an empty Arrow table (0.1.8: a "descriptor mismatch"
  error). The SQLDA layout is now selected per server product: Db2 for i
  sends a null SQLCA, a populated SQLDHGRP with six additional bytes, eight
  (not ten) bytes after SQLCCSID, and two (not three) trailing group
  indicators. Verified against a captured V7R5 trace (108 columns).

## [0.1.8] - 2026-08-27

### Fixed
- Character data from Db2 for i / z/OS is decoded in the server's CCSIDs
  (single-byte CHAR/VARCHAR in CCSIDSBC, e.g. EBCDIC 37; mixed types in
  CCSIDMBC; graphic in CCSIDDBC) instead of being assumed UTF-8 — EBCDIC
  blanks showed up as `@`, letters were garbled. CCSIDs 37/500 (and their
  euro variants) are converted exactly; SQLDA names and SQLCA messages use
  the same rule.
- A result whose SQLDARD column count differs from the QRYDSC field count
  is reported as an error instead of yielding an empty table.

### Changed
- Trace: hex dumps up to 64 KiB (the SQLDARD of wide tables), and the
  parsed column / field counts are logged.

## [0.1.7] - 2026-08-27

### Added
- `adbc.db2.trace_file` (also `?trace_file=`) writes the DRDA trace to a
  file, and `adbc.db2.trace=hex` dumps reply payloads — for diagnosing a
  server from a notebook, where the process's stderr is not visible. The
  trace now also records the driver version, server attributes, and the
  row count decoded from each query block.

### Changed
- A `CNTQRY` reply carrying neither rows nor `ENDQRYRM` is retried a few
  times before the result set is treated as exhausted.

## [0.1.6] - 2026-08-27

### Added
- Zoned decimal (`NUMERIC` on Db2 for i / z/OS, FD:OCA 0x10/0x11 and the
  numeric-character form 0x12/0x13) decoding and parameter encoding; the
  driver failed with "unsupported FD:OCA type 0x10" on such columns.
- Null-terminated (CSTR / NTERMBYTE) and 1-byte-length (LSTR / PSCLBYTE)
  string and byte forms.

## [0.1.5] - 2026-08-27

### Fixed
- Queries opened cursors on package section 65, which is not bound as a
  cursor; Db2 for i refuses that with OPNQFLRM ("open query failure"). All
  statements now use section 1 (a WITH HOLD cursor section in SYSSH200).
- When a reply message such as OPNQFLRM is accompanied by an SQLCA, the
  SQLCA's SQLCODE / message is reported instead of the bare reply code.

## [0.1.4] - 2026-08-27

### Added
- Automatic package binding: when the dynamic-SQL package (default
  `NULLID.SYSSH200`) does not exist on the server — the normal state on Db2
  for i and Db2 for z/OS, which do not ship the CLI packages — the driver
  binds it exactly as IBM's `DB2Binder` does (`BGNBND` / `BNDSQLSTT` /
  `ENDBND`, 65 sections, WITH HOLD cursors) and retries. New options
  `adbc.db2.package` (`COLLECTION.PKGID`, also `?package=` in the URI) and
  `adbc.db2.no_auto_bind`.

### Fixed
- A failed command in a chained request (e.g. a prepare error) could leave
  the driver waiting forever for replies the server never sends.
- The package consistency token is sent as raw ASCII bytes (as JCC does)
  even when the server keeps DDM names in EBCDIC.

## [0.1.3] - 2026-08-27

### Fixed
- Servers that do not accept `CCSIDMGR 1208` (Db2 for i / z/OS) read the
  package name in EBCDIC; the driver kept sending it as ASCII, so every
  statement failed with SQL0805N (package `NULLID.SYSSH200` not found, with
  garbled tokens). The driver now honours the server's EXCSATRD answer and
  encodes `PKGNAMCSN` in EBCDIC when 1208 is not granted.

## [0.1.2] - 2026-08-26

### Added
- Integration test and README section for Columnar's DuckDB `adbc` community
  extension: `read_adbc`, `ATTACH 'profile://…'`, and INSERT / CTAS into Db2
  through ADBC bulk ingest, using the driver manifest + a connection profile.

### Fixed
- String and binary parameter values bound via `Bind`/`BindStream` could be
  read after the bound record was released (garbage or empty values).

### Changed
- README and the DuckDB/GizmoSQL integration test use the `adbc_scanner`
  `CREATE SECRET` + `ATTACH` pattern (query Db2 as an attached catalog) instead
  of `SET VARIABLE`/`adbc_connect`.
- DRDA trace (`adbc.db2.trace`) now includes the SQL text of each statement.

## [0.1.1] - 2026-08-26

### Fixed
- SQLSTATE / SQLERRPROC sent in EBCDIC (Db2 for z/OS, Db2 for i) were passed
  through undecoded; the Python driver manager then failed with
  "bytes must be in range(0, 256)" instead of reporting the SQL error.
  Both are now decoded per the server's CCSID, and the C ABI never emits
  a non-ASCII SQLSTATE.
- macOS wheel is built with `MACOSX_DEPLOYMENT_TARGET=12.0` so it installs
  on macOS 12+ instead of only the runner's release.

## [0.1.0] - 2026-08-26

Built with Go 1.26.7, arrow-adbc v1.12.0, arrow-go v18.7.0.

### Added
- Pure-Go DRDA client for Db2 (`internal/ddm`, `internal/drda`): DSS
  framing with large-object continuation, EBCDIC (CCSID 500) codec,
  EXCSAT/ACCSEC/SECCHK/ACCRDB handshake, SECMEC 3 (cleartext), 4 (user id
  only) and 9 (Diffie-Hellman + DES encrypted credentials), TLS, server
  type-definition (endianness / CCSID) negotiation.
- Streaming cursors (`OPNQRY`/`CNTQRY`) with rows split across query
  blocks handled, warning SQLCAs per row, and LOB data via `EXTDTA`.
- FD:OCA decoding for every Db2 LUW column type: integers, DECIMAL
  (packed), DECFLOAT (DPD), REAL/DOUBLE, BOOLEAN, CHAR/VARCHAR/GRAPHIC
  (UTF-8 / UTF-16), DATE/TIME/TIMESTAMP(0–12), BINARY/VARBINARY, BLOB/CLOB.
- Parameter binding (`SQLDTA`) encoded the way IBM's JCC driver does,
  including out-of-line BLOB/CLOB parameters, with many rows pipelined
  per round trip.
- ADBC driver (`driver/db2`): `db2://` URIs and `adbc.db2.*` options,
  Arrow record-batch streaming, `Bind`/`BindStream`, `GetParameterSchema`,
  `ExecuteSchema`, bulk ingest (create / append / replace / create_append,
  declared temporary tables, auto-sized VARCHARs), transactions and
  isolation levels, `GetInfo` / `GetObjects` (with primary/foreign keys) /
  `GetTableSchema` / `GetTableTypes` from `SYSCAT`, `GetSetOptions`,
  SQLSTATE/SQLCODE error mapping. Passes the `apache/arrow-adbc` Go
  conformance suite.
- Compatibility shims: `SELECT` without `FROM` gets `SYSIBM.SYSDUMMY1`;
  untyped parameter markers (SQL0418N) are retried as
  `CAST(? AS <bound Arrow type>)`.
- cgo c-shared driver library (`pkg/db2`) exporting `AdbcDriverInit` /
  `Db2DriverInit`, and the `adbc-driver-db2` Python wheel with a DBAPI
  module, driver-manifest installer (`python -m adbc_driver_db2 install-manifest`)
  for connection profiles.
- `cmd/drda-sniff`: transparent DRDA-decoding proxy for protocol work.
- Test suites: Go unit + integration tests, Python integration tests, and
  a Db2 → GizmoSQL streaming-ingest test (ADBC to ADBC).
