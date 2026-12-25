# Notice

terraform-provider-vyos, an OpenTofu provider for VyOS\
Copyright (C) 2026 Yurii (freezippo) and contributors

This program is free software: you can redistribute it and/or modify it under the terms of the GNU General Public License as published by the Free Software Foundation, either version 3 of the License, or (at your option) any later version.

This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY; without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the GNU General Public License in the file `LICENSE` for more details.

The source code of each release is at <https://github.com/freezippo/terraform-provider-vyos>, below the tag of the release.

## Material from VyOS

This project contains descriptions of the VyOS configuration commands from [vyos-1x](https://github.com/vyos/vyos-1x).

Copyright (C) VyOS maintainers and contributors <maintainers@vyos.io>

The file `debian/copyright` of vyos-1x gives the license of these files as the GNU General Public License, version 2 or (at your option) any later version. The root of vyos-1x also contains the text of the GNU Lesser General Public License, version 2.1. Copies of these license texts are in `schema/upstream/xml` (`licenses/vyos-1x` in a release archive). This project uses the files under version 3 of the GNU General Public License.

### Copies without changes

| Files | Source |
|---|---|
| `schema/upstream/xml/interface-definitions` | vyos-1x, commit [b9b966a](https://github.com/vyos/vyos-1x/tree/b9b966a1284a8a7ca355a63b4fbaa6a6b9d7110c) |
| `schema/upstream/2026.03/cache.py`, `version.json` | The image VyOS Stream 2026.03, built on 18 March 2026 |
| `schema/upstream/rolling-2026.12.21-1345/cache.py`, `version.json` | The image VyOS rolling 2026.12.21-1345 |

VyOS makes `cache.py` from the interface definitions when it builds an image.

### Files made from this material

We made these files in December 2026. The programs of this project write them:

| Files | Source and changes |
|---|---|
| `schema/upstream/2026.03/tree.json` | `cache.py` in the JSON format, made by `schema/tools/cache2json.py` |
| `internal/schema/definitions.json` | The attributes, help texts and value rules for each resource. The program `cmd/gen` joins the VyOS files with `schema/overlays` and `schema/help.yaml` of this project. |
| `docs/resources/*.md` | The same help texts and rules, with descriptions, notes and examples of this project |

The provider program contains `tree.json` and `definitions.json`. It contains no program code of VyOS.

## Go modules

The provider program also contains the Go modules in `go.mod`. They have their own licenses: MPL-2.0, Apache-2.0, MIT and BSD.

## Relation to VyOS

This is an independent project. VyOS does not maintain, support or approve it. VyOS is a name of its owner, and this project uses it only to tell you which system the provider configures.
