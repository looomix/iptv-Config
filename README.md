# iptv-Config

自用 IPTV 直播源 + EPG 节目单：聚合多个公开上游，统一频道名、去重验活后生成可直接订阅的 M3U / TXT / XMLTV。每 24 小时更新一次（北京时间每天 08:30，也可在 Actions 页手动触发）。

上游清单在仓库根目录的 `feeds.txt`，增删上游源直接改这个文件并提交即可。

## 订阅地址

每个文件都提供 4 条等价地址，选一条复制到播放器即可：

- **jsDelivr**：国内直连速度好，有 CDN 缓存，刚更新完可能要等几分钟到几小时才生效。
- **gh-proxy / ghproxy.net**：GitHub 加速代理，更新即时。
- **GitHub Raw**：官方源，更新即时，国内部分网络可能较慢或打不开。

---

### 直播源 · 完整版 `live.m3u`

每频道最多 3 条线路（多线路备用），带台标、分组与 EPG 绑定。

```text
# jsDelivr
https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/live.m3u
# gh-proxy
https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/live.m3u
# ghproxy.net
https://ghproxy.net/https://raw.githubusercontent.com/looomix/iptv-Config/output/live.m3u
# GitHub Raw
https://raw.githubusercontent.com/looomix/iptv-Config/output/live.m3u
```

### 直播源 · 精简版 `live-lite.m3u`

每频道只保留 1 条最优线路，体积更小，适合弱网或低配设备。

```text
# jsDelivr
https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/live-lite.m3u
# gh-proxy
https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/live-lite.m3u
# ghproxy.net
https://ghproxy.net/https://raw.githubusercontent.com/looomix/iptv-Config/output/live-lite.m3u
# GitHub Raw
https://raw.githubusercontent.com/looomix/iptv-Config/output/live-lite.m3u
```

### 直播源 · TXT 版 `live.txt`

DIYP / 百川格式，按分组列出 `频道名,播放地址`。

```text
# jsDelivr
https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/live.txt
# gh-proxy
https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/live.txt
# ghproxy.net
https://ghproxy.net/https://raw.githubusercontent.com/looomix/iptv-Config/output/live.txt
# GitHub Raw
https://raw.githubusercontent.com/looomix/iptv-Config/output/live.txt
```

### 直播源 · IPv6 版 `ipv6.m3u`

只包含 IPv6 线路，播放设备需具备 IPv6 网络。

```text
# jsDelivr
https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/ipv6.m3u
# gh-proxy
https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/ipv6.m3u
# ghproxy.net
https://ghproxy.net/https://raw.githubusercontent.com/looomix/iptv-Config/output/ipv6.m3u
# GitHub Raw
https://raw.githubusercontent.com/looomix/iptv-Config/output/ipv6.m3u
```

### EPG 节目单 `epg.xml.gz`

XMLTV 格式（gzip 压缩），频道 ID 与上面的直播源一一对应，仅含本仓库频道、今天与明天两天的节目。

```text
# jsDelivr
https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/epg.xml.gz
# gh-proxy
https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/epg.xml.gz
# ghproxy.net
https://ghproxy.net/https://raw.githubusercontent.com/looomix/iptv-Config/output/epg.xml.gz
# GitHub Raw
https://raw.githubusercontent.com/looomix/iptv-Config/output/epg.xml.gz
```

### 生成统计 `stats.json`

记录每个上游源是否拉取成功、各频道线路数与延迟、EPG 条数，用于排查问题。

```text
# jsDelivr
https://cdn.jsdelivr.net/gh/looomix/iptv-Config@output/stats.json
# gh-proxy
https://gh-proxy.com/https://raw.githubusercontent.com/looomix/iptv-Config/output/stats.json
# ghproxy.net
https://ghproxy.net/https://raw.githubusercontent.com/looomix/iptv-Config/output/stats.json
# GitHub Raw
https://raw.githubusercontent.com/looomix/iptv-Config/output/stats.json
```

## 免责声明

本仓库只汇总互联网上已公开的直播源链接与节目单地址，不存储、不录制、不转播任何音视频内容，也不维护任何流媒体服务器。数据来自第三方公开项目，未逐一核实版权归属与稳定性，仅限个人学习、研究与技术测试使用，请于 24 小时内删除，不得用于商业用途。若权利人认为内容不当，请联系删除。使用本仓库任何链接所产生的一切后果由使用者自行承担。

This repository only aggregates publicly available stream URLs and EPG feeds. It does not host, record, or rebroadcast any audio/video content. For personal study and testing only; use at your own risk.
