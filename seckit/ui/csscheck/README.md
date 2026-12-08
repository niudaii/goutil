# SecOps CSS 红线门禁

从共享库执行，扫描完整源码，不按 Git 新增行过滤，也不读取 baseline 或豁免清单：

```sh
make -C /Users/zp857/workspace/code/golang/goutil/seckit check-ui
```

`check-ui` 先运行 `go test ./ui/...`，再执行检查器。单独执行检查器：

```sh
go -C /Users/zp857/workspace/code/golang/goutil/seckit run ./ui/cmd/csscheck -root /Users/zp857/workspace/code/golang
```

其他工作区可通过 `make SECOPS_ROOT=/absolute/workspace` 指定根目录。命令要求完整 10 站和 goutil 同时存在；缺目录、空源码目录或读取失败返回 2，发现违规返回 1，没有命中返回 0（`go run`/`make` 自身可能将子进程非零码转换为 1/2）。不需要安装新依赖，HTML tokenizer 复用 seckit 已有的 `golang.org/x/net`。

## 检查内容

| 规则 | 可确定的源码模式 |
| --- | --- |
| `flat-container` | card、panel、table、kpi、masthead、topbar、header、frame、container 命名的容器使用非禁用值 `box-shadow`，或对应 React 组件使用 Tailwind 阴影尺寸/任意值工具类 |
| `no-glass` | 非禁用值 `backdrop-filter` / `-webkit-backdrop-filter`，或 Tailwind `backdrop-blur*` |
| `no-pill-badge` | badge、severity、level-tag、status-tag、status-badge、pill、chip 命名的标记使用 ≥999px、≥60rem/em 或 ≥50% 圆角，或使用 `rounded-full`/同类任意值工具类 |
| `no-row-stripe` | tr、td、row 命名的列表行使用彩色左边框或水平 inset 阴影；共享 `--border` / `--grid-line` 分隔线不报错 |

读取 `.css`、HTML `<style>` / `style` / `class`、JS/TS/JSX/TSX 静态字符串与模板字符串、React 字面量 `style={{...}}`，以及 CSS `@apply`。输出文件绝对路径、行号、规则、选择器/文件名和违规值。

共享令牌与站点内 CSS 自定义属性一起解析，检查其所有已知定义，防止深色主题藏入违规。`none`、`!important` 禁用声明、解析为 `none` 的令牌不会误报；`transition: box-shadow` 和注释不会当成样式声明。普通圆点、开关、滚动条圆角不作为药丸；焦点样式、信号点光环、弹出层阴影不按容器阴影处理。单纯 `bg-card` 配色不推断为卡片。

## 10 站对账

源码目录真源是 [suite.go](suite.go)，已按页面入口、embed 和静态路由核对。2026-12-04 修复后本机实测：189 个站点源码文件和共享库 3 个文件均为 0 条命中，整体门禁**通过**。初次检查的 53 条存量违规已通过样式修改消除，检查规则和源码范围未放宽。

| 站点 | 源码（相对工作根） | 文件 / 命中 |
| --- | --- | --- |
| dashboard-cves | `dashboard-cves/web` | 3 / 0 |
| dashboard-pentest | `dashboard-pentest/frontend/src`、`frontend/index.html` | 40 / 0 |
| dashboard-news | `dashboard-news/web` | 3 / 0 |
| dashboard-os | `dashboard-os/pkg/web/templates` | 1 / 0 |
| dashboard-rss | `dashboard-rss/web` | 1 / 0 |
| dashboard-article | `dashboard-article/web/src`、`web/index.html` | 33 / 0 |
| dashboard-leakscan | `dashboard-leakscan/internal/web/assets` | 3 / 0 |
| watch-version | `watch-version/web/src`、`web/index.html` | 33 / 0 |
| watch-cves | `watch-cves/web/src`、`web/index.html` | 35 / 0 |
| watch-rss | `watch-rss/dist`、`watch-rss/internal/adminui` | 7 / 0 |

共享库检查 `ui/secops-tokens.css`、`ui/secops-shell.js`、`ui/auth.html`。watch-rss 的 `dist/` 是直接维护的页面源码，不能排除；内嵌后台与静态后台副本分别计数。其他项目不扫描构建产物、node_modules 和 evidence 备份。

最近一次完整检查输出见 [current-violations.txt](current-violations.txt)。该文件仅为检查快照，检查器不读取它。已修复共享登录卡片与 CVE access-panel 阴影、四个 React 站的 Card/Frame 阴影与 dialog 毛玻璃、leakscan 表头/对话框毛玻璃和行竖线、watch-rss 后台药丸与毛玻璃；保留原有布局、语义色、行状态底色和弹窗遮罩。

## 验证与边界

`go test ./ui/...`、`go vet ./ui/...` 通过。测试覆盖违规与允许值、主题令牌、HTML/React/Tailwind、中文注释后的准确行号，以及完整 10 站夹具中从通过到失败、缺源码时失败。修复后 `make check-ui` 通过，未设置 baseline 或增加违规豁免。

这是源码模式门禁，不是完整 CSS/JS 编译器或浏览器级联计算器。未知外部变量、动态拼接类名/样式、运行期 DOM 写入、复杂变量 fallback、CSS 转义/复杂嵌套、非约定命名容器和构建依赖内样式仍需人工审查；当前也不证明某个被扫描但未使用的组件在线渲染了违规。focus 状态豁免不验证其实际阴影几何。出现新入口或新命名需同步清单与测试。静态声明被后续规则覆盖仍会按源码命中，不模拟级联。

工作根 AGENTS.md 的视觉规则全部保留，尤其是语义色、严重程度列图标/底色、50px 顶栏、1px 细线、4–6px 容器圆角、时间对齐、复制按钮的尺寸及点击不跳动；这些内容不能由当前模式检查完整证明。此次新增本地统一验证入口并修复上述存量样式，没有改 10 站构建配置、部署或远端 CI；未验证线上实际渲染和交互。
