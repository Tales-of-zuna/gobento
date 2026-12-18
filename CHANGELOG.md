# Changelog

## [0.3.0](https://github.com/Tales-of-zuna/gobento/compare/v0.2.0...v0.3.0) (2026-12-18)


### Features

* **cli:** name the network as the cause when go or npm cannot download ([#52](https://github.com/Tales-of-zuna/gobento/issues/52)) ([f0685bd](https://github.com/Tales-of-zuna/gobento/commit/f0685bd17b645ea31f3fffca96aee36104cc971a))
* **npm:** package gobento for npx ([#44](https://github.com/Tales-of-zuna/gobento/issues/44)) ([fac1a4d](https://github.com/Tales-of-zuna/gobento/commit/fac1a4d00e112d0ac08b65650f7a22ccac9e63a1))
* **website:** show npx on the home page and in the configurator ([#58](https://github.com/Tales-of-zuna/gobento/issues/58)) ([1c030a3](https://github.com/Tales-of-zuna/gobento/commit/1c030a34431884d42d8a75eb87ae5b2e4180a6a7))

## [0.2.0](https://github.com/Tales-of-zuna/gobento/compare/v0.1.0...v0.2.0) (2026-12-18)


### ⚠ BREAKING CHANGES

* newly generated projects define their tables in goose migrations (migrations/00001_init.sql) instead of schema.sql. Existing projects keep working unchanged. To move one to migrations, add the goose module, copy database.go and migrations/ from a newly generated project, keep CREATE TABLE IF NOT EXISTS in 00001_init.sql, and point sqlc.yaml at the migrations directory. Pinning modernc.org/sqlite below v1.62.0 now also needs a github.com/pressly/goose/v3 pin below v3.30.0.

### Features

* gin/chi, new architectures, PostgreSQL, GORM, frontends, Tailwind, and project tooling ([#13](https://github.com/Tales-of-zuna/gobento/issues/13)) ([024ca93](https://github.com/Tales-of-zuna/gobento/commit/024ca9340f35fcc0b3cdb1e673ecadd0b0548668))
* versioned goose migrations in generated projects ([#28](https://github.com/Tales-of-zuna/gobento/issues/28)) ([405066c](https://github.com/Tales-of-zuna/gobento/commit/405066c9e47fddd938563150961830ed30e94829))
* **website:** add the project website ([#7](https://github.com/Tales-of-zuna/gobento/issues/7)) ([28a1d37](https://github.com/Tales-of-zuna/gobento/commit/28a1d37dd84a4057f95276908ac0f8788705868c))


### Bug Fixes

* follow up on the v0.1.0 release ([#11](https://github.com/Tales-of-zuna/gobento/issues/11)) ([2856a2e](https://github.com/Tales-of-zuna/gobento/commit/2856a2ecf0544f8a4771738bade2b49464777c07))
* report Ctrl-C during generation as an interrupt, and add an upgrade guide ([#45](https://github.com/Tales-of-zuna/gobento/issues/45)) ([61506a3](https://github.com/Tales-of-zuna/gobento/commit/61506a35adcec3b232181f5f0cd56b44f53c69fb))

## 0.1.0 (2026-11-03)


### Features

* add the generator foundation and gobento new ([#3](https://github.com/Tales-of-zuna/gobento/issues/3)) ([5f1e115](https://github.com/Tales-of-zuna/gobento/commit/5f1e11591426e7c7998b376f900717997c2e276b))


### Bug Fixes

* **release:** make the first release v0.1.0 ([#6](https://github.com/Tales-of-zuna/gobento/issues/6)) ([9c5c129](https://github.com/Tales-of-zuna/gobento/commit/9c5c129c1f94f743217ccdf685cb98897ca3a05e))
