# Supported devices and current scope

[Project overview](../README.md) · [Documentation index](README.md) · [Deployment options](../deploy/README.md)

Implemented:

- TCP NUT-like server on port `3493`
- optional local web status/control server
- multiple virtual UPS devices
- direct `eco-ble` provider for modern EcoFlow power stations
- `upsc`-style commands:
  - `VER`
  - `LIST UPS`
  - `LIST VAR <ups>`
  - `GET VAR <ups> <var>`
  - `GET UPSDESC <ups>`
- simple `USERNAME` / `PASSWORD`
- mock provider
- JSON directory provider for integration testing

Implemented `eco-ble` scope:

- Linux/BlueZ runtime via `tinygo.org/x/bluetooth`
- configured-device discovery by `devices[].mac`
- auth with direct `user_id` or one-time cloud bootstrap from `email/password`
- session modes `0`, `1`, and `7`
- V2 families:
  - DELTA 2
  - DELTA 2 Max / Max S
  - RIVER 2 / Max / Pro
- V3 / `0x13` families:
  - DELTA 3 family
  - DELTA Pro 3 family
  - DELTA Pro Ultra
  - RIVER 3 family
- stale-device handling with `ups.status=WAIT`

Additional serial prefixes reuse existing BLE decoders:

| Models | Serial prefixes | Decoder |
| --- | --- | --- |
| DELTA 3 Classic | `P321`, `P322` | V3 DELTA 3 |
| DELTA 3 Ultra / Ultra Plus | `D751`, `D511` | V3 DELTA 3 |
| DELTA 2 Black (E980) | `R701` | V2 DELTA 2 |
| DELTA 3 1500 | `D365` | V2 DELTA 2 |

These mappings are backed by the corresponding [ha-ef-ble device profiles](https://github.com/rabits/ha-ef-ble/tree/f5455a4a12d3686d3a4d0311920bbee97ecbf9d2/custom_components/ef_ble/eflib/devices).
The [ecoflow-energy-ha model list](https://github.com/shuette42/ecoflow-energy-ha/blob/5be3924422f51e93bf5a75c8547cc2f72da104eb/README.md#supported-devices) independently identifies `P321`, `P322`, and `D511` over its cloud integrations.
They reuse only the daemon's existing read-only telemetry. Hardware compatibility, model-specific outlets, and shutdown behavior are not verified for these prefixes.

Still not implemented:

- legacy V1 devices
- V4 protocol devices
- non-power-station product classes such as WAVE, generators, SHP, STREAM, PowerOcean, and similar
- device control writes such as AC/DC switching or charge-limit updates
- full NUT protocol coverage
- TLS
- verified `upsmon` compatibility in every shutdown mode

This is still an early standalone replacement, but it now includes a direct read-only EcoFlow BLE path instead of requiring an external collector.
