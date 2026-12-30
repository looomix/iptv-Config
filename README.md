# iptv-Config

自用 IPTV 直播源 + EPG 聚合源：采集多个公开上游 → 频道名归一到自有频道主数据 → 去重验活 → 输出 M3U / TXT / XMLTV。上游源清单在同目录的 `feeds.txt`，增删源直接改这个文件。

## 订阅链接

> 仓库：[looomix/iptv-Config](https://github.com/looomix/iptv-Config)。结果在 `output` 分支，由 GitHub Actions 每天北京时间 08:30 / 20:30 更新（也可在 Actions 页手动触发）。

| 用途 | GitHub Raw | jsDelivr 镜像 | gh-proxy 镜像 |
| --- | --- | --- | --- |
| 直播源（每频道最多 3 条线路） | `https://raw.githubusercontent.com/looomix/iptv-Config/output/live.m3u` | `https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/live.m3u` | `https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/live.m3u` |
| 直播源（精简版，每频道 1 条最优线路） | `https://raw.githubusercontent.com/looomix/iptv-Config/output/live-lite.m3u` | `https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/live-lite.m3u` | `https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/live-lite.m3u` |
| 直播源（DIYP / 百川 txt） | `https://raw.githubusercontent.com/looomix/iptv-Config/output/live.txt` | `https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/live.txt` | `https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/live.txt` |
| 直播源（IPv6） | `https://raw.githubusercontent.com/looomix/iptv-Config/output/ipv6.m3u` | `https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/ipv6.m3u` | `https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/ipv6.m3u` |
| EPG 节目单（XMLTV gz，仅含自有频道，今天 + 明天） | `https://raw.githubusercontent.com/looomix/iptv-Config/output/epg.xml.gz` | `https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/epg.xml.gz` | `https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/epg.xml.gz` |
| 生成统计（每频道线路数、延迟、EPG 条数） | `https://raw.githubusercontent.com/looomix/iptv-Config/output/stats.json` | `https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/stats.json` | `https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/stats.json` |

镜像说明：

- **GitHub Raw**：官方地址，更新即时，国内部分网络可能慢或不通。
- **jsDelivr**：`cdn.jsdelivr.net/gh/looomix/iptv-Config@output/<文件名>`，国内较快，但有 CDN 缓存，刚更新完可能要过一阵才生效。
- **gh-proxy**：在 raw 链接前直接拼 `https://gh-proxy.com/`，更新即时；同用法的还有 `https://ghproxy.net/`（即 `https://ghproxy.net/https://raw.githubusercontent.com/looomix/iptv-Config/output/<文件名>`）。以上四种均实测可用。

## 免责声明

本仓库只汇总互联网上已公开的直播源链接与节目单地址，不存储、不录制、不转播任何音视频内容，也不维护任何流媒体服务器。数据来自第三方公开项目，未逐一核实版权归属与稳定性，仅限个人学习、研究与技术测试使用，请于 24 小时内删除，不得用于商业用途。若权利人认为内容不当，请联系删除。使用本仓库任何链接所产生的一切后果由使用者自行承担。

This repository only aggregates publicly available stream URLs and EPG feeds. It does not host, record, or rebroadcast any audio/video content. For personal study and testing only; use at your own risk.
