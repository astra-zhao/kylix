# Kylix 技术债务与后续开发清单

> 最后更新: 2026-12-20
> 当前版本: [v0.19.0](docs/v0.19.0.md) 正式版
> 关联文档: [ROADMAP.md](ROADMAP.md), [CHANGELOG.md](CHANGELOG.md), [docs/MOBILE_APPS.md](docs/MOBILE_APPS.md), [docs/MOBILE_COMMANDS.md](docs/MOBILE_COMMANDS.md), [docs/WASI.md](docs/WASI.md)

## v0.19.0 后续验证

- [ ] LLVM 的 JsonIsValid 仅检查首尾字符，继续补齐语法验证以及大整数和嵌套对象的跨后端测试。

## v0.18.0 待验证和扩展

- [ ] 补全需要进一步处理局部同名变量遮蔽、跨文件成员与链式表达式。
- [ ] VS Code 扩展宿主已验证命令参数传递，仍需在编辑器内完成交互调试。当前使用 Delve 终端，未实现独立图形调试适配器。
- [ ] Android NDK 双架构构建和链接、iOS SDK 链接、两端 ARM64 模拟器界面测试已通过。还需验证两端真机。头文件仍由开发者与导出签名同步维护。

## v0.17.0 前端稳定性

- [x] 合并主编译器的三种引号扫描逻辑，按输入位置判断是否跳过注释。自举端同步相邻注释和截断输入诊断。
- [x] 自举 CLI 读文件、解析失败返回 1。[回归脚本](scripts/test_frontend_parity.sh)同时断言退出码、诊断文本和错误时无 IR。
- [x] 原 26 个单文件检查失败中，21 个经符号解析修复后通过，5 个需提供对应单元。[基线与复查方法](docs/v0.17.0.md)
- [x] 桌面 LLVM 链接计划不再把自举内嵌的标准库 IR 字符串当作运行时依赖。

## 🚧 v0.16.0 已知边界（2026-10-11）

- [x] **`kylix mobile`**（doctor / check / serve / build）。`apps/vocab` 的 `.sh` 调用同一套实现。指错的 `ANDROID_NDK_HOME` 不再落到有效的 `ANDROID_NDK_ROOT`。非 macOS 的 iOS 目标在写出 `.a` 之前失败，并写明需要 macOS、完整 Xcode、`xcodegen`。
- [ ] **模拟器 / 真机点击仍是手工步骤。** CI 跑 doctor、check、两种 Android ABI，以及（在 macOS 上）vocab 模拟器 `.a`。不启动模拟器，不点「认识」。
- [ ] **`BootJSON` 仍丢掉 value。** 背单词服务继续用 `BootText`：正文是 JSON，`Content-Type` 是 `text/plain`。
- [ ] **AES / PBKDF2 / BCrypt、httpclient、libpq** 在 android/ios 上仍拒绝。与 v0.15 相同，不是本版要解开的门。

## 🚧 v0.15.0 已知问题（2026-10-09 发版准备时核对代码）

- **HTTP 留在原生壳，这是选型，不是欠账。** `apps/shared/mobilecore.klx` 不含 socket / libcurl / db。android/ios 上调用 `httpclient` 或 libpq 会在链接前被拒绝，不链 `-lcurl`/`-lpq`/`-lcrypto`。SHA-256/MD5 走可移植实现；sqlite 见下一节。
- [x] **JWT refresh**（v0.15 示例已接上）。登录发 24 小时 access（`typ=access`）和 30 天 refresh（`typ=refresh` + `jti`）。`api_refresh` 每个 `jti` 一行，同一用户最多 8 行。`POST /api/refresh` 与 `POST /api/logout` 只撤销提交的那一张。壳用 EncryptedSharedPreferences / Keychain 持久化，冷启动恢复，到期前 60 秒或列表 401 时刷新一次，失败或登出才清本地。开发默认 secret `kylix-admin-dev-secret` 仍只适合 localhost。离线登出删不掉服务器行；同一张 token 并发刷新可能留下两个后继；过期行要等该用户下次发 token 才扫掉。模拟器上的冷启动未跑。
- [ ] **bootstrap 烘焙的 CSRF 没有 `/api` 豁免。** 宿主 `pkg/boot/csrf.go` 与 LLVM `emitBootCsrfCheckBody` 已跳过 `/api` 与 `/api/`。`src/stdlib_ir.klx` 里的 `@__kylix_boot_csrf_check` 要等下次 `scripts/rebake_stdlib_ir.sh` 才带上。admin CI 用宿主编译器，不受影响。本轮不重烘。
- [ ] **模拟器 / 真机登录未跑。** 入库环境没有 NDK，也不是 macOS。宿主证明是 `apps/shared/host_check.sh`。验收命令在 `docs/MOBILE_APPS.md`。
- [x] **LLVM `req.Header` / `req.Query` 固定 128 字节缓冲**（v0.15 已改为 `vLen+1`）。HS256 token 约 151 字节，旧缓冲会在 `/api/notes` 上写爆堆。路由参数缓冲 `malloc(128)` 未动。
- [ ] **`req.BodyText` 只在宿主编译器**。Go `Request.Body()` 仍返回 `[]byte`（JSON/multipart 要用字节）；Kylix 侧用 `BodyText()` 拿字符串，LLVM 与 `req.Body` 同一次 load。`src/llvmgen.klx` 还不认这个名字，bootstrap 编译 admin 会失败。admin CI 用宿主。
- [x] **wasm32-unknown-wasi 纯逻辑子集**（v0.15）。triple、12 个 preview1 导入、LLVM 最小运行时、Go `//go:wasmimport`。验收 `examples/wasi-logic/check.sh` 与 CI `wasi-wasm32`。下面几条是这条目标的边界，不是链接失败：
- [ ] **WASI 堆是 8MiB bump，`@free` 是空操作。** `proc_exit` 丢掉实例。`--gc=boehm` 直接拒绝（没有 libgc）。
- [ ] **wasm 上 setjmp 不捕获。** `@setjmp` 返回 0，`@longjmp` 与未捕获异常走 `proc_exit(70)`。exc 没有改成错误码返回。
- [ ] **LLVM `uses wasi` 只有 Stdout / Stderr / Getenv / ClockMonotonic / ClockWalltime / WasiExit。** Args、Environ、Stdin、ReadFile、WriteFile 在 LLVM 目标上是编译错误。文件与参数在 `pkg/wasi` 的 `GOOS=wasip1` 里，路径相对预打开 fd 3，绝对路径不可用。
- [ ] **浮点 WriteLn 是 6 位小数、去掉末尾的 0**，不是 `%.17g`。
- [ ] **这条目标不链 libcrypto / sqlite / curl / libm，也不导入 DOM。** `--wasm` 仍是 Go `GOOS=js`。导入表不是完整的 preview1（无 socket、无 poll）。

本文档记录 v0.3.1 之后的已知缺陷、功能缺口和工程质量改进项，包含修复状态追踪。

---

## 🚧 v0.14.0 已知问题（2026-10-07 发布后核对代码）

### 编译器 / 链接

- [ ] **`--shared` 只在 LLVM 后端生效**：flag 定义在 `cmd/kylix/cmd_build.go`，并写入 `compiler.Options.Shared`。读取点只有 `pkg/llvmgen/compile.go` 与 `pkg/llvmgen/codegen.go`。Go 后端路径不读该字段，不加 `--backend=llvm` 时不会产出动态库。
- [x] **stdlib android/ios 平台分支**（v0.15）：datetime 显式 `localtime_r`；`GetTempDir` 在 android 为 `/data/local/tmp`、在 ios 为 `confstr(65537)`；net 的 `SO_REUSEADDR` android 用 Linux 常量、ios 用 Darwin 常量；exc 用 `setjmp`。SHA-256/MD5/HMAC 链 `portable/hash.c`。ios sqlite 链系统 `libsqlite3.tbd`。android sqlite 编译 amalgamation（`scripts/fetch_sqlite_amalgamation.sh`，源文件不入库）。
- [ ] **移动端仍不链桌面密码学与 HTTP 栈**：`AesEncrypt`/`Pbkdf2*`/`BCrypt*` 在 android/ios 上编译期报错（没有 OpenSSL，也没有 CommonCrypto/Keystore 绑定）。`httpclient` 与 libpq 在链接前拒绝。这是 [docs/MULTIPLATFORM.md](docs/MULTIPLATFORM.md) 的门，不是把 `-lcurl`/`-lcrypto`/`-lpq` 链进手机。
- [ ] **iOS 链接要求 macOS 主机**：`targetOS == "ios"` 且 `runtime.GOOS != "darwin"` 时 `compile.go` 返回 `IosHostError`。首行仍是 `ios cross-link requires a macOS host with Xcode command line tools`。v0.16.0 起同一条错误还写明完整 Xcode 与 `xcodegen`，并在写出 `.a` 之前返回。
- [x] **移动端产物 CI 门禁**（v0.15）：`ci.yml` 的 `mobile-android`（ubuntu-latest，NDK r26d）检查 arm64/amd64 ELF `.so` 与动态导出；`mobile-ios`（macos-15）检查 `.a` 符号并用 Xcode SDK 做链接冒烟。模拟器/真机上的登录流程仍未自动化，见下一条。

## 🚧 v0.13.0 已知问题（2026-09-24，H5 开发中发现）

### 框架/编译器

- [ ] **MIME 表两端漂移**：Go `mimeFor`（16 项）vs LLVM `emitBootMimeSelect`（11 项）——LLVM 缺 `.gif/.xml/.pdf/.woff/.woff2/.mjs`；v0.13.0 已对齐 `.json` 的 charset 但其余仍未同步。修复方向：MIME 表抽入 `internal/` 共享包（同 entitymetaapi 模式）。
- [ ] **`.webmanifest` MIME 未加**：PWA manifest 用 `.json` 规避；如需 W3C 推荐的 `.webmanifest` 扩展名，两端各加一条 `application/manifest+json`。
- [ ] **SW scope 局限于 `/static/`**：离线壳页面（页面本体离线可用）需要根路由 sw.js + `Service-Worker-Allowed` 头——归 v0.15+。
- [ ] **`[Embed]` 的 bootstrap 形态未实现**（沿 v0.12.0）：bootstrap 编译器不认程序头属性。
- [ ] **`[Embed]` 二进制烘焙的 LLVM strlen 截断已修**（v0.13.0 加了 `@__kylix_embed_sizes` + `__kylix_embed_size`），但 Go 端 `ReadFile` 对二进制烘焙内容返回的 string 是 byte-safe 的（goStringLiteral 转义后 JSON 缓存也安全）——**此条目确认已修，留档备查**。

### 应用

- [x] **JWT refresh token**：v0.15 示例已用 `JwtSign` 的 extra claims（`typ` / `jti`）加上 `api_refresh`（每 jti 一行，每用户最多 8）做轮换和登出。见文首 v0.15 条目。开发默认 secret 未改。
- [ ] **登录限流可被 XFF 伪造绕过**：`ClientIP` 取 XFF → X-Real-IP → unknown，仅在可信反向代理后有效。直连部署时需配合防火墙规则。
- [ ] **限流窗口不可手动清除**：只能等 15 分钟自然过期；管理端无「解除限流」操作（审计需要保留失败记录）。

## 🚧 v0.12.0 已知问题（2026-09-22，KylixAdmin P5 开发中发现）

### 数据库

- [ ] **LLVM 端 `orm` 模块仍不存在**：`QueryBuilder`/`MigrationManager`/`Transaction` 只有 Go 实现且未暴露给 Kylix（`TORM` 等类型无映射）。v0.12.0 的迁移体系因此是**另起**的 `[Entity]` 驱动实现（`apps/admin/lib/migrate.klx`），而非复用 `stdlib/orm_migrate.go`（后者无 pg 分支、无事务、LLVM 端零实现）。
- [ ] **Kylix 层无事务桥接**：Go 有 `Database.Begin`，LLVM 端零事务 API。多表写入（roles 的「先删后插」权限矩阵）在极端失败下可能留下空权限集。
- [ ] **元数据不表达复合主键/外键/列长度**：`ormEntity.PKColumn` 是单列；`user_roles`/`role_permissions` 因此保留手写 DDL。`maxlen=N` 只是校验注解，不映射成 `VARCHAR(n)`。
- [ ] **迁移只 ADD COLUMN**：删列/改类型/加主键/加外键都不自动做；类型漂移只告警。生产环境的破坏性变更需要人工迁移脚本（当前无「导出迁移脚本」能力）。
- [ ] **Windows 的 db 模块不可用**（沿 v0.7.1）：mingw sysroot 无 sqlite3/libpq；`--target windows` 下 db 相关程序无法链接。Windows 请用 Go 形态。
- [x] ~~跨 unit 零参函数调用丢括号~~（**v0.12.0 实测已不复现**：两形态的 `Zero()` / `Zero() + X` 调用点均正确带括号，见 `generator_expr.go` 的调用发射。该条目为陈旧记录，已删除。）

### 语言/编译器

- [ ] **Kylix 字符串字面量没有转义**（沿 v0.11.0，v0.12.0 影响扩大）：词法器遇 `'` 即结束，SQL 里的 `''` 写不出来。v0.12.0 的 `?`→`$n` 改写因此**不能放在 Kylix 侧**（`?` 可以合法出现在 SQL 字面量里），改在 db 层单一咽喉点完成——Go 与 LLVM 各实现一次同样的规则（跳过字面量、处理 `''`）。
- [ ] **`FloatToStr` 两端实现不同**（沿 v0.11.0）：任何浮点进入渲染输出都会让双端 diff 分叉；pg 的 `numeric` 列经 Go 会变 `[]byte`（已归一成 string），经 LLVM 按「其余 OID → text」处理，两端一致但都**不是数字**。
- [ ] **`[Embed]` 的 bootstrap 形态未实现**：`src/llvmgen.klx` 不认识程序头属性；bootstrap 编译含 `[Embed]` 的程序不会烘焙文件（admin 不在 bootstrap sweep 范围内，故未暴露）。
- [ ] **`[Embed]` 的内容在编译期固定**：改模板必须重新编译（已在 ADMIN_DEPLOY.md 的排障表里写明）。

### 应用

- [ ] **E2E 的形态数在增长**：23 场景 × 4 形态（sqlite/pg × Go/LLVM）+ 迁移检查 + 自包含检查，墙钟时间随之上升；已拆成两个 CI job，但再扩形态需要重新考虑编排。
- [ ] **`req.Form` 两端语义不同**（沿 v0.11.0）：Go 回退 URL query，LLVM 只查 body。应用层纪律：GET 用 `req.Query`、POST 用 `req.Form`。

## 🚧 v0.11.0 已知问题（2026-09-21，KylixAdmin P3+P4 开发中发现）

### 语言/编译器

- [ ] **Kylix 字符串字面量没有转义**：词法器（`lexer/lexer.go` `readSingleQuotedString`）遇 `'` 即结束，因此**写不出含单引号的字符串**——SQL 里的 `''`（空串字面量）无法表达。v0.11.0 的规避：CRUD 引擎用 `length(?) = 0` 代替 `? = ''`，用纯 Kylix 整数换算代替 `strftime('%Y-%m-%d', ...)`（格式串也无法内联）。修复方向：支持 `''` 转义（Pascal 惯例）——**属于语言语义变更，须在 1.0 API 冻结前决定**。
- [ ] **`stored` 是关键字**（`token.STORED`，property 修饰符），却极易被当作普通标识符使用——v0.11.0 中 `stored: String` 局部变量直接导致解析器报 "no prefix parse function"。修复方向：关键字误用时给出「这是保留字」的明确诊断（当前只有晦涩的解析错误）。
- [ ] **`array of Variant` 不能标注在函数参数/返回值上**：`DbQueryRows` 的 Go 类型是 `[]map[string]interface{}`，无 Kylix 标注可复现 → 行切片无法跨函数传递（CRUD 引擎因此把查询下沉进渲染函数）。修复方向：为行类型引入具名 Kylix 类型（如 `TRowSet`）。

### LLVM 后端

- [ ] **multipart 表单在 LLVM 端不可用（两重）**：(1) CSRF 门用 urlencoded 解析器读 `_csrf`，multipart body 上永远取不到 → 403；(2) multipart 解析按 NUL 截断二进制。v0.11.0 的头像上传因此改走 base64 + urlencoded。修复方向：CSRF 校验回退查 `mpFields` htab + 长度感知的 multipart 存储（**动安全关键路径，需专门 PoC**）。
- [ ] **`FloatToStr` 两端实现不同**（Go `%v` 最短往返 vs LLVM `%.17g`）：`FloatToStr(0.1)` 分别是 `0.1` / `0.10000000000000001`。任何浮点进入渲染输出都会让双端 diff 分叉——v0.11.0 的仪表盘因此全程整数几何。修复方向：LLVM 端改用最短往返格式化（如 `%.17g` 后回缩）或统一到 `%g`。
- [ ] **`BootPagerHTML` 带 query 的 base 两端不一致**：Go 走 `url.Values.Encode()`（按键排序 + 百分号编码），LLVM 原样追加 `&page=N`。v0.11.0 的 CRUD 引擎因此自带分页器。修复方向：把 Go 的 `Page.PageURL` 改为原样拼接（5 行），或 LLVM 端复刻排序/编码。
- [ ] **未知方法名静默降级**：`emitBootRequestMethodCall` 的 `default:` 分支发 `inttoptr i64 0 to ptr` —— 方法名拼错不报错、运行期段错误。修复方向：未知 TRequest/TResponse 方法名给编译期错误。
- [ ] **`[Entity]` 元数据在 bootstrap 形态缺失**：`src/llvmgen.klx` 无元数据扫描，bootstrap 编译含 `[Entity]` 的程序不注册元数据（admin 不在 bootstrap sweep 内，故未暴露）。

### 应用/框架

- [ ] **Kylix 层无事务桥接**：Go 有 `Database.Begin`，但未暴露给 Kylix；LLVM 端零事务 API。CRUD 引擎的多表写入（roles 的「先删后插」权限矩阵）在极端失败下可能留下空权限集。
- [ ] **`req.Form` 两端语义不同**：Go 依次回退 urlencoded body → multipart → **URL query**；LLVM 只查 urlencoded body。应用层纪律：GET 参数用 `req.Query`、POST 字段用 `req.Form`（CRUD 引擎已遵守并文档化）。
- [ ] **CRUD 引擎规模上限**：搜索列 ≤3、表单可写列 ≤8（调用点实参个数静态，靠分支/占位保持固定），实体 ≤64、列 ≤512（LLVM 固定数组）。超出需扩常量与分支。
- [ ] **文档债**：`docs/ORM_GUIDE.md`（523 行）描述的是**从未 ship** 的 `TORM/TQueryBuilder` API（`examples/orm_example.klx` 自述 never shipped）；`stdlib/klx/web.klx` 的 `File/SaveFile/Download/FileBytes` 声明与实际签名不符；`stdlib/klx/template.klx` 缺 `AddVariant/SetContext/AddListLen/AddTemplate/HasTemplate`。修复方向：随 1.0 文档审查一并处理。

## 🚧 v0.9.0 已知问题（2026-09-16，P2 boot server 实施后）

- [x] **~~bootstrap 端 boot server（example60 sweep SKIP）~~（v0.9.0 P2 已实施）**：提取器 boot 段（固定 define 烘焙 + 程序符号排除）+ `src/llvmgen.klx` 注解装配 17 方法 + TResponse fluent 6 方法（BootFmtConst 常量机制）+ cover_boot.klx 重烘覆盖（179 签名）；example60 sweep SKIP 解除转 E2E（56 PASS + 1 SKIP）；IR 不动点保持（gen1 ≡ gen2，267,261 行）。
- [x] **~~重烘链路断裂：cover.klx 未入库~~（v0.9.0 P2 已修）**：`scripts/cover.klx` 入库 + `scripts/rebake_stdlib_ir.sh` 一键重烘（含 verify 门）+ `scripts/cover_boot.klx` boot 动词覆盖。剩余小尾巴：cover.klx 仍为手写（非按 StdFnNames 机械生成），提取器段表手工同步（新增 stdlib 段时需改 SEGMENTS/sym_seg）——低风险，新增模块时顺带处理。
- [ ] **bootstrap 端 boot server 功能债（host 专属，bootstrap 缺省 stub）**：`TResponse.FileBytes/Download/Csv`、`[Role]` 守卫（BootEnforceRole 无烘焙 define）、组件 DI 装配（BootRegisterInstance）——程序使用会 emit undefined 符号，**编译期即报错**（不静默错译）。修复方向：host 覆盖程序补 define 重烘 / emitter 端 stub。
- [ ] **bootstrap emitter 无 verify 门**：bootstrap sweep 的 llc 不带 -disable-verify（正确），但 host 自身编译链（`kylix build --backend=llvm`）默认 -disable-verify 求性能——两次潜伏 SSA bug（IsIP step phi / session expKey）均由 verify 门/烘焙链路抓获，说明 host 快路径存在放过坏 IR 的风险窗口。修复方向：`--debug` / CI 抽查走 verify。

## 🚧 v0.7.1 已知问题（2026-09-09，P0b regex 引擎开发中发现）

- [x] **~~bootstrap 自编译 example61 非确定性段错误~~（2026-09-10 已修）**：`--emit-llvm stdlib/regex_engine.klx example61` 约 35% 崩溃（P0b sweep 侥幸通过；A/B 对 407ddf7 构建 BOOT 同样 7/20 崩，与 P1 改动无关）。根因三环：(1) `EmitCall` 参数表达式含嵌套调用时重入并重置共享字段 `self.LastArgTypes`，外层继续 append 导致长度与 `args` 错配；(2) `EmitPlainCall` 的 coerce 检查写成**复合 `and`**（bootstrap 不短路，坑清单明令禁止的模式漏网），边界检查失败时 `LastArgTypes[i]` 照样求值 → 读到 malloc 垃圾；(3) 垃圾值是否可解引用取决于 ASLR → 非确定性 strcmp BUS。修复：arg 类型收集进局部数组再赋回字段 + 复合 `and` 改嵌套 if（`src/llvmgen.klx`），修复后 30/30 稳定

### net 模块限制（P1 Winsock 真实现，2026-09-10）

- [ ] **websocket Windows target 下为 typed stub**：WS 握手 helper 依赖 unix socket 签名（i32 fd），Windows 分支在 `emitWebsocketCall` 顶部短路（求值参数后返回空串/void）——IR 形态合法、链接不炸，但 WS 功能在 Windows 不可用。修复方向：WS helper 也走 `__kylix_net_*` wrapper（P1 已铺垫，工作量中等）
- [ ] **DnsLookup / UDP 函数仍为 not-implemented stub**（两端同样）；TcpDial 仅支持点分十进制 IPv4 字面量（inet_pton 直转，无主机名解析）
- [x] **~~Windows 真机验收未做~~（v0.7.1 P3 编写，v0.9.0 起真实跑通）**：CI llvm-windows job（windows-latest runner = 真 Windows 环境）跑 net 双进程 Winsock echo 全链路（WSAStartup/listen/accept/dial/write/read）+ example61 regex 引擎 + 4 代表教程。**勘误（v0.9.0）**：v0.7.2 起 ci.yml YAML 语法错误使整个 workflow 0s 失败，本 job 直到 v0.9.0 修复前从未真实执行过（v0.7.1 的"✅"实为 macOS 交叉预验证）；顺带破案 llvm-mingw Windows 原生 zip 无 llc.exe → 编译器加 `clang -x ir -c` 回退（见 CHANGELOG v0.9.0）

### Windows target 限制（P2 交叉链接，2026-09-10）

- [ ] **crypto / db / httpclient 模块在 Windows target 不可用**：三者依赖 OpenSSL/sqlite3/curl 的 unix 形态库，mingw sysroot 里没有——链接已按 `targetOS != "windows"` 门控跳过这三个 `-l`（避免炸链接），但 IR 里这些符号仍会未解析。需要时可在真机用 mingw-w64 自编译这三个库塞进 sysroot，或用 Windows 原生 API 重写（bcrypt/ winhttp 等，工作量大）。websocket 同上（typed stub）
- [ ] **交叉产物未在真机运行验收**：llvm-mingw 交叉出的 .exe（PE32+ console）仅做形态验证（`file` + 符号检查），真机运行 + net echo 待 CI llvm-windows job（P3）
- [x] **~~SO_REUSEADDR 常量不可移植~~（已修）**：旧代码统一用 Linux 常量 SOL_SOCKET=1/SO_REUSEADDR=2，macOS/BSD/Windows 实际是 0xffff/4——setsockopt 静默无效，TIME_WAIT 30s 内 rebind 必 EADDRINUSE。现按 targetOS 选常量（`emitNetReusePrim`）

### host Go 后端 codegen 限制（regex_engine.klx 开发中实测发现，暂不修、已按模式规避）

- [ ] **多返回函数中 `result := (a, b)` 被无条件翻译成 `return`**：Go 后端对多返回函数体内的元组赋值一律发 `return a, b`，不看位置——写在函数**开头**的初始化赋值会把其后所有语句变成死代码（regex 引擎 RECompile/REFindAt 首版全 F 的根因）。规避模式：嵌套 if 守卫 + 末尾单点/双分支 `result := (…)` 赋值。修复方向：仅当元组赋值位于函数出口（或后继无语句）时才发 `return`，否则发 `a, b = …` 多重赋值
- [ ] **多返回函数中 `exit` 翻译成空操作**（静默跳过）：`exit` 在多返回函数体内生成空语句（Go 后端不知 exit 该返回什么元组）——`if bad then exit;` 的守卫静默失效。规避模式同上（嵌套 if + 末尾单点赋值，绝不用 exit）。修复方向：exit 在多返回函数中报编译错误（比静默跳过好），或要求显式 `exit(x, y)`
- [ ] **跨单元零参函数调用丢括号**：`Sprintf("%d", ZeroArgFnFromOtherUnit)` 把函数值当参数打印（不发调用括号）——同单元/类方法不受影响。regex 引擎所有公开函数均 ≥1 参数规避。修复方向：标识符解析时查跨单元函数表，已知函数名补 `()`
- [ ] **`SetLength(arr, n)` 三端支持不完整**：bootstrap emitter 无 SetLength（regex 引擎全程用 `append` 规避）；数组结果在 procedure 内局部接收（数组作参数传递另有形态限制）。与既有「array-of-String 方法参数链式传递不可 lower」同族

---

## 🚧 v0.7.0 已知问题（2026-09-06）

### P3 页面框架完善限制

- [ ] **bootstrap 端 boot server / Redirect / 错误页不支持**：bootstrap emitter 的 boot 系列仅 BootText/BootHTML stub（P2 BootStatic 同），BootRun 无真体——KylixBoot 无 Go E2E 仅 host LLVM 端可用。若未来 bootstrap 需 boot server，需把 stdlib_boot_http.go 的 BootRun/read_headers/parse_request/route_lookup/serve_static 全套发射逻辑移植进 src/llvmgen.klx（或烘焙进 stdlib_ir.klx）
- [x] **~~v0.5.x Go 自繁殖路径（gen1.go → go build）已腐化~~（v0.7.2 处置完毕）**：host Go 后端对 9 文件清单（含 v0.6.9 新增的 stdlib_ir.klx）生成 Go 代码编译不过（`StdIrInit` undefined + 多态 gate 不一致 7 处：`*TBlockStatement is not an interface`）。v0.6.9 起 bootstrap 闭环是 Go-free 的，此路径无存在价值——**v0.7.2 处置：(1) bootstrap `src/main.klx` 非 `--emit-llvm` 调用改为显式报错 `error: the bootstrap Go-codegen path is retired; use --emit-llvm`；(2) CI selfrepro job 改走 `--emit-llvm` IR 链（gen1 ≡ gen2 逐字节不动点，真验证）**。`src/generator.klx` 的 Go emitter 代码保留（自举编译器组成部分），只是不再从 main.klx 调用。若未来恢复：Go 路径需跳过/适配 stdlib_ir.klx + 修 `as` 发射（操作数类型已知具体时发直赋值）
- [x] **~~bootstrap Go codegen 路径（main_self 无 --emit-llvm）在 Linux 上输出损坏~~（v0.7.2 随路径退役一并处置）**：Linux 构建的 main_self 对含引号字符串常量的程序生成损坏 Go 代码（`fmt.Println("Hello")` → `@p[ :=`）。该路径自 v0.6.9 起不再参与验证，v0.7.2 已在 bootstrap `src/main.klx` 显式退役（非 `--emit-llvm` 调用直接报错），release.yml 诊断步骤改为验证报错行为。损坏根因不再需要排查
- [x] **~~Linux release smoke 段错误：ELF 零尺寸 vtable 同址致 `is` 恒真~~（2026-09-08 破案并修复，commit 441b103）**：`__kylix_class_is_a` 全程 vtable 指针相等判定，而 v0.6.1 起无方法类/record 的 vtable 发射 `[0 x ptr]`——**零尺寸全局在 ELF 上共用同一地址**（实测 67 个空 vtable 全落 0x100；Mach-O 地址不同所以 macOS 从未暴露；Linux 从未跑过 main_self，release smoke 首跑即崩）。崩溃链：TCallExpression(48B) 过 `is TFunctionDecl` → 越界读 offset 72 ReturnType → 垃圾 0x70 → LlvmTypeOfExpr `if e is TArrayType` 解引用 SIGSEGV。修复：空 vtable 改 `[1 x ptr] [ ptr null ]`（命名全局不合并、8B 保证地址唯一、空 vtable 无方法不存在下标访问），pkg/llvmgen/class.go + src/llvmgen.klx 双端同步；不动点 gen1≡gen2 保持、sweep 52 PASS、教程 54/54。**教训：vtable 形态改动必须在 ELF 上验地址唯一性**（本地 `llc -mtriple=x86_64-unknown-linux-gnu -filetype=obj` + llvm-nm 即可，无需 Linux）
- [ ] **LLVM 端 Redirect 后 body 保留**：`Redirect` 只改 status + Location，body 原样保留（与 Go 端一致，curl 语义正确）——如需 303/307 或绝对 URL 改写另行扩展
- [x] **~~boot/stdlib 函数"三处名单"同步陷阱~~（v0.7.2 单源化）**：Boot* API 名单收归 `internal/bootapi.BootFunctions` 单一来源，host Go（generator_stdlib.go）与 LLVM（stdlib.go）两端 import 同一份表——名单漂移成为编译错误。顺带修复 LLVM jwt 模块名单缺 `BootRegisterJwtAuth`（host 端有）的漂移残留。dispatch 侧（emitBootCall case / bootStubReturnTypes）仍手写，由 `TestBootNames_Dispatchable` 单测守护；bootapi 本身由 `TestBootNames_Sane` 守护（无重复/前缀/排序/jwt 交叉项）。v0.7.1 P4 的 host-vs-LLVM 源文本对比测试（TestBootNameLists_Converged）随单源化退役

### P2 页面渲染 API 限制（LLVM boot server）

- [x] **~~单 Set-Cookie 槽~~（v0.8.0 P3 已修）**：cookie 槽改为"完整 `Set-Cookie: ...\r\n` 行的增长缓冲"（镜像 Go 端 []string），多次 `WithCookie` 追加不再覆盖
- [x] **~~自定义头 1024 字节上限~~（v0.8.0 P3 已修）**：xhdrs 槽改 `emitBootAppendToSlot` 按需 realloc（首用分配 + 二倍扩容），固定 1024 上限解除
- [x] **~~响应 handle / xhdrs 每请求 malloc 不回收~~（v0.10.0 P0 已修）**：`--gc=boehm`（issue #1）把用户数据分配（类/record/字符串/数组/Variant box/handle/xhdrs）路由到 Boehm GC（`GC_malloc`），长跑程序自动回收——默认 malloc 模式行为不变（短命程序无影响）；内部临时 buffer（配对 free 的）保留 malloc/free 原样；windows 目标暂不支持（llvm-mingw 无 libgc，显式报错）
- [ ] **静态文件仅限 /static/ 前缀 + 文本 MIME 完整性**：send 体按 ftell 长度二进制安全，但读入 buffer 后含 NUL 的文件内容经 strlen 发头长度正确、体内容完整（已验证路径）；若未来加目录列表/Range 需重审

### emitter / 工具链缺口（P1 模板引擎开发中发现）

- [x] **~~bootstrap 类字段 map 索引崩溃~~（P1 收尾已修，2026-09-06）**：`TryClassFieldMapIndexPut/Get` 把字段槽地址直接传 `__kylix_htab_put/get`（缺 `load`）——htab_find 把表头 `{buckets,count}` 当桶数组（count=1 被当节点指针 → `KERN_INVALID_ADDRESS at 0x1`）、htab_put 的 `size++` 越对象尾写坏堆（lldb 下堆布局不同侥幸不崩，崩溃报告指认 `htab_find+40`）。教程无 `self.MapField[k]` 场景所以 v0.6.9 sweep 从未触发。修为 GEP 后 load 字段槽（镜像 host）；两端 `__kylix_htab_clear` 的循环体内 alloca 同步提到 entry
- [x] **~~LLVM 端类方法多返回不支持~~（v0.7.2 已实现）**：类方法 `(A, B)` 多返回走 vtable 槽聚合返回——预扫描注册 `%__ret_<Class>_<Method>` 命名 struct + `multiRetTypes`（pkg/llvmgen/codegen.go）；`MethodInfo.MultiRetTypes`（继承/override 传递）；emitMethod define 聚合返回 + `result` 槽标 `__tuple__`（`result := (a,b)` 走 emitTupleBuild insertvalue 链）；emitVirtualCall 间接调用返回聚合；`(q, r) := obj.M()`（emitTupleDestructure）与 `var q, r := obj.M()`（emitVarDecl 新感知，与 host v0.7.0 P0 parity）两种解构形式均支持，端到端输出与 host Go 端一致。模板引擎 `RenderString`/`ErrorMsg` 绕行模式可退役（未改，教程 59 已工作）
- [ ] **类内签名 + 类外实现（Pascal 经典风格）在 LLVM 端双 define 冲突**（v0.7.2 类方法多返回开发中发现，单返回同样存在）：`type TCalc = class function F(): Integer; end;` + 类外 `function TCalc.F...` 实现——emitMethod（Body==nil stub）与 emitFunctionDecl（`TCalc_F`）各发一个同名 `@TCalc_F` define → llc `invalid redefinition`。教程全用类内直接实现所以从未暴露。规避：方法体写在类内（教程风格）。修复方向：类内签名（Body==nil）时若存在同符号外部实现则跳过 stub（或发 declare）
- [ ] **增量编译缓存不感知 emitter 变化**：`.kylix-cache/`（pkg/compiler/cache.go）按源文件内容指纹复用生成的 Go body——**改 generator/llvmgen 后缓存不失效**，回归测试可能测到旧代码。规避：改发射器后 `rm -rf .kylix-cache`；改进方向：缓存指纹加入编译器版本/源码哈希
- [ ] **htab 约定脆弱（无类型防护）**：htab 系列函数族参数是"表指针"，但类字段/局部变量侧存的是"槽"——历史上两端各缺一次 `load` 的形态都出现过（host 端 emitMapFieldIndexPut 曾在 v0.5.6 修、bootstrap 端 P1 才修）。改进方向：htab_find/put 入口校验 `%t` 指向的头 16 字节是否为合法表（如 magic number），调试期可快速定位此类传参错误

---

## 🚧 v0.6.9 已知问题（2026-08-31）

### gen2 闭环收尾（bootstrap 无 Go 编译器的剩余工作）

**状态**：gen2（LLVM 编译的 bootstrap，814KB）已能启动/解析 args/ReadFile/进入 parser。**教程 sweep 48/51 PASS**（bootstrap-vs-host 逐字 diff）。剩余：

- [ ] **gen2 lexer NextToken 内崩溃**（栈槽 garbage，`str x8,[x9,#0x18]` 附近）——crash→修→重编循环约 5-15 轮，每轮 ~5-10 分钟（host rebuild 2min + 自举 emit 30s + llc/clang）
- [ ] **`llvmgen.klx` 自举 emit 性能**：>10 分钟（FieldIndex/MethodIndex 逗号串逐字符切片 O(n²)，每次成员/方法查询全表扫描 + O(remaining) 拷贝）——重写为索引式扫描（1 字符切片）可提速 ~50×
- [ ] **8 文件自举 IR 不含 llvmgen.klx**（性能原因）——gen2 闭环需含（gen2 编译含自身 emitter 的完整编译器）

### bootstrap emitter 已知失败（教程 sweep KNOWN_FAILS）

- [ ] **example15_lambda**：匿名 procedure/function 字面量（lambda 值）不可 lower——`var greet := procedure(name: String)...` 的 lambda 变量调用走未定义符号（lambda 字面量 + 变量调用是完整特性移植，host v0.4.1 有）
- [ ] **example50_jwt_auth**：jwt claims 路径一处 alloca 的使用逃逸其块（domination 错误，IR verify 失败）——需定位 fp1.ll 中 `%t1641 = alloca i1` 所在函数的 var 提升

### bootstrap 编译器/语言 bug（自举开发绕行清单）

- [ ] **`or`/`and` 不短路**：副作用 + `s[i:i+1]` 在 i=Length 时越界切片 → memmove 段错误——所有 `for i := 0 to Length(s)` 模式需显式守卫
- [ ] **for 循环变量不遮蔽**：内层 `for i` 重用外层 `i`（已修 Pass 0/1 的枚举分支，其它嵌套 for 需审计）
- [ ] **`(x is T) and ((x as T).F <> nil)` 复合条件**编译出 `call @(i1)` 空符号
- [ ] **`(函数参数数组[i] as T)`、`(self.字段 as T).Value` 不可 lower**——只有 `(成员链 as T).Value` 形态可靠
- [ ] **array-of-String 方法参数**的实参链式传递不可 lower（`self.CollectUses(prog.Uses)`）——用独立顶层过程 + 局部变量中转
- [ ] **`llvmgen.klx` 5.4k 行**超 1000 行约束（bootstrap emitter 巨型工程的既有豁免）

### Windows / 跨平台（v0.7.0+，沿 v0.6.2）

- [ ] net Winsock / regex pcre2 真实现（需 Windows 真机验证）
- [ ] Linux/ARM64 CI 稳定化

---

## ✅ v0.5.8 修复：example21 泛型 Push runtime panic

**症状**：`var intStack := TStack<Integer>.Create(); intStack.Push(10)` → `panic: runtime error: index out of range [0] with length 0`。go-build 过但运行崩溃。

**根因**：`GenerateTypeExpression` 对 `TArrayType` 总是发 `[]`（动态切片），不区分静态数组（`array[0..99] of T`，有 Size）和动态数组（`array of T`）。静态数组 `Items: array[0..99] of T` 被发为 `[]T`（len=0 切片）→ `self.Items[self.Count] = item` → panic。

**修复**：检查 `arrType.Dynamic`——true 发 `[]`，false 发 `[Size]`。对齐 host `generator_types.go:574` 的静态数组 emit 逻辑。

**验证**：example21 runtime 正确（Stack count: 3, Pop: 30/20, count: 1, Pop: World）。main_self + main_self2 都正确。self-reproduction 不动点保持（self_gen.go ≡ self_gen2.go）。回归 16 包 + 51 教程全绿。

---

## ✅ v0.5.9 — 多态 gate + KylixBoot 注解自动装配（2026-08-08 发布）

### ✅ #2: validation 注解 stub

`GenerateValidationMethods` 移植到 `src/generator.klx`（`parseAttributeList` 保留注解 → 生成 `Validate()` + `IsValid()`）。example45 "Validation failed"/"Validation passed" 与宿主一致。触发条件只认 validation 注解（`[Required]`/`[Email]`/`[Min]`/`[Max]`/`[MinLen]`/`[MaxLen]`）。

### ✅ #3: 多态 usesPolymorphism gate

三处根因修复：`GenerateClassDecl` 补 interface 分支（宿主 `generator_types.go:46-66`）/ `CollectClassTypes` 无条件填充 `ClassIsBaseStr`（宿主无条件填 `classIsBase`）/ 类型表达式多态分支发 `ident.Value`（interface 名，非 `*name`）。宿主与 bootstrap 编译 `src/*.klx` 都产出 `type TNode interface`。

### ✅ #4: KylixBoot 注解自动装配

`ScanBootAnnotations` + `EmitBootAutoWiring` 移植到 `src/generator.klx`（BootComponents/BootInjects/BootRoutes 逗号分隔 String，避开 Go nil-map 写）。example42/43/44/46/49 与 HEAD 一致。

### ✅ #5: ORM 注解

`ScanORMAnnotations` + `GenerateORMEntityMethods`/`GenerateORMRepositoryMethods` 移植（`TOrmColumn`/`TOrmEntity`/`TOrmQuery`/`TOrmRepository` 类数组）。`[Entity]`/`[Column]`/`[PrimaryKey]`/`[Repository]`/`[Query]` → `ToRow`/`FromRow` + `FindAll`/`FindById`/`Save`/`DeleteById` + `[Query]` 方法。example47 宿主 vs bootstrap 方法列表一致。

### 📌 v0.5.9 遗留观察（klx 编译器限制，留 v0.6.0）

- **`var` 输出参数转译成值传递**（非 Go 指针）：`OrmQueryReturnEntity` var 参数不生效，本轮改为单返回函数规避。需修 klx 编译器参数 codegen
- **`(expr as T).Field` 链式解析失败**（KLX004）：需中间变量。需修 klx parser/表达式 codegen

---

## 📋 v0.6.0 — KylixRT 生产就绪

### 🟢 #6: CI/CD 自动化
GitHub Actions：`go test` + `test_all.sh` + self-reproduction 验证。

### 🟢 #7: 性能 benchmark
大型 .klx 程序测编译时间。对比 Go vs LLVM 后端。

### 🟢 #8: LLVM 后端 -O2 优化验证
确认 -O2 不破坏正确性。跑 51 教程 with `--llvm-opt=2`。

### 🟢 #9: JetBrains 插件
IntelliJ IDEA / GoLand 插件（语法高亮 + LSP 集成）。

### 🟢 #10: JsonEncode 双端 parity
Go 后端 `encoding/json` vs LLVM 后端手写 IR serializer → 确保输出逐字节一致。

**症状**：v0.5.3 在 Go 后端达成自举不动点（`kylix_self2` ≡ `kylix_self3` 逐字节），但 LLVM 后端无法编译自举源码——`kylix build --backend=llvm src/*.klx` 失败，暴露整套类层次多态 + 类型系统缺失。

**根因**：LLVM 后端在自举源码（5250 行重多态）上暴露 20+ 缺口——类型系统（LLVMType 不感知 class/array）、函数 array 参数（fallback i64）、is/as 只支持 interface、异构 array of TBase（元素 i64）、无 collectClassTypes/classIsBase、无全局变量支持、无 record 支持、无外部方法支持。

**修复**（详见 CHANGELOG v0.5.4）：类型系统（llvmTypeOfExpr）、全局变量（collectGlobals + IsMerged 窄化）、record 支持（emitRecordDecl）、外部方法（@ClassName_Method + self）、类型推断（exprKylixType 递归 + auto-declare 按 RHS 类型 + 局部遮蔽全局）、is/as 运行时（vtable 边表 + class_is_a + null guard）、map 值类型化、builtin（Args/Ord/StrToFloat/LowerCase/ReadFile/append）、Boolean 比较 + 条件 coerce + G14 转义解码 + llc -O0 + emitConstructor call Create。

**验证**：`kylix build --backend=llvm src/*.klx` → 原生二进制 127KB → 运行 hello.klx exit 0 产出 Go 代码。回归 16 包 + 51 教程全绿。

### 🟠 v5.5 自举 parser 深层 bug（LLVM 后端运行时）

v5.4 让 LLVM 自举二进制能运行产出 Go 代码，但自举 parser（2400 行 parser.klx）编译成 LLVM 后有运行时 bug：

| 限制 | 影响 | 修复方向 | 状态 |
|------|------|---------|------|
| 整数解析失败 | `WriteLn(42)` → "no prefix parse function for 0" | 追踪 parseInteger 的 LLVM IR（整数 token 解析逻辑） | 🟠 v5.5 |
| 字符串参数未传递 | `fmt.Println()` 缺参数 | 追踪 GenerateCallExpression args 循环 + GenerateExpression(TStringLiteral) | 🟠 v5.5 |

---

## ✅ v0.5.3 修复：自举编译器 round-trip 打通 + 自繁殖

**症状**：v0.5.2 打通自举「构建」（`src/*.klx` → `kylix_self`），但 `kylix_self2`（自举产出的编译器）构建成功却运行产出空/错误——自举 `generator.klx` 的 codegen 保真度缺口。

**诊断**：自举 7 文件产出 `self_7.go` 全量 `go build` 仅 4 个错误（`Args`×3 + `os`×1）。自举源码不实际用 match/try/async/插值/lambda/注解/stdlib 模块（只在 token.klx 关键字表，是数据非代码）。故 G1–G27 大缺口不阻断自举自编译 round-trip。

**修复**（三处，都在 `src/generator.klx`，宿主 `generator/` 包零改动）：
- **`Args` builtin**：`MapBuiltinFunction` 加 `Args`→`os.Args[1:]`（main.klx 命令行参数）。
- **条件导入**：`GenerateImports` 硬编码 fmt/strings/strconv → 末尾组装（`CollectImports` 手写 `StrContains` 扫描 body 前缀设 `Need*` 标志，`BuildImportBlock` 按标志构造）。扫描 needle 拆分 `'fmt'+'.'` 避免编译器扫描自己输出时自检测（CollectImports 字面量 `"fmt."` 永远命中 → math/rand 假阳性未使用导入）。
- **字符串转义（G14）**：`WriteEscapedGoString` 逐字符转义把 `\n` 反斜杠加倍成 `\\n`（字面 backslash-n 而非真换行）→ 2-char 前瞻，`\n`/`\t`/`\r` 序列不加倍反斜杠。这是 round-trip 关键运行时 bug——gen1（宿主编译）的 `'\n'` 由宿主正确发射，但 gen2（自举编译）经自举 WriteEscapedGoString 发成字面 `\n` 致 `invalid character U+005C`。

**验证**：`kylix_self2` 编译 hello.klx → 可运行 Go 输出 `Hello, World!`；`kylix_self3`（kylix_self2 重新编译 src/*.klx）自繁殖同样正确；`self_7.go` 与 `self_7_gen2.go` 均 5390 行（接近不动点）。宿主 go test / 教程无回归（host 代码未改）。

---

## 🟠 v5.4 自举编译器通用 codegen 缺口（不阻断自举自编译）

v5.3 让自举编译器能正确编译**自举源码自身用到的特性子集**。自举源码不用的特性仍 stub/缺失——这些只影响「自举编译器编译用了这些特性的*其它*程序」，留 v5.4。详见 v5.3 规划期的 `src/generator.klx` 缺口清单（G1–G27）。

| 缺口 | 描述 | generator.klx 位置 | 宿主对应 | 状态 |
|------|------|---------------------|---------|------|
| G2 | 字符串插值 `` `Hello ${name}` `` 未实现 | GenerateExpression 无 TStringInterpolation 分支 | generator_expr.go:25-26 + generator.go:400-429 | 🟠 v5.4 |
| G7 | match 语句用 `switch expr`（Go case 不接受模式） | :1190-1223 | generator_stmt.go:348-405 | 🟠 v5.4 |
| G8 | try/except 缺 FinallyBlock/re-raise/nameMap | :1225-1272 | generator_stmt.go:408-490 | 🟠 v5.4 |
| G11 | lambda/await/tuple 表达式未处理 | GenerateExpression 缺分支 | generator_expr.go:101-124,276-324 | 🟠 v5.4 |
| G15 | async 函数未实现 | GenerateFunctionDecl 无 IsAsync 分支 | generator_types.go:334-336,408-455 | 🟠 v5.4 |
| G16 | variant 类型未处理 | GenerateTypeExpression 缺 TVariantType | generator_types.go:241-264 | 🟠 v5.4 |
| G6 | 多返回值链断裂 | GenerateFunctionDecl/Assignment/Return | generator_stmt.go:175-206,506-524 | 🟠 v5.4 |
| G3 | stdlib 模块派发（uses web/orm/jsonutil/...）未实现 | 无 resolveStdlibFunc | generator_stdlib.go | 🟠 v5.4 |
| G22-G24 | KylixBoot/Validation/ORM 注解自动装配未实现 | 无 | generator_*_annotations.go | 🟠 v5.4 |
| G1/G5/G25 | CollectClassTypes 空（ClassIsBase/ClassFields 未填充） | :199-208 | generator.go:438-472 | 🟠 v5.4（自举源码不用多态构造/基类，故自编译不触发；但编译其它有多态程序时会触发） |
| G4 | MapBuiltinFunction 仅映射 13/31 项（缺 math/rand/Copy/Pos/Trim 等） | :1671-1701 | generator_types.go:660-727 | 🟠 v5.4 |
| G10 | TFloatLiteral 硬编码 `0.0` | :1326 | generator_expr.go:22 | 🟠 v5.4 |
| G17 | GenerateFunctionDecl/ClassDecl 不跳过 Body==nil 前向声明 | :408-412,763 | generator_types.go:91-93,325-327 | 🟠 v5.4 |
| G19 | 无 //line 指令 | 全文 | generator.go:391-396 | 🟠 v5.4（调试体验，非正确性） |

---

## 🟠 v0.5.2 自举编译器残留限制

v0.5.2 打通自举编译器**构建**（`src/*.klx` → `kylix_self` 可运行二进制，208→0 错误），但完整 round-trip（自举编译器能正确编译任意程序）未达成，留 v5.3。

| 限制 | 影响 | 修复方向 | 状态 |
|------|------|---------|------|
| 自举 generator.klx codegen 保真度缺口 | `kylix_self` 产出的 Go 编译器（`kylix_self2`）构建成功但运行产出空——自举 generator.klx 自身是简化重实现，ClassIsBase/ClassFields 未填充（generator.klx:206-208 注释）、其余 codegen 路径不完整 | 补全自举 generator.klx 的 codegen（ClassIsBase/ClassFields 收集、类型表达式、语句/表达式全分支）使 `kylix_self2` 输出与宿主 kylix 逐字节一致 | 🟠 待 v5.3 |
| 基类含字段 + 多态 | opt-in interface 方案仅支持「基类无字段无方法 + 多态靠 is/as」。若程序基类有字段且通过基类变量访问，或基类有虚方法需分派，会崩 | getter 转发（interface 方法 + 具体类实现）/ vtable；或 per-base 决策 | 🟠 待 v5.3 |
| program-level 多态标志过宽 | 含 `is`/`as` 的程序会把所有「有子类的基类」都变 interface；混合程序（部分基类需字段继承、部分需多态）会误伤 | per-base 检测：仅对实际承载子类实例/作断言操作数的基类发射 interface | 🟠 待 v5.3 |
| `Args` builtin 无变量名守卫 | `mapBuiltinFunction("Args")` 无 var 守卫，若用户程序声明 `var Args` 会被改写成 `os.Args[1:]` | 全仓库无此用例；可加 var-name 守卫或在标识符 codegen 查 var 表 | ⚪ 文档化为限制 |

### ✅ v0.5.2 修复：自举编译器构建打通

**症状**：自举源码 `src/*.klx`（7 文件 5250 行）经 Go 后端转译后 `go build` 失败 208 个错误，无法生成可运行的 `kylix_self`。

**根因**：Go 后端把所有类发射成普通 struct + 嵌入父 struct（给字段继承但无多态）。自举源码用经典 Pascal OOP 多态：`decl: TNode; decl := prog.Declarations[i]; if decl is TClassDecl then cd := decl as TClassDecl`——异构 `array of TNode` 持有子类实例 + `is`/`as` 下转。struct 指针基类上 `x.(*TSub)` 非法、子类装不进 `[]*TBase`。`classIsBase` map 早已在 `collectClassTypes` 填充但 v0.3.1（KLX-C01）回退后从不读取（死代码）。

**修复**（opt-in，避免回归教程 example19/example40 的字段继承）：
- Parser 端 `parseIsExpression`/`parseAsExpression` 置 `p.usesPolymorphism=true` → `program.UsesPolymorphism`（新增 `ast.Program.UsesPolymorphism bool`）。
- `collectClassTypes`（所有预扫描路径的公共咽喉）OR 进 `g.usesPolymorphism`，一处覆盖 Generate/GenerateMulti/CompileProject/CollectClassTypes。
- `generateClassDecl`：`g.usesPolymorphism && g.classIsBase[name]` → `type TName interface{}`（跳过 struct 体与方法循环）；具体类父嵌入加条件 `!(poly && classIsBase[parent])`。
- `generateTypeExpression`/`generateTypeExpressionForCast`：基类（poly）→ `TName`（interface，不带 `*`）；具体类 → `*TName`。
- `mapBuiltinFunction` 加 `Args`→`os.Args[1:]`（main.klx 命令行参数）。
- `src/parser.klx:448` 切片协变修复（`array of TStatement`→`array of TNode`，Go 切片不变式）。

**验证**：`go build` 208→0 错误 → `kylix_self`（2.9MB）运行产出 5238 行 Go 编译器代码。go test 16 包全绿（+3 多态测试），教程 51/51 无回归。

---

## ✅ v0.3.1 修复的编译器缺陷

| ID | 缺陷 | 修复内容 |
|----|------|---------|
| **KLX-C01** | `var p: TClass` 生成 `interface{}` 导致字段不可访问 | `generator/generator_types.go` 始终为类类型 emit `*TypeName` |
| **KLX-C02** | 字符串插值 `${var}` 不展开 | `lexer/lexer.go` 单引号字符串中 `${...}` emit STRING_INTERPOLATION |
| **KLX-C03** | 匿名函数 `function(x): T` 返回类型丢失 | `ast.LambdaExpression.ReturnType` + parser/generator 配套 |
| **KLX-C04** | `match` 语句生成无效 Go 代码 | 改为 tagless `switch { case _v == p: }` |
| **KLX-C05** | `uses sysutil/jsonutil/...` 在 program 中符号不可见 | `generator/generator_stdlib.go` 映射 40+ stdlib 函数 |

详见 CHANGELOG.md v0.3.1 章节。

---

## 优先级 1：正确性缺陷 🔴

### ✅ 1.1 `CompileFile` 未接入增量缓存

**已验证不需要修复。** `CompileFile` 是单文件编译路径，每次都需要重新生成（无法重用 body）。增量编译对多文件项目（`CompileProject`）有效，单文件编译本身就是全量的。

---

### ✅ 1.2 `topoSortWithFiles` 的文件路径对齐

**已验证：实际代码正确。** `progFile[prog] = files[i]` 在 parse 循环中建立，以指针为 key，topo 排序通过 `progFile[prog]` 查找，不存在对齐问题。原分析有误。

---

### ✅ 1.3 `GenerateBody` exception types 输出

**已验证：无 bug。** `BuildOutput` 中通过 `g.needsException` 判断再 snapshot，`GenerateBody` 不调用 `writeExceptionTypes`，多文件编译 exception 输出正确（经 exc_unit.klx + exc_main.klx 端到端验证）。

---

### ✅ 标准库已知缺陷 — v0.3.0-alpha 修复

**`TDateTime` +/- 运算符未实现** → ✅ 已修复（v0.3.0-alpha）
`DateAdd(dt, days)` 和 `DateSub(dt, days)` 在 `stdlib/src/datetime.klx` 中实现，替代运算符重载。

**`jsonutil` 仅支持扁平 JSON** → ✅ 已修复（v0.3.0-alpha）
`stdlib/src/jsonutil.klx` 重写为完整递归下降解析器（TJsonLexer + TJsonParser），支持任意深度嵌套。

**`external` 函数声明在文件末尾解析失败** → ✅ 已修复（v0.3.0-alpha）
`ast/ast.go` 新增 `IsExternal bool`，`parser/parser_decl.go` 识别 `EXTERNAL` 修饰词，`generator/generator_types.go` 跳过 body 生成。

---

## 优先级 6：LLVM 后端已知限制 🟠

这些是 LLVM 后端 Milestone 1 + Phase 1 后剩余的范围外项目。

### ✅ 6.0 数组未支持 → v0.3.1 修复

`pkg/llvmgen/array.go`（~200 行）：
- 静态 `array[1..N] of T` → `alloca [N x T]`
- 动态 `array of T` → `{ ptr, i64, i64 }` slice 结构体
- Pascal 1-based 索引转 LLVM 0-based
- 6 个新测试

### ✅ 6.3 无优化 Pass → v0.3.1 修复

`CompileOpts.OptLevel` + `--llvm-opt=0/1/2/3` CLI 标志；`llc -O=N`。

### ✅ 6.1 接口未支持 → v0.3.2 M2 Phase 2 修复

`pkg/llvmgen/interface.go`（~230 行）：fat pointer（`{ ptr vtable, ptr data }`）、每接口方法 thunk、`is`/`as` 断言。23 个测试。

### ✅ 6.2 泛型无单态化 → v0.3.2 M2 Phase 3 修复

`pkg/llvmgen/monomorph.go`（~270 行）：`collectInstantiations` AST walker + 类型参数替换 + mangling（`TBox<Integer>` → `TBox_Integer`）。6 个 IR 测试。

### ✅ 6.4 不支持异常（try/catch）→ v4.0 M3 修复

**已修复：** `pkg/llvmgen/exc.go` + `stmt.go` 的 `emitTry`/`emitRaise` 实现完整 Pascal 异常语义：
- 路线 C：全局异常槽 + setjmp/longjmp 携带类型信息（避开 Itanium C++ EH ABI）
- try/except/finally + on E: Type do 类型化捕获 + raise + 裸 raise 重抛 + 嵌套 try
- 注入 Exception class + `@__kylix_is_subtype` 运行时子类型匹配
- finally 复制 3 份保证确定性执行
- 20 个 IR 片段测试

附带修复：字符串插值 codegen、带参构造 `T.Create(args)`、类字段继承（子类 struct 包含父类字段）。

### ✅ 6.5 文件大小约束违反 → v0.4.5 修复

**已修复：** expr.go(1207行) / stmt.go(1081行) 超过 1000 行约束。

拆分结果：
- `expr.go` 1207→**777 行**（核心表达式 codegen）
- `expr_access.go` **440 行**（新，成员/方法/接口/闭包访问）
- `stmt.go` 1081→**614 行**（核心语句 codegen）
- `stmt_flow.go` **484 行**（新，控制流 if/while/for/case/match/try）

### ✅ 6.6 无优化深化（DCE/内联/循环优化）→ v0.4.5 修复

**已修复：** `pkg/llvmgen/passes.go`（126 行）—— 进程内 IR 优化 pass 管线：
- DeadCodeElim (DCE)：删除未被引用的 `%tN` 临时寄存器定义（纯指令），词边界检查防止 `%t1` 误匹配 `%t10`
- ConstantFold：MVP 结构钩子（未来扩展用）
- 默认运行（-O0 时自动），`--llvm-opt` 时跳过（外部 opt 跑更强 pass）
- 字符串常量去重：`addString` 按内容去重，两个 `"hello"` 共享一个 `@.str.N`

### ✅ 6.7 无增量编译（每次全量 llc）→ v0.4.5 修复

**已修复：** `pkg/llvmgen/cache.go`（149 行）—— 按 IR 内容 + opts 的 SHA256 缓存 `.o`：
- 缓存命中时直接复用 `.o`，跳过 llc
- 实测：example01 二次构建 **0.939s → 0.029s（32x 加速）**
- best-effort：缓存失败非致命（静默降级到全量编译）

### ✅ 6.8 无调试符号（LLDB/GDB 不可用）→ v0.4.5 函数级 / v0.4.6 逐行

**已修复：** `pkg/llvmgen/debug.go` —— DWARF 调试符号：
- `-g` flag：`kylix build --backend=llvm -g` 发出 DWARF 调试信息
- metadata：`!llvm.dbg.cu` + `DICompileUnit` + `DIFile` + `DISubprogram`（每个用户函数 + main）
- v0.4.5 函数级：函数级断点、backtrace 显示函数+行号、源文件关联
- v0.4.6 逐行：per-instruction DILocation（每条 IR 指令附 `!dbg !N` 源行号+列号+scope）+ DILocalVariable + `#dbg_declare` 记录
  - LLDB 支持：按源文件行号设断点、`step`/`next` 逐行单步、`frame variable` 检视局部变量（参数/`result`/用户变量）
  - LLVM 22 适配：用 `#dbg_declare` 记录语法替代废弃的 `call @llvm.dbg.declare` intrinsic
  - `emitStatement`/`emitExpr` 入口 `setDbgNode` 设置源位置；`line()` 自动给指令行附加 `!dbg`
- -g 与 -O 互斥：`-g` 强制 `-O0`（优化重排指令会使调试信息误导）
- 已知残留（v0.4.7）：stdlib 预生成 IR 无源码行号（不附 DILocation）；DIBasicType 单一化（double/ptr 值格式化可能不精确）；类方法/lambda 未给 DISubprogram；无 DILexicalBlock（块作用域归函数级）

---

### ✅ 2.1 类型检查层完全缺失 → v0.1.5+

**已修复：** `pkg/compiler/typecheck.go` 实现 MVP 类型检查器：
- 未声明变量检测
- 函数调用参数数量检查
- 明显类型不兼容检测（字符串→Integer、整数→String 等）
- 7 个测试，保守策略（只报确定性错误）

---

### ✅ 2.2 `kylix add` 的 git 包逻辑错误 → v0.1.5+

**已修复：** `installGit` 逻辑修正：有 tag 才跳过（版本固定幂等），无 tag 每次重新拉取。

---

### ✅ 2.3 多返回值 TupleLiteral LHS 生成 → v0.1.5+

**已修复：** `generator_stmt.go` 的 `generateAssignment` 新增 TupleLiteral LHS 分支：
- `x, y := Pair()` 正确生成 Go: `x, y := Pair()`

---

### ✅ 2.4 包管理器与编译器未集成 → v0.1.5+

**已修复：**
- `compiler.Options` 新增 `PackageSearchDirs []string`
- `CompileProject` 自动加载 `packages/*/*.klx`
- `cmdBuild` 自动传入 `packageDirsFromWd()`

---

## 优先级 3：测试覆盖空洞 🟡

### ✅ 3.1 pkgmgr + cache 基础测试 → v0.1.5+

| 模块 | 测试文件 | 测试数 |
|------|----------|--------|
| `pkg/pkgmgr/manager.go` | `manager_test.go` | 5 |
| `pkg/compiler/cache.go` | `cache_test.go` | 5 |

---

### ✅ 3.2 parser 泛型/多返回值回归测试 → v0.1.5+

`parser/parser_regression_test.go`: 5 个测试
- `TestParseGenericInstantiation`
- `TestParseGenericTwoParams`
- `TestParseMultiReturnFunction`
- `TestParseMultiReturnAssignment`
- `TestParseTupleReturn`

---

### ✅ 3.3 LSP stdlib 加载测试 → v0.1.5+

`pkg/lsp/stdlib_test.go`: 4 个测试
- `TestStdlibKlxFilesExist`
- `TestLoadStdlibSymbols_Sysutil`
- `TestLoadStdlibSymbols_Datetime`
- `TestLoadStdlibSymbols_NoUses`

---

### ✅ 3.4 generator 多返回值回归测试 → v0.1.5+

`generator/generator_multireturn_test.go`: 4 个测试
- `TestGenerateMultiReturnFunction`
- `TestGenerateMultiReturnCall`
- `TestGenerateTupleReturnStatement`
- `TestGenerateMultiReturnNestedTuple`

---

## 优先级 4：工程质量 🟢

### ✅ 4.1 `cmd/kylix/main.go` 拆分 → v0.1.5+

763 行 → 5 个文件（最大 220 行）：
- `main.go` (159 行)
- `cmd_build.go` (197 行)
- `cmd_run.go` (118 行)
- `cmd_other.go` (220 行)
- `cmd_package.go` (96 行)

---

### ✅ 4.2 `stdlib/klx/*.klx` 可解析性测试 → v0.1.5+

`stdlib/klx_test.go`: `TestKlxDeclarationsAreParseable`
发现并修复了 `jsonutil.klx` 的 `Map<K,V>` → `map[K]V` 语法错误。

---

### ✅ 4.3 `ioutil` 废弃替换 → v0.1.5+

`pkg/compiler/compiler.go` 和 `pkg/project/project.go` 全部替换为 `os.ReadFile`/`os.WriteFile`。

---

## 优先级 5：设计层面的长期债务 ⚪

这些项需要架构重构，适合 Phase 12 处理。

### 5.1 缺少符号解析器（name resolver）

**影响：** LSP 补全只能依赖 stdlib/klx 声明文件，用户自己的 unit 无法跨文件补全。

**长期方案：** `pkg/resolver/` — 建立全局符号表，跨文件符号解析。

**工作量：** 3 周

---

### 5.2 `Generator` 全局状态不可重入

**影响：** 增量编译将来要并行化时，当前 `Generator` 无法并行调用。

**根本原因：** `g.output` 是全局累积状态，`GenerateBody` 通过 snapshot 绕开。

**长期方案：** 拆分为全局状态（类型表、imports）和 per-unit 状态（当前输出）。

**工作量：** 1 周

---

### 5.3 错误位置信息从字符串反向解析

**影响：** `parseLocation(errMsg)` 用 `fmt.Sscanf` 从错误字符串提取行列号，脆弱。

**长期方案：** `Diagnostic` 直接传递 `token.Token`，而非序列化再解析。

**工作量：** 2 天

---

## 当前状态总结（2026-06-25）

### 新增已知缺陷（v0.3.1 引入或残留）

| ID | 问题 | 严重度 | 目标 |
|----|------|--------|------|
| **KLX-G01** | `example21_generic_class` 泛型类 receiver codegen 错误 | 中 | ✅ v0.3.1 |
| **KLX-M01** | `example33_use_module` 多文件 unit 编译路径失败 | 中 | ✅ v0.3.1 |

### Phase 11 完成度（v0.1.5–v0.2.0）

| 优先级 | 项数 | 已完成 | 完成率 |
|--------|------|--------|--------|
| P1（正确性缺陷） | 3 | 3（已验证或确认无 bug） | 100% |
| P2（功能缺口） | 4 | 4 | 100% |
| P3（测试覆盖） | 4 | 4 | 100% |
| P4（工程质量） | 3 | 3 | 100% |
| P5（设计债务） | 3 | 0 | 0%（长期）|

### v0.3.1 新增修复

| 项目 | 状态 |
|------|------|
| KLX-G01 泛型类方法 receiver | ✅ 生成 `*TStack[T]`，教程示例可运行 |
| KLX-M01 Unit interface/implementation | ✅ 正确生成 implementation 函数体，跳过 forward declarations |
| 教程测试覆盖 | ✅ `test_all.sh` 覆盖所有目录，35/35 通过 |
| 增量缓存 codegen 失效 | ✅ `CacheVersion` 防止复用旧 fragment |

### v0.3.0-alpha 新增修复

| 项目 | 状态 |
|------|------|
| TDateTime +/- 运算符 | ✅ DateAdd/DateSub |
| jsonutil 仅支持扁平 JSON | ✅ 嵌套解析器 |
| external 函数解析失败 | ✅ IsExternal 字段 |

### v0.3.1 新增修复

| 项目 | 状态 |
|------|------|
| KLX-C01 `var p: TClass` 字段访问 | ✅ 生成 `*TClass` |
| KLX-C02 字符串插值 | ✅ STRING_INTERPOLATION token |
| KLX-C03 lambda 返回类型 | ✅ ReturnType 字段 |
| KLX-C04 match codegen | ✅ tagless switch |
| KLX-C05 uses 符号注入 | ✅ generator_stdlib.go |
| LLVM 数组（静态 + 动态）| ✅ Milestone 2 Phase 1 |
| LLVM 优化 Pass | ✅ `--llvm-opt=N` |

### LLVM 后端剩余限制

| 项目 | 状态 |
|------|------|
| 接口（vtable fat pointer）| 🔲 Milestone 2 Phase 2 (v3.2) |
| 泛型单态化 | 🔲 Milestone 2 Phase 3 (v3.2) |
| 异常（try/catch）| 🔲 v3.2+ |

---

## ✅ v0.4.7 修复：example23_arrays 静态数组段错误

**症状**：`example23_arrays.klx`（静态 `array[0..N] of T`）经 LLVM 后端编译运行时段错误（exit 139），不带 `-g` 也复现。

**排查**：v0.4.5（HEAD）与 v0.4.6 生成的 IR **逐字节一致**（`diff` 无差异），且两个版本都段错误——确认为 v0.4.5 预先存在的 bug，非 v0.4.6 引入。

**根因**：`pkg/llvmgen/array.go` 第 69 行硬编码 `LowerBound: 1`（Pascal 默认），但 `array[0..4]` 的下界是 0。`emitArrayIndex` 第 106 行 `sub i64 idx, LowerBound` 把 `0 - 1 = -1`（i64 无符号下溢成 0xFFFFFFFFFFFFFFFF），GEP 越界访问非法内存 → 段错误。

**修复**（v0.4.7）：
- `ast/ast.go`：`ArrayType` 新增 `LowerBound Expression` 字段
- `parser/parser_expr.go`：DOTDOT 分支设置 `arrayType.LowerBound = lowerBound`（解析时记录，不再丢弃）
- `pkg/llvmgen/array.go`：`emitArrayVarDecl` 用 `evalConstInt(arr.LowerBound)` 计算真实下界，传给 `arrayInfo.LowerBound`
- `emitArrayIndex` 已有 `if LowerBound != 0` 分支（LowerBound=0 走 `add idx, 0` 不调整），逻辑正确——只需 `arrayInfo.LowerBound` 正确

**验证**：example23 LLVM 编译运行输出 `numbers[0]=10 ... numbers[4]=50` + `Names: 1.Alice 2.Bob 3.Charlie`，与 Go 后端一致。

**附注**：example21_generic_class 也用 `array[0..99]`，但因泛型类方法是 stub（`unsupported receiver`），输出全是 0，掩盖了下界 bug。修复后 example21 仍是 stub 输出（泛型类方法未实现，独立问题）。

---

## 🟠 v0.4.6 DWARF 调试信息残留限制

| 限制 | 影响 | 修复方向 | 状态 |
|------|------|---------|------|
| stdlib 预生成 IR 无 DILocation | 进入 stdlib 函数时无可单步源码 | 给 stdlib IR 注入合成 DILocation（或文档化为预期） | 🟠 待 v5.0 |
| DIBasicType 单一化（int64） | double/ptr/string 局部变量值格式化不精确 | 按 llvmType 发射独立 DIBasicType（DW_ATE_float/address/...） | ✅ v0.4.8 已修复 |
| 类方法/lambda 无 DISubprogram | OOP 方法/闭包体内不可逐行单步 | emitMethod/emitLambda 注册 subprogram + setDbgScope | ✅ v0.4.9 已修复 |
| 无 DILexicalBlock | 块级 `begin var x; end` 变量归函数级 scope | 为 BlockStatement 发射 DILexicalBlock 作 scope | ✅ v0.4.9 已修复 |
| 块作用域变量 location list 范围窄 | 块内变量在块外 PC（如 WriteLn 调用点）报 `<variable not available>` | 把块内 alloca 提升到 entry block（结构重构） | 🟠 待 v5.0 |

---

## 🟠 v0.4.7 jsonutil 残留限制

| 限制 | 影响 | 修复方向 | 状态 |
|------|------|---------|------|
| ~~`JsonGetArray` 返回 null~~ | ~~array of Variant 需 Variant 运行时~~ | ~~v0.4.9 字符串数组 slice；v0.5.0 类型标签 Variant box~~ | ✅ v0.5.0 已修复（类型标签 Variant box 切片） |
| ~~`array of Variant` 数值比较（`arr[0] = 1.0`）~~ | ~~v0.4.9 字符串数组版不支持 Variant 数值索引~~ | ~~Variant 运行时（类型标签 + union + dispatch）~~ | ✅ v0.5.0 已修复（variant_compare 按标签派发） |
| Variant 算术（`v + 1`、`v * 2`） | v0.5.0 未实现 Variant 运算符重载 | 运行时按标签算术派发 | ✅ v0.5.1 已修复（variant_add/sub/mul/div，LLVM-only） |
| ~~`map[String]Variant` 真实化~~ | ~~htab 值槽是字符串，Variant map 值需宽化~~ | ~~htab 变体值槽（结构重写）或 Variant-valued map~~ | ✅ v0.5.1 已修复（htab 值槽存 box ptr，不动结构） |
| `div`/`mod` Variant | v0.5.1 算术只支持 `+,-,*,/`，`div`/`mod` 留 stub | 整数除/模按标签派发 | 🟠 待 v5.2 |
| Variant 算术 Go 不支持 | Go `interface{}`不支持运算符，Variant 算术仅 LLVM | Go 端 type-switch codegen 或文档化 | ⚪ 文档化为限制 |
| jsonutil 嵌套递归深度无界 | 超深 JSON 可能栈溢出 | 教程用例 2-3 层可接受；超深场景文档化为限制 | ⚪ 文档化为限制 |
| null 打印分歧 | LLVM nil box → "nil"，Go `nil` → "<nil>" | 统一 null 语义（v5.2） | ⚪ 文档化为限制 |
| ~~example21 泛型类方法 stub~~ | ~~`TStack<T>.Push/Pop` 输出 `Pop: 0`（unsupported receiver）~~ | ~~泛型类单态化后的方法 codegen~~ | ✅ v0.4.8 已修复 |

---

## ✅ v0.5.1 修复：完成 Variant 运行时（map[String]Variant 真实化 + Variant 算术）

**症状**：v0.5.0 让标量 + `array of Variant` 成为真 Variant，但 `map[String]Variant` 仍是 htab 字符串（`m['pi']` 返回 C 串 → `m['pi']=3.14` 是 string-vs-double），Variant 算术（`v+1`）发 stub。

**修复**：
- **map[String]Variant 真实化**（htab 值槽类型无关，仅 map codegen 层 + jsonutil 改动，cache/string-map 不回归）：`stdlib_map.go` `emitMapVarDecl` 检测 Variant 值类型设 `variantMaps`；`emitMapIndexGet` 走 `htab_get_variant` 返回 `"variant"`；`emitMapIndexPut` 装箱 RHS。`stdlib_hashtab.go` 新增 `htab_get_variant`（miss 返回 `@__kylix_variant_nilbox` 全局 tag=0 → as_* 走 nil 默认，与「missing key 返回默认」契约一致）。`parse_flat` 改调 `value_to_variant` 让 JsonDecodeMap 产出 Variant map；`JsonGetString/Int/Float/Bool/Map/Array` 全部 unbox via `htab_get_variant` + `variant_as_*`。新增 `as_int`/`as_bool` 主体 + nilbox 全局。
- **Variant 算术**：`variant_add`（either str→拼接/both int→int/else double）、`variant_sub`/`variant_mul`（both int→int else double）、`variant_div`（始终 double）；`emitInfix` 算术 stub 替换为 `emitVariantArith`；`coerceValue` 加 variant→concrete（`n := v` 解箱），`emitAssign` 内联 coercion 改调 `coerceValue` 统一处理。

**验证**：example57_variant_map 双端输出逐字节一致（`m['pi']=3.14`/`m['flag']=true`/`WriteLn(m['name'])`）。LLVM 测试 266→274（+8 Variant map/算术），教程 50→51。

**限制**：Variant 算术仅 LLVM（Go `interface{}`不支持运算符，无共享教程，IR 测试覆盖）。`div`/`mod` Variant 留 stub。box 内存不释放（no-GC 一致）。

---

## ✅ v0.5.0 修复：Variant 运行时（标量 + `array of Variant`）

**症状**：LLVM 后端把 `Variant` 静默当 `i64` 别名——`LLVMType("Variant")` 走 `default → "i64"`，`var v: Variant; v := 1.0` 把 double 截断成 i64，`array of Variant` 元素槽是裸 i64（无类型标签），`arr[0] = 10.0` 比较的是位模式/数据指针而非数值。v0.4.9 的 `JsonGetArray` 退而产出「C 字符串指针切片」并文档化「完整 Variant 运行时留 v5.0」。

**修复**（新文件 `pkg/llvmgen/variant.go` + expr/stmt/array/codegen/jsonutil 接线）：
- **boxed-pointer 表示**：`%struct.kylix_variant = { i32 tag, i64 payload }`（16 字节，tag 0=nil/1=int/2=float/3=str/4=bool）。Variant 值是 `ptr`（指向堆 box）；存储槽（`_var` alloca / Variant 数组元素槽）是 `ptr`。
- **运行时 helpers**（受 `variantRuntimeEmitted`/`needVariantRuntime` 守卫，`emitProgram` 末尾发射）：`box_int/float/str/bool`、`as_double`、`as_str`、`compare(ptr a,ptr b)→i32`（-1/0/1，按标签派发：数值提升 double、字符串 strcmp、布尔 payload、异类型按 tag 距离）、`print`/`println`（按标签 puts/printf）。
- **合成类型 "variant"**：`emitExpr` 对 Variant box 值返回伪类型字符串 `"variant"`，让 Variant 身份贯穿 `emitInfix`（`+` guard 前插比较分支）/`emitWriteLn` 等而无需平行类型表。逐点审计现有 switch。
- **标量 + 数组**：`emitVarDeclSingle` Variant 分支（`_var` suffix，generic fallback 前）；`arrayInfo.IsVariant` + `emitArrayIndex` asLValue/rvalue 类型分流；`emitAssign` 装箱（arr[i] 路径 + 标量 `_var` 路径，coercion 前）。
- **JsonGetArray 升级**：`emitJsonParseArray` 改调 `value_to_variant`（窥首字符分类 → box_str/float/bool，数字全 float box 与 Go json 的 float64 对齐）；`JsonArrayGetString` unbox via `as_str`；`JsonArrayLen` 不变。
- **Length(arr) 路由修复**：`emitCall` Length 分支先查 `arrayInfo` → `emitArrayLength`（slice len word / 静态常量），否则 strlen。此前 `emitArrayLength` 是死代码、`Length(arr)` 对数组返回 0（v0.3.1 起遗漏）。

**验证**：example56_variant 双后端输出逐字节一致（`arr[0]=10.0` 数值比较、`WriteLn(arr[i])` 按标签打印、`Length(arr)` 正确、字符串/布尔数组）。LLVM 测试 255→266（+11 Variant 测试），教程 49→50。

**务实范围**：Variant 算术（`v+1`）与 `map[String]Variant` 真实化留 v5.1（box 内存不释放与现有 no-GC 一致）。

---

## ✅ v0.4.9 修复：类方法/lambda DISubprogram + DILexicalBlock + jsonutil 嵌套数组

### 类方法/lambda DISubprogram

**症状**：v0.4.6 只给用户函数和 main 注册 DISubprogram，类方法（`emitMethod`）和 lambda（`emitLambdaFunc`）无调试元数据——OOP 方法不可逐行单步、`frame variable` 不显示 `self`/参数/捕获变量。

**修复**：`emitMethod`/`emitLambdaFunc` 复用 `emitFunctionDecl` 模式——`registerSubprogram` + `defineLineWithDbg` + `setDbgScope`/`setDbgNode` + `self`/参数/`result`/捕获变量 `emitDbgDeclare` + 退出 `setDbgScope(0)`/`clearDbgPos` + 合成 ret 前 `clearDbgPos`。stub 方法（`Body==nil`）不发调试信息。`nodeToken` 加 `FunctionDecl` 分支。

**验证**：LLDB 方法体内 `break`/`step`/`frame variable` 显示 `(long) self = ...`、参数值、捕获变量值；backtrace 显示 `__lambda_0` 帧。

### DILexicalBlock

**症状**：v0.4.6–v0.4.8 块内 `var` 声明的变量全归函数级 subprogram scope，块作用域语义在调试信息中丢失。

**修复**：`dbgMeta` 加 `lexBlocks` + `registerLexicalBlock()`；`emitBlockScoped` 进出块时切/恢复 `curScope`；`emitDbgMetadata` 发射 `!DILexicalBlock(scope: !parent, ...)`；`retainedNodes` 只含 subprogram 级变量（块作用域变量经 lexical block scope 链可达）。

**已知限制**：块作用域变量的 alloca 跟随 VarDecl 在块的基本块发射（非 entry block），LLVM location-list 生成器据此限制变量可用范围——LLDB 在块外（如 `WriteLn(y)` 调用点）可能报 `<variable not available>`。这是 v0.4.6 起 alloca-in-block 设计的固有行为（v0.4.8 同样存在，非 v0.4.9 回归）；DILexicalBlock 仍正确反映 scope 树。完整修复需把块内 alloca 提升到 entry block（留 v5.0）。

### jsonutil JsonGetArray 嵌套数组 + skip_nested off-by-one

**症状**：`JsonGetArray` 是 `ret ptr null` stub。同时 `skip_nested` 的 raw 子串丢失闭合 `]`/`}`（`length = end - start`，end 指向 close char 但 memcpy 不含它）——嵌套对象因 `parse_flat` 容忍未暴露，数组因 `parse_array` 遇缺 `]` 无限循环 → OOM/SIGKILL。

**修复**：`skip_nested` `length = endAfter - start`（含闭合 char）；`JsonGetArray` 升级为解析 raw 数组子串为字符串数组 slice `{ptr,i64,i64}`（标量存文本、嵌套对象/数组存 raw 子串）；新增 `parse_array` 状态机（growable buffer）+ `JsonArrayLen`/`JsonArrayGetString` 访问器；`emitAssign` 加 `_dyn` slice 结构 copy 分支；`sliceArgPtr` 从 ident 直接取 alloca。

**验证**：`{"items":["apple","banana","cherry"]}` → `JsonArrayLen=3` + 三字符串；`{"nums":[10,20,30]}` 数字数组；`{"users":[{...},{...}]}` 嵌套对象数组；缺失键 → 0 长度。

**务实范围**：完整 Variant 运行时（`array of Variant` 的 `arr[0] = 1.0` 数值比较）是 v5.0 级工作。v0.4.9 字符串数组版覆盖字符串/数字数组读取 80% 用例，不引入 Variant。

---

## ✅ v0.4.8 修复：example21 泛型类方法 codegen

**症状**：`example21_generic_class.klx` LLVM 后端输出 `Stack count: 0 / Pop: 0`（应为 `Stack count: 3 / Pop: 30`）。Go 后端正确。

**根因（三个）**：
1. 单态化未触发：`collectInstantiations` 的 `visitStmtForGenerics` VarDecl case 只 walk `s.Type`，不 walk `s.Value`。`var intStack := TStack<Integer>.Create()` 是类型推断，GenericType 从未被 walk。
2. constructor inference 不处理 CallExpression/GenericType：`emitVarDecl` 只识别 `TFoo.Create`（MemberExpression + Identifier），不处理 `TStack<Integer>.Create()`（CallExpression + GenericType）。
3. 类字段数组 GEP 未实现：`self.Items[i]` 的 Left 是 MemberExpression，`emitArrayIndex` 只处理 Identifier。

**修复**：
- `monomorph.go`：VarDecl case 加 walk s.Value
- `stmt.go`：`constructorClassName` 辅助函数处理 MemberExpression/CallExpression + Identifier/GenericType
- `class.go`：`FieldInfo.ArrayType` 字段 + 数组字段 LLVM 类型 `[N x T]`
- `array.go`：`emitArrayIndex` MemberExpression Left 分支 + `emitStaticArrayGEP`

**验证**：example21 LLVM 输出与 Go 后端逐字节一致（`Stack count: 3 / Pop: 30 / Pop: 20 / Stack count: 1 / Pop: World`）。

**附注**：example21 的静态数组字段 `array[0..99]` 现在也受益于 v0.4.7 的 LowerBound 修复（下界 0 → 不调整索引）。两个修复协同使泛型栈类完整工作。
