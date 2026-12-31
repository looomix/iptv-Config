# iptv-Config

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

每频道只保留排序第 1 的线路，体积更小，适合弱网或低配设备。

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

记录每个上游源是否拉取成功、各频道线路数与 EPG 条数，用于排查问题。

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

本项目（`looomix/iptv-Config`）是一个**纯技术性的开源聚合工具**，仅按配置抓取互联网上已公开的直播源清单与 EPG 节目单地址，做频道名归一、去重、排序与格式转换，输出不含任何音视频内容的索引文件。本项目**不提供、不托管、不存储、不缓存、不录制、不转播、不分发**任何音视频流或节目内容，亦不运营任何流媒体服务器；所有链接与节目单数据均来自第三方公开来源，版权归原权利人所有，本项目未逐一核实其版权状态与合法性。

本项目及全部生成文件按**“现状”（AS IS）**提供，不附带任何明示或默示担保（包括准确性、合法性、可用性、不侵权及不含恶意代码）。使用者仅可为**个人学习、技术研究与播放器测试**之目的使用，**不得用于任何商业用途、公开传播、二次分发、规避技术措施或任何违法活动**，并请于获取后 24 小时内删除相关内容、遵守所在地法律法规及上游项目使用条款；因使用本项目产生的一切风险与法律责任由使用者自行承担。

如权利人认为本项目收录的链接或信息侵犯其合法权益，请通过本仓库 GitHub Issues 提交通知（载明权利人信息、具体链接、权属证明及真实性声明），本项目将及时核查并采取删除、断开或屏蔽等措施。

在适用法律允许的最大范围内，作者及贡献者不对因使用或无法使用本项目产生的任何直接或间接损失承担责任；使用者违反本声明或法律法规的，应自行承担全部责任并赔偿作者因此遭受的损失。本声明不构成法律意见，可能随时更新，以仓库 [`DISCLAIMER.md`](DISCLAIMER.md) 中文全文为准。

This repository is a purely technical aggregator that only indexes publicly available stream URLs and EPG feeds; it does not host, record, or rebroadcast any audio/video content. All data belongs to third-party owners. Provided "AS IS" without warranties of any kind. For personal study and testing only — no commercial use, public performance or redistribution; delete within 24 hours. Rights holders may contact us via GitHub Issues for takedown. To the maximum extent permitted by law, the author assumes no liability for any use of this project. See [`DISCLAIMER.md`](DISCLAIMER.md) for the full disclaimer (Chinese version prevails).
