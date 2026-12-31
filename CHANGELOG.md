## Unreleased
[full changelog](https://github.com/sue445/plant_erd/compare/v1.0.1...master)

## [v1.0.1](https://github.com/sue445/plant_erd/releases/tag/v1.0.1)
[full changelog](https://github.com/sue445/plant_erd/compare/v1.0.0...v1.0.1)

* [CVE-2026-56852] build(deps): bump golang.org/x/text from 0.32.0 to 0.39.0
  * https://github.com/sue445/plant_erd/pull/403
* Update dependencies

## [v1.0.0](https://github.com/sue445/plant_erd/releases/tag/v1.0.0)
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.13...v1.0.0)

> [!WARNING]
> **BREAKING CHANGE**
>
> Starting with v1.0.0, plant_erd supports only Linux, Windows, and macOS.
> We no longer publish binaries for FreeBSD, NetBSD, or OpenBSD.

* build: switch `plant_erd-oracle` to purego with `go-oci8` v0.2.0
  * Building `plant_erd-oracle` no longer requires a C compiler or the Oracle SDK.
  * https://github.com/sue445/plant_erd/pull/394
* build!: migrate SQLite to pure Go with `modernc.org/sqlite` and drop unsupported BSD targets
  * https://github.com/sue445/plant_erd/pull/395
* ci!: migrate from gox and ghr to GoReleaser and drop BSD support
  * https://github.com/sue445/plant_erd/pull/397
* Update dependencies

## [v0.4.13](https://github.com/sue445/plant_erd/releases/tag/v0.4.13)
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.12...v0.4.13)

* Introduce gosec
  * https://github.com/sue445/plant_erd/pull/384
* Update dependencies

## [v0.4.12](https://github.com/sue445/plant_erd/releases/tag/v0.4.12)
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.11...v0.4.12)

* Upgrade to Go 1.27 :rocket:
  * https://github.com/sue445/plant_erd/pull/363
* Update dependencies

## [v0.4.11](https://github.com/sue445/plant_erd/releases/tag/v0.4.11)
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.10...v0.4.11)

* [CVE-2026-26958] Bump filippo.io/edwards25519 from 1.1.0 to 1.1.1
  * https://github.com/sue445/plant_erd/pull/320
* Update dependencies

## [v0.4.10](https://github.com/sue445/plant_erd/releases/tag/v0.4.10)
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.9...v0.4.10)

* Upgrade to Go 1.26 :rocket:
  * https://github.com/sue445/plant_erd/pull/318
* Update dependencies

## [v0.4.9](https://github.com/sue445/plant_erd/releases/tag/v0.4.9)
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.8...v0.4.9)

* Upgrade to Go 1.25 :rocket:
  * https://github.com/sue445/plant_erd/pull/289
* Update dependencies

## [v0.4.8](https://github.com/sue445/plant_erd/releases/tag/v0.4.8)
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.7...v0.4.8)

* Upgrade to Go 1.24 :rocket:
  * https://github.com/sue445/plant_erd/pull/262
* Update dependencies

## [v0.4.7](https://github.com/sue445/plant_erd/releases/tag/v0.4.7)
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.6...v0.4.7)

* Upgrade to Go 1.23 :rocket:
  * https://github.com/sue445/plant_erd/pull/253

## [v0.4.6](https://github.com/sue445/plant_erd/releases/tag/v0.4.6)
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.5...v0.4.6)

* Upgrade to Go 1.22 :rocket:
  * https://github.com/sue445/plant_erd/pull/244
* Add golangci-lint
  * https://github.com/sue445/plant_erd/pull/251
* Update dependencies

## v0.4.5
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.4...v0.4.5)

* Build darwin arm64 binary on Apple M1 Runner
  * https://github.com/sue445/plant_erd/pull/242
* Update dependencies

## v0.4.4
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.3...v0.4.4)

* [Oracle] Fix for oracle open cursor and foreign key issue
  * https://github.com/sue445/plant_erd/pull/225
  * https://github.com/sue445/plant_erd/issues/224
* Upgrade to Go 1.21 :rocket:
  * https://github.com/sue445/plant_erd/pull/226
* Update dependencies

## v0.4.3
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.2...v0.4.3)

* [Sqlite3] Fixed. panic: interface conversion when foreign key `to` column is `nil`
  * https://github.com/sue445/plant_erd/pull/211
  * https://github.com/sue445/plant_erd/issues/210
* Upgrade to Go 1.20 :rocket:
  * https://github.com/sue445/plant_erd/pull/208
* Update dependencies

## v0.4.2
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.1...v0.4.2)

* Fix mermaid attribute error and display "not null"
  * https://github.com/sue445/plant_erd/pull/204
* Upgrade to Go 1.19 :rocket:
  * https://github.com/sue445/plant_erd/pull/194
* Update dependencies

## v0.4.1
[full changelog](https://github.com/sue445/plant_erd/compare/v0.4.0...v0.4.1)

* [PostgreSQL] Fixed foreign keys not included in public schema couldn't be retrieved
  * https://github.com/sue445/plant_erd/pull/182
  * https://github.com/sue445/plant_erd/issues/179
* Upgrade to Go 1.18
  * https://github.com/sue445/plant_erd/pull/176
* Support PostgreSQL 14
  * https://github.com/sue445/plant_erd/pull/177
* Update dependencies

## v0.4.0
[full changelog](https://github.com/sue445/plant_erd/compare/v0.3.0...v0.4.0)

* Upgrade to Go 1.17
  * https://github.com/sue445/plant_erd/pull/165
* Support mermaid :mermaid:
  * https://github.com/sue445/plant_erd/pull/170
* Add `--skip-table` argument to `plant_erd-oracle`
  * https://github.com/sue445/plant_erd/pull/171
* Update dependencies

## v0.3.0
[full changelog](https://github.com/sue445/plant_erd/compare/v0.2.4...v0.3.0)

* Add SkipTable patterns parameter
  * https://github.com/sue445/plant_erd/pull/161
* Update dependencies

## v0.2.4
[full changelog](https://github.com/sue445/plant_erd/compare/v0.2.3...v0.2.4)

* Fixed. `plant_erd sqlite3` doesn't work
  * https://github.com/sue445/plant_erd/pull/157
  * https://github.com/sue445/plant_erd/issues/155

## v0.2.3
[full changelog](https://github.com/sue445/plant_erd/compare/v0.2.2...v0.2.3)

* Exclude views on MySQL command
  * https://github.com/sue445/plant_erd/pull/158
  * https://github.com/sue445/plant_erd/issues/156

## v0.2.2
[full changelog](https://github.com/sue445/plant_erd/compare/v0.2.1...v0.2.2)

* Fixed. `version 'GLIBC_2.28' not found error` on Ubuntu 18.04
  * https://github.com/sue445/plant_erd/pull/153
  * https://github.com/sue445/plant_erd/issues/152
* Update dependencies

## v0.2.1
[full changelog](https://github.com/sue445/plant_erd/compare/v0.2.0...v0.2.1)

* Add darwin/arm64 (a.k.a. Apple M1) binary
  * https://github.com/sue445/plant_erd/pull/138
* Upgrade to Go 1.16
  * https://github.com/sue445/plant_erd/pull/137
* Update dependencies

## v0.2.0
[full changelog](https://github.com/sue445/plant_erd/compare/v0.1.1...v0.2.0)

* Support oracle
  * https://github.com/sue445/plant_erd/pull/50
* Update dependencies
  * https://github.com/sue445/plant_erd/pull/51
  * https://github.com/sue445/plant_erd/pull/56

## v0.1.1
[full changelog](https://github.com/sue445/plant_erd/compare/v0.1.0...v0.1.1)

* Resolved. doesn't work darwin bin with sqlite3
  * https://github.com/sue445/plant_erd/pull/49
  * https://github.com/sue445/plant_erd/issues/48

## v0.1.0
* Initial release
