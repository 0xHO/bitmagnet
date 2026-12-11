# bitmagnet

A self-hosted BitTorrent indexer, DHT crawler, content classifier and torrent search engine with web UI, GraphQL API and Servarr stack integration.

Visit the website at [bitmagnet.io](https://bitmagnet.io).

## Fork notice

This is an independently maintained fork of
[bitmagnet/bitmagnet](https://github.com/bitmagnet/bitmagnet), based on upstream
commit `e31b30d`. It diverges in two ways: storage is MySQL 8 instead of
PostgreSQL, and the product surface is trimmed to the DHT crawler plus HTTP
server. Changes are not merged back upstream; upstream updates are cherry-picked
manually when needed. Fork versions follow the upstream `v0.10.x` line; notable
fork changes are listed in [CHANGELOG.md](CHANGELOG.md). 本 fork 独立维护、不再向
上游合并，升级按上游版本线对照功能选择性摘取。
