# 使用说明

## 工作原理

```
feeds.txt ──► 采集 M3U/TXT ──► 频道名归一(channels.json) ──► 去重 ──► 按来源权重排序
                                                                      │
epg.json  ──► 并行拉取 XMLTV ──► 按 display-name 映射到自有频道 ID ──► 裁剪/合并
                                                                      │
out/live.m3u · live-lite.m3u · live.txt · ipv6.m3u · epg.xml.gz · stats.json · unmatched.json · probe.json · state.json
```

- **频道 ID 由自己定义**（`channels.json` 的 `id`）：M3U 的 `tvg-id` 与 EPG 的 `<channel id>` 使用同一个值，全程一致，不沿用上游混乱的 ID 体系。
- **不探测线路**：默认只做采集、归一、去重和输出，不检查线路是否可播——GitHub Actions 出口在海外，探测结果不代表国内网络，容易误杀国内可播的线路。同一频道按 `feeds.txt` 中来源的 `weight`（同权重按收录顺序）排序，主列表与 IPv6 列表各取前 `max_lines_per_channel` 条。`-probe` 可手动开启探测，`probe.json`、`state.json` 仅在开启时才有数据。
- **IPv6 分流**：IPv6 线路单独输出到 `ipv6.m3u`，不混进主列表（原因：移动 IPv6 源在非移动网络下大多不可用）。
- **EPG 裁剪**：只保留 `epg_days`（默认 2）天、只看自有频道，按 `priority` 合并后输出 gzip 压缩的 `epg.xml.gz`，体积显著小于源站原始 XMLTV。
- **失败保护**：若某次运行主列表 0 条线路、所有 EPG 源失败或合并后 0 条节目，程序会以非零状态退出，Actions 不会把空结果覆盖到 `output` 分支，保留上一次可用订阅。

## 本地运行

需要 Go 1.22+；只有 `golang.org/x/text`（用于 GBK 解码）一个依赖，首次构建会自动经 `GOPROXY` 拉取，之后可离线。

```bash
go test ./...
go build -o iptv-hub .
./iptv-hub -config . -out out          # 完整流程，约 30 秒（主要耗时在 EPG）
./iptv-hub -config . -out out -no-epg  # 只跑直播源
./iptv-hub -config . -out out -probe   # 可选：先探测线路可播性再输出（Actions 默认不开启）
```

常用参数：`-config` 配置目录、`-out` 输出目录、`-probe`（默认关闭）、`-no-epg`。

## 推送 GitHub 后

1. 新建仓库（建议公开，Actions 免费额度够用），提交本目录全部文件（`out/` 已忽略，不必提交）。
2. `feeds.json` 的 `settings.epg_url` 与 `README.md` 中的链接已指向本仓库（`looomix/iptv-Config`），换仓库或用户名时全局替换即可。
3. 仓库 Settings → Actions → General → Workflow permissions 选 **Read and write permissions**（工作流需要向 `output` 分支 push）。
4. 手动跑一次 Actions（Actions → update → Run workflow），完成后 `output` 分支即出现生成结果。
5. 播放器中填入 README 里的链接即可；`live.m3u` 头部已带 `x-tvg-url`/`url-tvg`，支持自动识别节目单的播放器会自动加载 EPG。

## 目录

| 文件 | 作用 |
| --- | --- |
| `feeds.txt` | 直播上游清单：一行一个源，直接增删行即可增删源；选项 `name=`、`weight=`、`ipv6`、`format=txt`、`ua=`、`encoding=gbk`、`disabled` 都可省略（只有 URL 必填，权重默认 5；`ua=` 值含空格时写成 `ua="Mozilla/5.0 ..."`） |
| `feeds.json` | 只放 `settings` 全局参数（每频道线路数、EPG 天数等；`probe_*` 仅 `-probe` 时使用） |
| `channels.json` | 频道主数据：`id`、`name`（展示名）、`group`、`aliases`（别名）、`logo`、`epg_name`（EPG 里的额外名字）。当前 549 个频道，按 `group_order` 分 13 个内容分类（央视 / 卫视 / 地方 / 新闻财经 / 体育 / 电影剧场 / 少儿动画 / 纪录科教 / 戏曲音乐 / 综艺娱乐 / 付费数字 / 港澳台 / 国际） |
| `epg.json` | EPG 上游（`priority` 越大越优先，高优先级填补、低优先级补缺） |
| `blacklist.txt` | 关键词黑名单，命中频道名或分组即丢弃 |
| `main.go` ~ `publish.go` | 主流程 / 配置 / 归一化 / 解析 / 可选探测 / EPG / 输出 |
| `*_test.go` | 单测：频道名归一、别名冲突、`channels.json` 校验、M3U/TXT 解析、GBK 解码、XMLTV 解析/合并/输出、feeds.txt 解析、可选探测、M3U/TXT 输出 |
| `.github/workflows/update.yml` | 定时任务：构建 → 运行 → 推送 `output` 分支 |

## 增删上游源（feeds.txt）

打开 `feeds.txt`，一行一个源：

```
# 只写 URL 就行，权重默认 5
https://example.com/live.m3u
# 可选选项，顺序随意
https://example.com/best.m3u8 name=best-fan weight=9
https://example.com/txt-source.txt name=some-txt format=txt encoding=gbk
https://example.com/v6.m3u name=some-v6 weight=8 ipv6
```

- **增加**：新起一行写 URL（建议补上 `name=` 方便看日志和 `stats.json`）。
- **删除**：整行删掉。**临时停用**：行首加 `#`，或行尾加 `disabled`。
- `weight` 越大越优先：同频道线路按来源权重排序，取前 `max_lines_per_channel` 条输出。
- 标 `ipv6` 的源全部线路进 `ipv6.m3u`，不混进主列表。
- 推送后 Actions 自动重跑；本机验证：`go test ./... && go build -o iptv-hub . && ./iptv-hub -config . -out out -no-epg`（不探测，几十秒出结果，日志首行会打印 `loaded N upstream feeds from feeds.txt`）。

## 扩展频道

1. 打开 `out/unmatched.json`，按出现次数排序查看没有被归一的上游频道名（里面有 1000+ 个地方台/轮播台/电影台）。
2. 只挑想要的：在 `channels.json` 的 `channels` 里加一条，`aliases` 填上游里见到的写法。
3. 同名变体不用手填：归一化会自动处理大小写、全角、繁简、括号注释（`(1080p)`、`「移动」`）、`HD/FHD/4K/超清/高清/备用/线路N` 等后缀，以及 `CCTV-1/CCTV1/央视一套/中央1台` 这类写法。
4. `epg_name` 用于 EPG 里的叫法和展示名不一致的情况（例如频道展示名 `广东珠江`，EPG 里叫 `珠江`，填 `epg_name: "珠江"` 即可对上）。

改完重跑单测：`go test ./...`（`TestNoAliasCollision` 会拦住别名冲突）。

## 排错

- **某上游总是失败**：看 `stats.json` 的 `feeds[].error`；503/超时通常是上游暂时不可用或对海外/国内单边网络限制，直接在该行行首加 `#` 或行尾加 `disabled`，或等下次运行。
- **某频道没有线路**：看 `stats.json` 里该频道的 `candidates` 是否为 0；为 0 说明上游没有叫这个名字的频道，可用 `unmatched.json` 找到上游写法并补进 `channels.json` 的 `aliases`。
- **频道没有 EPG**：确认 `stats.json` 的 `epg` 源是否成功、`out/unmatched.json` 无关（EPG 未匹配不会进 unmatched）；用 `epg_name` 补映射后重跑。
- **播放器里 EPG 不显示**：确认播放器填写了 `epg.xml.gz` 的完整地址（raw 或代理），且 `live.m3u` 的 `tvg-id` 与 EPG `<channel id>` 一致（本工具保证一致）。
