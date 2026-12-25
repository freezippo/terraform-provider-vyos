# Changelog

## [0.2.0](https://github.com/freezippo/terraform-provider-vyos/compare/v0.1.0...v0.2.0) (2026-12-25)


### ⚠ BREAKING CHANGES

* `facility` is required for each server in `remote`, and `level` is required in `remote.facility` and `local_facility`. VyOS sends nothing to a server without a facility or a level. Add them to the configuration, for example `facility = { all = { level = "info" } }`.

### New features

* add confirm_minutes to restore the old configuration after a loss of access ([2cac05e](https://github.com/freezippo/terraform-provider-vyos/commit/2cac05ebe0c22089da9dc911d1a7978888fc8774))
* add data sources for the configuration and the state of the router ([03496ac](https://github.com/freezippo/terraform-provider-vyos/commit/03496acbb685786292beecbe08d3b10426b751f7))
* require facility and level in vyos_system_syslog ([aec00e6](https://github.com/freezippo/terraform-provider-vyos/commit/aec00e6417d3fa973ef189c38c0b262b5a4b2fcc))


### Corrections

* count the confirmation time also while the computer sleeps ([f0bac9f](https://github.com/freezippo/terraform-provider-vyos/commit/f0bac9f300b300733ae4ad2394b491a355ad5f41))
