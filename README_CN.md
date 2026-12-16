# Kylix - 现代 Pascal 语言

[![Official Site](https://img.shields.io/badge/official-kylix.top-4f6ef7.svg)](https://kylix.top)
[![English](https://img.shields.io/badge/lang-English-blue.svg)](README.md)
[![版本](https://img.shields.io/badge/version-0.16.0-blue.svg)](CHANGELOG.md)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![自举](https://img.shields.io/badge/self--hosting-100%25-brightgreen.svg)](ROADMAP.md)

Kylix 是 Pascal 语言的现代化重构,设计为编译到 Go,或经 LLVM 后端编译为原生二进制。它将 Pascal 的清晰简洁与现代语言特性结合,并提供完整的 IDE 工具链和编辑器集成。

> 🌐 **官网**: [https://kylix.top](https://kylix.top) — 交互式文档、实时示例和完整功能展示。
>
> **[v0.17.0-dev](docs/v0.17.0.md)**（未发布） 修复相邻注释、截断输入诊断、标准库符号解析、自举退出码和桌面 LLVM 链接依赖。

> 🚀 **v0.16.0**: **`kylix mobile` 收口背单词。** `doctor`、`check`、`serve`，以及 `build android amd64|arm64` / `build ios simulator|device`，都走 `apps/vocab`。指错的 `ANDROID_NDK_HOME` 不会改用 `ANDROID_NDK_ROOT`。非 macOS 上的 iOS 目标在写出 `.a` 之前失败，并写明需要 macOS、完整 Xcode、`xcodegen`。CI 的 `mobile-android` 跑 doctor、check、两种 Android ABI 和 iOS 拒绝；`mobile-ios` 多编一份 vocab 模拟器 `.a`；`llvm-windows` 检查 WSL 提示。零基础步骤：[docs/MOBILE_TUTORIAL_CN.md](docs/MOBILE_TUTORIAL_CN.md)。命令说明：[docs/MOBILE_COMMANDS.md](docs/MOBILE_COMMANDS.md)。模拟器点击仍是手工步骤。AES/PBKDF2、httpclient、libpq 在 android/ios 上仍拒绝。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.15.0**: **示例壳、wasm32-wasi，以及移动端 stdlib。** Android（Kotlin + JNI + OkHttp）与 iOS（SwiftUI + URLSession）共用 `apps/shared/mobilecore.klx`（校验 + JSON 契约，不含 HTTP）。KylixAdmin 增加 `POST /api/login`、`POST /api/refresh`、`POST /api/logout` 与 `GET /api/notes`。同一用户可持有多张 refresh token（每个 `jti` 一行，上限 8）。壳用 EncryptedSharedPreferences / Keychain 持久化会话。CI 在 Linux 上检查 Android ELF `.so`，在 macOS 上检查 iOS `.a` 符号并做 SDK 链接冒烟，不启动模拟器（[多端指南](docs/MOBILE_APPS.md)）。LLVM 目标 `wasi/wasm32` 是 `wasm32-unknown-wasi`（无 DOM）；`--wasm` 仍是 `GOOS=js`（[WASI 指南](docs/WASI.md)）。android/ios 上 SHA-256/MD5 走可移植实现，sqlite 分端链接，不链 libcurl/OpenSSL/libpq。AES/PBKDF2 与 httpclient 在这两个目标上仍不可用。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.14.0**: **编译器多端能力——C ABI 导出与移动端交叉编译。** 函数/过程支持 **`[Export]` / `[Export('c_symbol')]`** 注解导出为标准 C 符号；**`kylix_free`** 注入建立严格的跨边界内存生命周期契约。**`--shared`** 一键产出动态共享库（`.so`/`.dylib`/`.dll`），`@main` 自动升格为 `@llvm.global_ctors` 模块构造器，加载即自动初始化；支持直接产出 `.o` 目标文件与 `.a` 静态库归档。扩展 **Target Triple** 支持 Android（`android/arm64`、`android/amd64`）与 iOS（`ios/arm64`、`ios/simulator-arm64`）；实现 `FindAndroidNdk()` 自动探测；在 macOS 上直接桥接 Xcode 链接出真正的 `platform IOS minos 16.0` 动态库与静态库；C 宿主 `dlopen`/`dlsym` 测试 100% 通过。详见 [CHANGELOG.md](CHANGELOG.md) 与 [C ABI 指南](docs/EXPORT_C_ABI.md)。
>
> 🚀 **v0.13.0**: **KylixAdmin 成为 PWA——并获得登录限流。** 后台现在可以从手机浏览器安装（manifest + service worker + 图标，全部由 `[Embed]` 烘焙进单二进制）；静态资源离线缓存、页面走网络。`≤900px` 断点获得 mobile-first 增强（列表表格变堆叠卡片、44px 触控目标、表单全宽）。登录限流（20 次失败/15 分钟/IP → 429）查 `login_logs` 而非内存桶——双端和重启看到同一窗口。详见 [CHANGELOG.md](CHANGELOG.md) 与 [H5 指南](docs/H5_GUIDE.md)。
>
> 🚀 **v0.12.0**: **KylixAdmin 走向可移植——并且一个文件就能部署。** 同一份 Kylix 源码现在既能跑 **sqlite 也能跑 postgres**：纯 Kylix 方言层 + **LLVM 端 libpq 后端**（原生代码，运行时不依赖 Go），并有双后端 E2E 作证——23 场景分别以 sqlite×{Go,LLVM} 与 postgres×{Go,LLVM} 运行，**transcript 逐字相同**。建表改由 `[Entity]` 元数据生成（缺表则建、元数据长列则 `ALTER TABLE ADD COLUMN`、类型漂移只告警），新增 **`[Embed('views','static')]`** 文件级属性把模板与静态资源烘进二进制——**一个可执行文件就是整套后台**（[部署指南](docs/ADMIN_DEPLOY.md)）。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.11.0**: **KylixAdmin 进入生产力阶段。** **通用 CRUD 引擎**——写一个带注解的类，得到列表（搜索/排序/分页）、新建/编辑表单（含校验）、删除、审计日志、菜单项与权限点，**不需要新 handler、新模板、新 SQL**（[指南](docs/ADMIN_CRUD_GUIDE.md)）。元数据由编译器在**两端**发射：新 stdlib 模块 `entitymeta`（LLVM 后端此前对 ORM/校验注解零支持）、新注解 `[Label]/[Searchable]/[Hidden]/[Nullable]/[Default]/[ReadOnly]`，且发射**以「程序含 `[Entity]`」为门**（无实体程序 IR 逐字节不变）。全部实体完成迁移——`main.klx` 从 775 行降到 103 行。另加**仪表盘**（统计卡 + 零依赖整数几何 SVG 图）、**个人中心**（改密、头像）与 **UI 设计系统**（设计令牌、组件、服务端渲染的三态亮暗主题、响应式）。顺带修复：LLVM cookie 解析器不跳 `;` 后空格（第二个及之后的 cookie 全都读不到）、`DbQueryScalar` 遇 NULL 列崩溃。双端 E2E 扩到 **22 场景**逐字对比。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.10.0**: **KylixAdmin 启航。** **LLVM 后端 Boehm GC**（`--gc=boehm` opt-in：~110 处用户数据分配点路由 `GC_malloc`；默认 malloc 模式 IR 逐字节不变；GC 教程 maxRSS 62MB→22MB）——issue #1 闭环，内存语义与 Go 后端对齐。外加 **KylixAdmin P2**：纯 Kylix 后台应用（`apps/admin/`）认证与 RBAC——PBKDF2-HMAC-SHA256（`Pbkdf2Hash/Pbkdf2Compare`，替代跨形态哈希不兼容的 BCrypt）、`SessionRegenerate`（防会话固定）、session-first `[Authenticated]`、**`[Role]` 守卫真体化**（LLVM 端原为空桩）、失败锁定持久化、Remember-me、users/roles/logs 页面（4 控制器 15 路由）、**双端 E2E**（`apps/admin/e2e.sh`，12 curl 场景 Go/LLVM 归一化逐字 diff，已入 CI）。另：修复混搭分配器 GC bug（htab 节点裸 malloc 而 key/value 走 GC——活 map/会话数据可能被错收）。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.9.0**: **1.0.0-rc 打磨。** KylixBoot 框架补齐（Session + CSRF、multipart 文件上传、`TResponse.Download/FileBytes/CSV`、分页、模板 layout/partials——三端同源）、**bootstrap boot server 落地**（example60 的 SKIP 解除：无 Go 编译器现在能编译并服务真实 HTTP 应用）、stdlib IR 重烘链路闭环（`scripts/rebake_stdlib_ir.sh` 含 `opt -passes=verify` 门，139→179 签名）、**CI 三平台重回全绿**（10 job，2026-08-13 起首次）+ 性能回归门禁 + API 稳定性冻结承诺（[docs/API_STABILITY.md](docs/API_STABILITY.md)）。IR 不动点保持（gen1 ≡ gen2，26.7 万行逐字节）。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.8.0**: **自举 stdlib（真自包含）。** `stdlib/stringutil.klx`（~490 行 20 函数——Trim/Split/Join/Pad…）单源编译到三端、per-request arena 推广（长跑 server 不泄漏）、htab magic 校验双端加固（错传句柄立即 exit 217，不再延迟成堆破坏）、boot server 多 cookie + 响应组装 realloc。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.7.2**: **CI 全绿 + 稳定性还债。** selfrepro job 改验真实 `--emit-llvm` IR 链（gen1 → gen2 → 逐字节比对）、LLVM 端支持类方法多返回（vtable 槽）、Boot* 函数表单一来源化（`internal/bootapi`）。退役的 Go-codegen bootstrap 路径现在显式报错。
>
> 🚀 **v0.7.1**: **Windows 一等公民**——纯 Kylix regex 引擎（回溯 VM，三端 parity）、真实 Winsock 网络（`-lws2_32` 自动链接）、`--target windows` 交叉链接（llvm-mingw，`--ld-path` + `--sysroot`）。
>
> 🚀 **v0.7.0**: **web 页面开发 + web 框架。** 纯 Kylix 编写的 Mustache 风格模板引擎（`stdlib/template_engine.klx`，Go/LLVM/bootstrap 三端同源）、页面渲染 API（`res.HTML`/`Redirect`、`req.Form`/`Cookie`、自定义 404/500 错误页、`static/` 静态资源、双后端真实 `BootRun` HTTP server）、一等公民 `error` 类型，以及 **example60 web 框架教程以真实端到端 HTTP server 测试运行**（launch + curl + kill）。v0.6.9 的 bootstrap 无 Go 闭环（逐字节 IR 不动点，gen1 ≡ gen2 ≡ gen3）保持不变。GitHub Release 现已附带预编译二进制与 bootstrap tarball（linux/darwin/windows）。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.6.9**: **bootstrap 编译器彻底摆脱 Go。** 编译器自身源码（`src/*.klx`，9 文件）经 `--emit-llvm` 产出 LLVM IR，链接成零 Go 依赖的原生 `gen2` 编译器，且 **gen1 ≡ gen2 ≡ gen3 逐字节一致（~220k 行 IR——真正的不动点）**。stdlib 以烘焙 IR 数据（`src/stdlib_ir.klx`）进入 bootstrap，免手写 15.5k 行 Go 移植。无捕获 lambda 与 JwtSign 修复补齐教程 sweep：**51/51 PASS**（bootstrap-vs-host 输出逐字 diff）。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.6.8**: boot server 补强 + stdlib 补全 + JetBrains 插件完善。`BootRun` 读取 POST body（`req.Body()`）、`req.JSON()` 绑定 JSON → `map[String]Variant`、`BootRegisterJwtAuth` 真校验 `Authorization: Bearer`（HS256）；stdlib 新增 `Base64URLEncode/Decode` + JSON 嵌套对象；JetBrains 插件新增 `.klx` 文件图标、Kylix Run 配置（`kylix run`）、未定义标识符 warning。详见 [CHANGELOG.md](CHANGELOG.md)。
> 🚀 **v0.6.7**: **JetBrains 插件** — 完整 Gradle Kotlin 项目（`jetbrains-plugin/`）：TextMate 语法高亮、LSP4IJ 桥接 `kylix lsp`（补全/跳转/重命名/格式化）、25 个 Live Templates，附完整安装使用手册。ROADMAP #9 ✅。详见 [CHANGELOG.md](CHANGELOG.md)。
> 🚀 **v0.6.6**: boot HTTP server + stdlib 补全。LLVM 端 `BootRun` 真实现 HTTP/1.1 服务器（路由表 + `:param` 路径参数 + `req.Param/Query/Header/Body`）——**KylixBoot 应用无 Go 工具链真正可用**。外加 jwt claims（Verify 返回 claims map + exp 过期 + JwtSubject/GetString/GetInt + Sign extraClaims）、cache TTL（PutWithTTL/Sweep）、HttpGetJSON → Variant map、UrlEncode/Decode、Variant div/mod。详见 [CHANGELOG.md](CHANGELOG.md)。
> 🚀 **v0.6.5**: WS 自回环 + 手写 SHA-1 修复 + KylixRT 完善 + 性能优化。单进程 WebSocket echo 自回环（分阶段 `WsDialConnect`/`WsDialFinish`，无需线程）；手写 SHA-1 替换 OpenSSL；字符串插值溢出修复；LLVM 后端 **-O0 编译提速 30×**（bootstrap 11.5s→0.38s，DCE 单遍 + 缓存提前 + mem2reg + disable-verify）。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.6.4**: LLVM stdlib 真实现 — `db.DbQueryRows`（`array of Variant`，每行一个 map，`row['col']` 索引取值）+ 完整 **websocket** 模块（RFC 6455 客户端+服务端：WsDial/WsAccept/WsSend/WsRecv/WsClose，握手 + 文本帧 + ping/pong 自动应答）。双后端教程 **51/51**。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🚀 **v0.6.3**: jwt 双端真实现（HS256 签名/验签，与 Python 逐字节一致）+ 分发 B（捆绑 LLVM 工具链）+ Variant 传参 segfault 修复。
>
> 🚀 **v0.6.2**: 跨平台 — LLVM target triple 参数化，**Linux 51/51 教程**，`kylix doctor` 预检。
>
> 🚀 **v0.6.1**: KylixRT — `kylix run` **无 Go 工具链**直接产出并运行原生二进制（自动探测 Go/LLVM）。
>
> 🚀 **v0.6.0**: 性能基准 + LLVM `-O2` 验证（575ms vs `-O0` 11.5s）。
>
> 🔥 **v0.5.9**: 多态 gate 缺口修复 + KylixBoot 注解自动装配移植完成 — 宿主编译器与 bootstrap 编译器对 `src/*.klx` 的基类发射收敛为一致（`type TNode interface`；3 处根因：GenerateClassDecl interface 分支 / CollectClassTypes 无条件填充 ClassIsBaseStr / 类型表达式多态分支发 ident.Value）；#4 KylixBoot autowire（`[Controller]`/`[Get]`/`[Inject]` 路由/DI 装配）+ #5 ORM 注解（`[Entity]`/`[Repository]`/`[Query]` → ToRow/FromRow + FindAll/FindById/Save/DeleteById + Query 方法）移植到 `src/generator.klx`。self-reproduction 不动点保持（`self_gen2 ≡ self_gen3`，7388 行逐字节一致），bootstrap 编译 51 教程 **51/51**，go test 16 包全绿。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🔥 **v0.5.8**: Runtime 正确性达成 51/51 — 泛型类静态数组 array[0..N] of T 误发为 []T 动态切片 → Items len=0 → Push panic。修复 GenerateTypeExpression 按 Dynamic 区分静态 [Size]T 与动态 []T。example21 runtime 正确。self-reproduction 不动点保持。go test 16 包全绿，教程 **51/51 (100%)**。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🔥 **v0.5.7**: LLVM 后端 bootstrap self-host 达成 **51/51 (100%)** — 自举源码 `src/*.klx`（7 文件 5250 行）经 LLVM 后端多文件构建成原生二进制 `main_self`（**无 Go 依赖**），编译全部 51 个教程示例产出的 Go 代码能 `go build` 成功并**正确运行**。本轮修复 28 个 codegen bug + 移植缺口，分三类：(1) LLVM codegen bug（Exit/funcExit 出口块——v0.5.5"整数解析失败"真因、裸方法调用、字符串拼接溢出、null 守卫、htb_get、map undef、repeat NextToken、Exception 顺序）；(2) 移植缺口（record/enum 值类型、stdlib 函数派发+error 包装+boot 类型、lambda、字符串转义、多返回、泛型 TStack<Integer>、validation stub、unit 段标记+forward 声明）；(3) 调试技术（lldb 函数名断点、main.ll IR、in-repo sweep、泛型 `>` 不消费）。go test 16 包全绿，教程 **51/51 (100%)**。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🔥 **v0.5.4**: LLVM 后端自举编译打通 — 自举源码 `src/*.klx`（7 文件 5250 行）经 LLVM 后端编译成原生二进制 `kylix_self_llvm`（127KB，**无 Go 依赖**），推进 KylixRT 里程碑（「LLVM 后端可编译 Kylix 编译器自身」）。IR 生成成功（736KB）→ llc 通过 → 链接成原生二进制 → 运行 exit 0 产出 Go 代码（含真换行 + WriteLn 语句识别 + is/as 运行时类型分派）。本轮修复 20+ 个 LLVM 后端缺口（类型系统、全局变量、record 支持、外部方法、is/as 运行时、map 值类型化、builtin 等）。go test 16 包全绿，教程 **51/51 (100%)**。详见 [CHANGELOG.md](CHANGELOG.md)。
>
> 🔥 **v0.5.3**: 自举编译器完成 round-trip 并自繁殖 — 自举产出的编译器 `kylix_self2` 能正确编译程序（hello.klx → `Hello, World!`），且 `kylix_self2` 重新编译 `src/*.klx` 得到 `kylix_self3`（后者同样能正确编译 hello）——编译器能编译自己。三处修复（都在 `src/generator.klx`，宿主 `generator/` 包零改动）：`Args` builtin、条件导入（扫描 needle 拆分避免编译器扫描自己输出时自检测）、`WriteEscapedGoString` 的 `\n`/`\t`/`\r` 转义保护。`self_7.go` ≡ `self_7_gen2.go`（5390 行，接近不动点）。
>
> 🎉 **v0.5.2**: 自举编译器构建打通 — 自举源码 `src/*.klx`（7 文件 5250 行）首次构建成可运行的 `kylix_self` 二进制（208 个 Go 构建错误 → 0）。多态基类 opt-in interface codegen（程序含 `is`/`as` 时把「有子类的基类」发射成空 interface，否则保留 struct 嵌入 → 教程不回归）+ `Args` builtin。`kylix_self` 运行产出 5238 行 Go 编译器代码。go test 16 包全绿，教程 **51/51 (100%)**。
>
> 🎉 **v0.5.1**: 完成 Variant 运行时 — `map[String]Variant` 真实化（htab 值槽存 Variant box，`m['pi']=3.14` 按 `variant_compare` 标签派发，JsonDecodeMap 产出真实 Variant map，JsonGet\* 全部 unbox）+ Variant 算术（`variant_add/sub/mul/div` 按标签派发）+ `n := v` 解箱。LLVM 测试 274，教程通过率 **51/51 (100%)**。

> 🎉 **v0.5.0**: Variant 运行时 — boxed-pointer `{tag, payload}` 动态值（标量 `var v: Variant` + `array of Variant`），赋值按类型装箱、比较按标签派发、`WriteLn` 按标签打印；jsonutil `JsonGetArray` 升级为类型标签化 Variant 切片（与 Go json float64 对齐 → 双端 parity）；顺带修复 `Length(arr)` 路由。LLVM 测试 266，教程通过率 **50/50 (100%)**。

## 特性

### 核心 Pascal 特性
- 强类型并支持类型推导
- 过程和函数
- 控制结构 (if、while、for、case、repeat)
- 记录和数组
- 异常处理

### 现代化扩展
- **类型推导**: `var x := 42;` — 从字面量推导出 Integer
- **泛型约束**: `TBox<T: IComparable>` — 验证类型参数
- **Lambda 表达式**: `var square = (x: Integer) -> x * x;`
- **泛型**: 声明类型参数: `TList<T>`、`function Foo<T>(x: T): T`
- **泛型类型引用**: `TList<Integer>`、`TPair<String, Integer>`
- **Async/Await**: `async function FetchData(): String;`
- **模式匹配**: `match value { 0 => 'zero', _ => 'other' }`
- **类与接口**: 面向对象编程支持
- **属性**: 带有 getter 和 setter
- **ForEach 循环**: `for item in collection do`
- **字符串插值**: `'Hello, ${name}!'`
- **现代异常处理**: try/except/finally,`on E: Type do` 子句

### 完整工具链 (v0.2.0+)
- **测试**: `kylix test` — 发现并运行 `*_test.klx` 中的 `Test*` 过程
- **基准测试**: `kylix bench` — 衡量 `Bench*` 过程的性能
- **文档生成**: `kylix doc` — 从 `//` 文档注释生成 Markdown
- **类型检查**: 含错误代码 (KLX001–499)、错误恢复、"你是否想用?" 建议
- **LSP 服务器**: 完整 IDE 支持 — 补全、悬停、诊断、签名帮助、增量同步 (v0.2.3)
- **包管理器**: `kylix add`、`kylix remove`、`kylix publish` 管理和发布包
- **REPL**: 多行输入、Tab 补全、`:load`/`:type` 元命令 (v0.2.3)
- **调试器**: `kylix debug` 集成 Delve (v0.2.3)
- **WebAssembly**: `kylix build --wasm` 编译为 .wasm (v0.2.3)
- **WASI**: `kylix build --wasi` 编译为 WASI 目标 (v0.3.0-alpha)
- **LLVM 后端**: `kylix build --backend=llvm` 原生代码，绕过 Go 工具链。**57 个教程全部在 LLVM 后端编译+运行 (100%，含 example60 真实 HTTP server E2E)**（Go 后端 sweep 58/58——多文件模块示例记 2 项），支持逐行 DWARF 调试（`-g`，LLDB 逐行单步 + 变量检视，含类方法/lambda DISubprogram + 块作用域 DILexicalBlock）、泛型类方法（TStack<T>.Push/Pop）、静态数组真实下界，以及日益完善的**真实 IR stdlib**：db（DbOpen/DbExec/DbQueryScalar/**DbQueryRows**）、**websocket**（RFC 6455 客户端+服务端）、jwt（HS256）、httpclient、sysutil、datetime、jsonutil、crypto（含 **PBKDF2**，v0.10.0）、encoding、cache、boot，外加三端同源的纯 Kylix unit：**regex**（回溯引擎，v0.7.1）、**stringutil**（v0.8.0）、**template_engine** 含 layout/partials（v0.9.0）。还有：`--target` 交叉编译（v0.6.2）、`--llvm-opt=2` 优化通道、**`--gc=boehm`**（v0.10.0，opt-in Boehm GC）、`kylix doctor` 环境预检、**`--emit-llvm`**（v0.6.9，bootstrap 无 Go 自举链路的基础）。
- **Bootstrap 无 Go 闭环 (v0.6.9)**: 编译器自身源码（`src/*.klx`）经 `--emit-llvm` 产出 IR，链接成零 Go 依赖的原生 `gen2` 编译器，迭代至**逐字节 IR 不动点**（gen1 ≡ gen2，~26.7 万行）。stdlib 以烘焙 IR 数据（`src/stdlib_ir.klx`）进入 bootstrap。**教程 sweep 57 PASS + 1 SKIP**（bootstrap-vs-host 逐字 diff，`scripts/test_bootstrap_all.sh`；SKIP 为 example60 的 launch+curl E2E，v0.9.0 经 bootstrap boot server 落地后解除）。
- **KylixBoot 框架**: Spring Boot 式注解驱动的 Web 应用 (v0.3.1)
- **注解自动装配**: `[Controller]`/`[Get]`/`[Post]`/`[Put]`/`[Delete]` 自动路由注册 (v0.3.2)
- **依赖注入**: `[Service]`/`[Component]`/`[Inject]` 编译期自动装配 (v0.3.2)
- **Procedure 风格 handler**: `procedure M(req; res)` 与 function 风格并存 (v0.3.2)
- **校验注解**: `[Required]`/`[Email]`/`[Min]`/`[Max]`/`[MinLen]`/`[MaxLen]` → `Validate()`/`IsValid()` (v0.3.2)
- **安全注解**: `[Authenticated]`/`[Role('admin')]` 按路由守卫 (v0.3.2)
- **ORM 注解**: `[Entity]`/`[Column]`/`[PrimaryKey]`/`[Repository]`/`[Query]` 声明式数据层 (v0.3.2)
- **注解诊断**: KLX207–KLX213 框架契约错误 (v0.3.2)
- **国际化**: 通过 `KYLIX_LANG=zh` 切换中文错误消息 (v0.2.3)

## 安装

### 方式一：下载预编译二进制（GitHub Release）

每个 Release 附带这些资产：

| 资产 | 内容 |
|---|---|
| `kylix-linux-amd64` / `kylix-linux-arm64` / `kylix-darwin-amd64` / `kylix-darwin-arm64` / `kylix-windows-amd64.exe` | `kylix` CLI（单个 Go 二进制——内置 Go 后端；LLVM 后端需本机工具链，见下） |
| `kylix-bootstrap-linux-amd64.tar.gz` / `kylix-bootstrap-macos-arm64.tar.gz` | **自举编译器** `main_self`——Kylix 自己编译自己，纯原生二进制**运行时无 Go 依赖**，附 `USAGE.md`（[docs/BOOTSTRAP_USAGE.md](docs/BOOTSTRAP_USAGE.md)） |
| `llvm-mingw-ucrt-x86_64.zip` | Windows 原生 LLVM 工具链（llc/opt/clang + mingw-w64 sysroot），供 Windows 端 LLVM 后端使用 |

**Linux / macOS**（选择对应平台资产）：

```bash
gh release download v0.10.0 -p 'kylix-linux-amd64'    # 或到 Releases 页面下载
mv kylix-linux-amd64 kylix && chmod +x kylix
sudo mv kylix /usr/local/bin/    # 或任意 PATH 目录
./kylix doctor                   # 诊断 go / llc / clang / opt / sqlite3 / curl / openssl
```

macOS 注意：

- 若用**浏览器**下载，二进制会带 Gatekeeper 隔离属性、启动即被杀——执行一次
  `xattr -dr com.apple.quarantine kylix` 即可（curl/`gh` 下载不受影响）
- LLVM 后端需 `brew install llvm`（确保 `llc`/`clang` 在 PATH 上）；机器上没有
  Go 工具链时 `kylix run` 会自动回退 LLVM 后端

**Windows**：

```bat
ren kylix-windows-amd64.exe kylix.exe
kylix.exe doctor
```

- Go 后端需要 Go 工具链；**LLVM 后端**需下载 `llvm-mingw-ucrt-x86_64.zip` 资产，
  解压后把其中 `bin\` 目录加入 `PATH`，或把解压出的工具链放到 `kylix.exe` 旁
  （FindLLVM 也会在可执行文件旁找 `llvm\bin`）

**Bootstrap tarball**（可选——无 Go 编译器）：

```bash
tar xzf kylix-bootstrap-macos-arm64.tar.gz    # main_self + USAGE.md
```

自举编译器在**没有 Go 工具链**的机器上把 Kylix 编译为 LLVM IR（
`main_self --emit-llvm hello.klx`），再用 `llc`/`clang` 链接为原生二进制——
完整链路与运行时库要求（`libcrypto`/`libsqlite3`/`libcurl`）见
[docs/BOOTSTRAP_USAGE.md](docs/BOOTSTRAP_USAGE.md)。

### 方式二：源码构建

```bash
# 克隆仓库
git clone https://github.com/astra-zhao/kylix.git
cd kylix

# 编译编译器
go build -o kylix cmd/kylix/main.go

# 加入 PATH (可选)
export PATH=$PATH:$(pwd)
```

**Go 后端**（默认）需要 Go 工具链。**LLVM 后端**（`--backend=llvm`）产出**无 Go 运行时依赖**的原生二进制,但需要 LLVM 工具链 —— 用 `kylix doctor` 检查：

```bash
# macOS
brew install llvm
# Linux
sudo apt-get install llvm clang libsqlite3-dev libcurl4-openssl-dev libssl-dev

./kylix doctor   # 诊断 go / llc / clang / opt / sqlite3 / curl / openssl
```

`kylix run` 自动选择：PATH 上有 Go 工具链走 Go,否则走 LLVM 后端 —— 所以在装了 LLVM 但没装 Go 的机器上,`kylix run hello.klx` 依然可用。跨平台用 `--target`：`kylix build --backend=llvm --target=linux/amd64`（链接异平台需要该平台的工具链/CRT —— 见 CI）。

## 快速开始

```bash
# 创建新项目
./kylix new myapp
cd myapp

# 编译并运行
./kylix run

# 检查语法
./kylix check

# 格式化代码
./kylix fmt
```

## CLI 命令

```bash
kylix new <name>       # 创建新项目
kylix build            # 编译项目或文件
kylix build --wasm     # 编译为 WebAssembly
kylix build --wasi     # 编译为 WASI (wasip1/wasm, Go 1.21+)
kylix build --backend=llvm  # 通过 LLVM 原生后端编译
kylix build --backend=llvm --llvm-opt=2  # 启用 LLVM 优化（-O2）
kylix run              # 编译并运行
kylix check            # 项目级类型检查 (跨文件)
kylix fmt              # 格式化源文件
kylix test             # 运行测试 (*_test.klx)
kylix bench            # 运行基准测试 (*_bench.klx)
kylix doc              # 从注释生成 Markdown 文档
kylix debug            # 启动 Delve 调试器 (需安装 dlv)
kylix repl             # 交互式 REPL
kylix lsp              # 启动 LSP 服务 (供编辑器)
kylix test             # 运行测试 (*_test.klx; --backend=llvm 无 Go 也可跑)
kylix bench            # 运行基准测试 (*_bench.klx; 支持 --backend=llvm)
kylix doc              # 从 // 注释生成 Markdown 文档
kylix debug            # 启动 Delve 调试器 (需安装 dlv)
kylix add <pkg>        # 添加依赖包
kylix remove <pkg>     # 删除依赖包
kylix publish          # 发布包到注册中心
kylix doctor           # 环境预检 (go / llc / clang / opt / 系统库)
kylix version          # 显示版本
kylix help             # 显示帮助
```

## 示例

### Hello World
```pascal
program Hello;
begin
  WriteLn('Hello, Kylix World!');
end.
```

### 类型推导
```pascal
var count := 42;
var message := 'Inferred as string';
var ratio := 3.14;
```

### 函数
```pascal
function Add(a: Integer; b: Integer): Integer;
begin
  result := a + b;
end;

// Lambda
var square := (x: Integer) -> x * x;
```

### 类
```pascal
class Animal
private
  var Name: String;
public
  constructor Create(name: String);
  begin
    Name := name;
  end;

  procedure Speak; virtual;
  begin
    WriteLn(Name, ' makes a sound');
  end;
end;

class Dog inherits Animal
public
  procedure Speak; override;
  begin
    WriteLn(Name, ' barks!');
  end;
end;
```

### 模式匹配
```pascal
match value {
  0 => 'zero',
  1, 2, 3 => 'small',
  when value > 100 => 'large',
  _ => 'other'
};
```

### Async/Await
```pascal
async function FetchData(url: String): String;
begin
  // 异步操作
  result := 'Data from ' + url;
end;

var data := await FetchData('http://example.com');
```

### 异常处理 (ON 子句)
```pascal
try
  raise Exception.Create('test');
except
  on E: Exception do
    WriteLn('Caught: ' + E.Message);
  else
    WriteLn('Unknown exception');
end;
```

### 泛型类与泛型函数
```pascal
type
  TPair<T1, T2> = class
    First: T1;
    Second: T2;
  end;

function CreatePair<T>(x: T; y: T): TPair<T, T>;
begin
  Result := TPair<T, T>.Create;
end;

var
  pair: TPair<Integer, String>;
begin
  pair := CreatePair<Integer>(42, 'hello');
end.
```

### 匿名过程与匿名函数
```pascal
// 匿名过程
var greet := procedure()
begin
  WriteLn('Hello!');
end;
greet();

// 带参数的匿名函数
var add := function(a: Integer; b: Integer): Integer
begin
  result := a + b;
end;
WriteLn(add(10, 20));  // 30
```

### Web 服务器
```pascal
program WebApp;
uses web;
var
  app: TServer;
begin
  app := web.createServer(8080);

  // GET 路由
  app.get('/', procedure(req: TRequest; res: TResponse)
  begin
    res.send('Hello, Kylix Web!');
  end);

  // 带路径参数的 JSON API
  app.get('/api/users/:id', procedure(req: TRequest; res: TResponse)
  var
    userId: String;
  begin
    userId := req.param('id');
    res.json(record id := userId; name := 'User ' + userId; end);
  end);

  // 处理 JSON body 的 POST 路由
  app.post('/api/users', procedure(req: TRequest; res: TResponse)
  var
    body: record name: String; email: String; end;
  begin
    req.json(body);
    res.status(201).json(body);
  end);

  // 中间件
  app.use(web.loggerMiddleware());

  // 静态文件
  app.static('/public', './static');

  app.listen();
end.
```

### 测试 (v0.2.0+)
```pascal
// math_test.klx
unit math_test;
uses math;

procedure Setup;
begin
  // 每个测试前运行
end;

procedure Teardown;
begin
  // 每个测试后运行 (defer)
end;

procedure TestAdd;
begin
  Assert(Add(2, 3) = 5, 'expected 2+3=5');
end;
```

```bash
$ kylix test --filter Add math_test.klx
  ok  TestAdd
1 passed, 0 failed (filter: "Add")
```

## 标准库

### Web 框架 (`web`)
HTTP 服务器,支持路由、中间件、请求/响应处理。

```pascal
uses web;

app := web.createServer(8080);
app.get('/api/users', procedure(req: TRequest; res: TResponse)
begin
  res.json(users);
end);
app.listen();
```

### 依赖注入 (`container`)
IoC 容器,支持 singleton、transient、scoped 生命周期。

```pascal
uses container;

di := NewContainer;
di.RegisterSingleton('UserService', function: TUserService
begin
  result := TUserService.Create;
end);

service := di.Resolve('UserService').(TUserService);
```

### 配置 (`config`)
从环境变量加载配置,提供类型安全的访问器。

```pascal
uses config;

cfg := NewConfig;
cfg.SetPrefix('APP');
cfg.LoadFromEnv;

port := cfg.GetIntDefault('PORT', 8080);
debug := cfg.GetBoolDefault('DEBUG', false);
```

### 中间件 (`middleware`)
为常见 Web 应用预置的中间件。

```pascal
uses middleware;

app.use(NewRequestIDMiddleware.Handle);
app.use(NewLoggingMiddleware.Handle);
app.use(NewCORSMiddleware.Handle);
app.use(NewAuthMiddleware(ValidateToken).Handle);
app.use(NewRateLimitMiddleware(100, 60).Handle);
```

### 验证 (`validation`)
请求验证,提供流式 API 和常用验证器。

```pascal
uses validation;

validator := NewRequestValidator(req);
validator.Required(['name', 'email']);
validator.Email('email');
validator.MinLength('password', 8);

if not validator.IsValid then
  res.status(400).json(validator.Errors);
```

### ORM (`orm`)
数据库 ORM,支持 MySQL、PostgreSQL、SQLite,提供查询构造器和迁移工具。

```pascal
uses orm;

// 连接数据库
dbConfig := TConnectionConfig{
  Type: DBSQLite,
  Database: './app.db'
};
db := NewDatabase(dbConfig);
orm := NewORM(db);

// 插入
data := map[string]interface{}{
  'name': 'John',
  'email': 'john@example.com'
};
id := orm.Insert('users', data);

// 用查询构造器查询
qb := orm.QueryBuilder('users');
qb.Where('age', '>', 18);
qb.OrderBy('name', 'ASC');
qb.Limit(10);
users := orm.Execute(qb);

// 按 ID 查找
user := orm.Find('users', 1);

// 更新
orm.Update('users',
  map[string]interface{}{'id': 1},  // 条件
  map[string]interface{}{'name': 'Jane'}  // 数据
);

// 删除
orm.Delete('users', map[string]interface{}{'id': 1});
```

### 模板引擎 (`template`)
HTML 模板渲染,支持 layout、partial、自定义函数。

```pascal
uses template;

engine := NewTemplateEngine;
engine.SetTemplateDir('./templates');

// 注册 layout
engine.RegisterLayout('main',
  '<html><body>{{.Content}}</body></html>');

// 注册 partial
engine.RegisterPartial('header', '<h1>My App</h1>');

// 渲染
view := NewView(engine);
view.With('Title', 'Home');
view.With('Message', 'Welcome!');
view.WithLayout('main');
html := view.Render('home.html');
res.HTML(html);
```

### 自动配置 (`autoconfig`)
从多个源加载配置,带环境检测。

```pascal
uses autoconfig;

config := NewAutoConfig('myapp');
config.DetectEnvironment;       // 从 APP_ENV 检测
config.SetConfigDir('./config');
config.AddDefaultSources;       // config.json、config.{env}.json、env vars
config.Load;

// 访问配置
port := config.GetInt('server.port');
dbHost := config.GetString('database.host');
debug := config.GetBool('app.debug');

// 环境检查
if config.IsProduction then
  // 生产环境特定逻辑
```

### 文件 I/O (`sysutil`)
文件和目录操作,提供 Pascal 风格的 API。

```pascal
uses sysutil;

// 读/写文件
content := sysutil.ReadFile('data.txt');
sysutil.WriteFile('output.txt', 'Hello, World!');
sysutil.AppendFile('log.txt', 'New line');

// 文件操作
if sysutil.FileExists('config.json') then
  WriteLn('Config found');

sysutil.CreateDir('new_folder');
sysutil.CopyFile('src.txt', 'dst.txt');
sysutil.DeleteFile('temp.txt');

// 列文件
files := sysutil.ListDir('./');
matches := sysutil.ListFiles('*.klx');

// 路径工具
fullPath := sysutil.PathJoin('dir', 'sub', 'file.txt');
dir := sysutil.PathDir('/home/user/doc.txt');
ext := sysutil.PathExt('photo.jpg');

// 行级 I/O
lines := sysutil.ReadLines('data.csv');
sysutil.WriteLines('output.csv', lines);
```

### JSON (`jsonutil`)
JSON 编解码与操作。

```pascal
uses jsonutil;

// 编码为 JSON
jsonStr := jsonutil.JsonEncode(data);
pretty := jsonutil.JsonEncodePretty(data);

// 解析 JSON
obj := jsonutil.JsonDecodeMap('{"name": "Kylix", "version": 1}');
name := jsonutil.JsonGetString(obj, 'name');
ver := jsonutil.JsonGetInt(obj, 'version');

// 类型安全访问器
flag := jsonutil.JsonGetBool(obj, 'active');
pi := jsonutil.JsonGetFloat(obj, 'pi');
child := jsonutil.JsonGetMap(obj, 'nested');
items := jsonutil.JsonGetArray(obj, 'list');

// 验证
if jsonutil.JsonIsValid(input) then
  WriteLn('Valid JSON');

// 文件 I/O
data := jsonutil.JsonReadFile('config.json');
jsonutil.JsonWriteFile('output.json', data);
```

### 日期时间 (`datetime`)
日期与时间操作,支持算术和格式化。

```pascal
uses datetime;

// 当前时间
now := datetime.Now();
WriteLn(now.FormatDateTime());  // 2024-06-15 10:30:00
WriteLn(now.FormatDate());      // 2024-06-15

// 创建日期
birthday := datetime.MakeDate(1990, 5, 15);
meeting := datetime.MakeTime(2024, 12, 25, 14, 30, 0);

// 日期算术
nextWeek := now.AddDays(7);
nextMonth := now.AddMonths(1);
tomorrow := now.AddDays(1);

// 比较
days := now.DiffDays(birthday);
if now.After(deadline) then
  WriteLn('Overdue!');

// 工具方法
if now.IsWeekend() then
  WriteLn('Weekend!');
if now.IsLeapYear() then
  WriteLn('Leap year');
WriteLn('Day: ' + now.DayName());
WriteLn('Month: ' + now.MonthName());

// 解析
dt := datetime.ParseDate('2024-06-15');
dt2 := datetime.ParseDateTime('2024-06-15 10:30:00');

// 时间戳
ts := datetime.GetTimestamp();    // Unix 秒
tsMs := datetime.GetTimestampMs(); // Unix 毫秒
```

### 正则表达式 (`regex`)
模式匹配、查找、文本替换。

```pascal
uses regex;

// 快速模式检查
if regex.IsEmail('user@example.com') then
  WriteLn('Valid email');

if regex.IsNumeric('12345') then
  WriteLn('All digits');

if regex.IsURL('https://example.com') then
  WriteLn('Valid URL');

// 查找与替换
match := regex.RegexFind('[0-9]+', 'Order #12345');
// match = '12345'

result := regex.RegexReplace('\s+', 'a  b  c', ' ');
// result = 'a b c'

// 编译后的 regex (可重用)
re := regex.RegexMustCompile('(\w+)@(\w+)');
if re.Match('user@host') then
  groups := re.Groups('user@host');
  // groups[1] = 'user', groups[2] = 'host'

// 分割
parts := regex.RegexSplit(',', 'a,b,c,d');
// parts = ['a', 'b', 'c', 'd']

// 提取所有数字
nums := regex.ExtractNumbers('Room 42, Floor 3, Building 7');
// nums = ['42', '3', '7']
```

### HTTP 客户端 (`httpclient`) — v0.3.0-alpha

一键 HTTP 辅助函数和可复用客户端，支持自定义 Header。

```pascal
uses httpclient;

// 一键 GET
body := HttpGet('https://api.example.com/data');

// 一键 POST，返回 JSON 响应
resp := HttpGetJSON('https://api.example.com/items');

// 可复用客户端，带自定义 Header
client := NewHttpClient('https://api.example.com');
client.SetHeader('Authorization', 'Bearer ' + token);
body := client.Get('/users');
WriteLn(IntToStr(client.StatusCode()));
```

### WASI (`wasi`) — v0.3.0-alpha

适用于 WASI 运行时（Wasmtime、Node.js、Cloudflare Workers）的可移植系统接口。Go 路径是 `kylix build --wasi`（`GOOS=wasip1`）。LLVM 纯逻辑路径是 `kylix build --backend=llvm --target wasi/wasm32`，没有 DOM，见 [docs/WASI.md](docs/WASI.md)。

```pascal
uses wasi;

begin
  WriteLn('Hello from WASI!');
  WriteLn('Arg count: ' + IntToStr(ArgCount()));
  WriteLn('First arg: ' + Arg(0));

  var val := GetEnvOrDefault('PORT', '8080');
  WriteLn('PORT=' + val);

  var ms := ElapsedMs();
  WriteLn('Elapsed: ' + IntToStr(ms) + ' ms');
end.
```

### KylixBoot 框架 (`boot`) — v0.3.1+

Spring Boot 式 Web 框架：带路径参数的路由、DI 容器、优雅停机、环境变量配置和内置中间件。

```pascal
program HelloBoot;
uses boot;

begin
  // 通过全局快捷方式注册路由
  boot.GET('/', procedure(req: TRequest; res: TResponse)
  begin
    res.Send('Hello, KylixBoot!');
  end);

  boot.GET('/users/:id', procedure(req: TRequest; res: TResponse)
  begin
    res.JSON(record id := req.Param('id'); end);
  end);

  // 内置中间件
  boot.Use(boot.Logger());
  boot.Use(boot.Recover());
  boot.Use(boot.CORS());

  // 内置优雅停机
  boot.Listen(':8080');
end.
```

容器支持：

```pascal
// DI 容器
container := boot.NewContainer();
container.RegisterSingleton('UserService', TUserService);
container.RegisterTransient('Request', TRequestScope);

// 基于反射的注入
container.Inject(controller);
```

23 个单元测试位于 `pkg/boot/`；声明文件在 `stdlib/klx/boot.klx`。

### KylixBoot 注解 — v0.3.2+

编译器现在会直接从注解自动装配整套栈，你不再需要手动调用 `boot.GET`：

```pascal
program App;
uses boot, orm;

[Entity('users')]
type
  TUser = class
    [PrimaryKey]
    Id: Integer;
    [Column('email')]
    Email: String;
  end;

[Repository(TUser)]
type
  TUserRepository = class
    [Query('SELECT * FROM users WHERE email = ?')]
    function ByEmail(email: String): TUser;
  end;

[Service]
type
  TUserService = class
    [Inject]
    Repo: TUserRepository;
    function Greeting(): String;
    begin result := 'hello from service'; end;
  end;

[Controller('/api')]
type
  TUserController = class
    [Inject]
    UserService: TUserService;

    [Get('/hello')]
    [Authenticated]
    function Hello(req: TRequest): TResponse;
    begin
      result := BootText(200, self.UserService.Greeting());
    end;

    [Get('/users')]
    [Role('admin')]
    function Users(req: TRequest): TResponse;
    begin
      result := BootJSON(200, record ok := true; end);
    end;
  end;

begin
  WriteLn('KylixBoot annotations ready');
end.
```

编译器会在你的 `main()` 之前生成：

- `[Service]`/`[Component]` 类的单例 + `BootRegisterInstance`
- `TUser.ToRow()` / `FromRow()` 字段映射助手
- `TUserRepository.FindAll/FindById/Save/DeleteById` + `ByEmail` 查询体
- 强类型 `[Inject]` 字段赋值
- 通过 `BootGET`/`BootPOST` 注册的路由闭包，并为 `[Authenticated]`/`[Role]` 注入 `BootEnforceAuth`/`BootEnforceRole` 守卫

非法注解会在 codegen 之前以 `KLX207`–`KLX213` 报错（重复路由、非法参数、不支持的 handler 签名、缺失注入目标、非法 validation/security/ORM 用法）。

可运行示例见 `examples/complete-tutorial/12_special_features/example42..47`。

### 注解语法 (`[Attribute]`) — v0.3.1+

注解为类、类型、函数和字段附加元数据，是声明式 API（路由注册、ORM 映射、DI、校验）的基础。

```pascal
[Controller('/api/users')]
type
  TUserController = class
    [Inject]
    UserRepo: TUserRepository;

    [Get('/')]
    function ListUsers(req: TRequest): TResponse;
    begin
      result := req.JSON(UserRepo.FindAll());
    end;

    [Post('/'), Authenticated]
    function CreateUser(req: TRequest): TResponse;
    begin
      var user := req.Body<TUser>();
      UserRepo.Save(user);
      result := req.Created(user);
    end;
  end;

[Entity('users')]
type
  TUser = class
    [Column('id'), PrimaryKey]
    Id: Integer;
    [Required, Email]
    Email: String;
  end;
```

注解在 AST 层解析（`ast.Attribute`），附加到 `ClassDecl`/`TypeDecl`/`FunctionDecl`/`VarDecl`，为 v3.2 的自动路由注册 + ORM 代码生成做准备。

### 纯 Kylix stdlib (v2.1+)

四个模块完全用 Kylix 自身实现:

| 模块 | 函数数 | 内容 |
|------|--------|------|
| `strutil` | 8 | Reverse、StartsWith、EndsWith、Contains、PadLeft、PadRight... |
| `mathutil` | 12 | Abs、Min、Max、Pow、Gcd、Lcm、Factorial、IsPrime... |
| `arrayutil` | 8 | Sum、Product、MinValue、MaxValue、Contains、IndexOf、Reverse... |
| `collections` | TIntList 类 | Count、Get、Add、Clear、IsEmpty、Sum |

```pascal
uses strutil, mathutil;

WriteLn(Reverse('hello'));      // olleh
WriteLn(IsPrime(17));            // true
WriteLn(Pow(2, 10));             // 1024
WriteLn(PadLeft('42', 5, '0'));  // 00042
```

## 语言参考

### 类型
- `Integer` - 64 位整数 (映射到 Go 的 `int64`)
- `Real` - 64 位浮点 (映射到 Go 的 `float64`)
- `Boolean` - 布尔值
- `String` - 字符串
- `Char` - 单字符 (映射到 Go 的 `byte`)

### 操作符
- 算术: `+`、`-`、`*`、`/`、`div`、`mod`
- 比较: `=`、`<>`、`<`、`>`、`<=`、`>=`
- 逻辑: `and`、`or`、`not`、`xor`
- 赋值: `:=`、`=`

### 控制结构
- `if/then/else`
- `while/do`
- `for/to/downto`
- `for/in` (foreach)
- `repeat/until`
- `case/of`
- `match` (模式匹配)
- `try/except/finally`

### 声明
- `var` - 变量声明
- `const` - 常量声明
- `type` - 类型声明
- `function` - 带返回值的函数
- `procedure` - 不带返回值的过程
- `class` - 类声明
- `interface` - 接口声明

## 项目结构

```
kylix/
├── cmd/kylix/          # CLI 入口
│   ├── main.go             # 命令分发
│   ├── cmd_build.go        # build / WASM / WASI / LLVM
│   ├── cmd_run.go          # run
│   ├── cmd_other.go        # check / fmt / new
│   ├── cmd_package.go      # add / install / remove / publish
│   ├── cmd_testcmd.go      # test (Setup/Teardown/--filter)
│   ├── cmd_bench.go        # bench
│   ├── cmd_doc.go          # doc
│   └── cmd_debug.go        # debug (Delve)
├── pkg/
│   ├── compiler/       # 编译 API + 增量缓存
│   ├── project/        # 项目管理 (kylix.toml)
│   ├── pkgmgr/         # 包管理器 (add/install/remove/publish)
│   ├── llvmgen/        # LLVM 原生后端 (v0.3.0-alpha)
│   │   ├── codegen.go      # 生成器核心、SSA、字符串常量池
│   │   ├── expr.go         # 表达式 codegen
│   │   ├── stmt.go         # 语句 codegen
│   │   ├── class.go        # 类/vtable codegen
│   │   └── compile.go      # 完整管道：AST → binary
│   ├── wasi/           # WASI 系统调用层 (v0.3.0-alpha)
│   │   ├── wasi.go         # 包文档
│   │   ├── wasi_stub.go    # 非 WASI stub（本地测试）
│   │   └── wasi_wasip1.go  # WASI 原生实现
│   ├── formatter/      # 源代码格式化
│   ├── lsp/            # Language Server Protocol (含增量同步)
│   ├── repl/           # 交互式 REPL (Tab 补全)
│   ├── testrunner/     # 测试与基准测试
│   ├── docgen/         # 文档生成器
│   └── i18n/           # 错误信息国际化 (中文/英文)
├── registry/           # 包注册中心服务端 (v0.3.0-alpha)
│   ├── internal/
│   │   ├── api/        # REST API 处理器
│   │   ├── auth/       # Bearer token 认证
│   │   ├── db/         # SQLite/PostgreSQL 存储
│   │   └── models/     # 数据模型
│   └── web/templates/  # htmx + Tailwind CSS 前端
├── stdlib/             # 标准库
│   ├── web.go              # Web 框架
│   ├── orm.go              # 数据库连接 + 事务
│   ├── orm_query.go        # QueryBuilder 流式 API
│   ├── orm_migrate.go      # ORM CRUD + 迁移
│   ├── http_client.go      # HTTP 客户端 (v0.3.0-alpha)
│   ├── klx/                # LSP 自动补全声明文件
│   │   ├── sysutil.klx, datetime.klx, regex.klx
│   │   ├── jsonutil.klx, httpclient.klx, wasi.klx
│   └── src/                # 纯 Kylix stdlib 实现
│       ├── strutil.klx, mathutil.klx, arrayutil.klx
│       ├── collections.klx, stringbuilder.klx, resulttype.klx, iter.klx
│       ├── jsonutil.klx, regex.klx, datetime.klx  # Phase 4 (v0.3.0-alpha)
│       ├── httpclient.klx, wasi.klx               # Phase 5 (v0.3.0-alpha)
├── token/              # token 定义
├── lexer/              # 词法分析
├── ast/                # AST 节点
├── parser/             # Pratt parser (按职责拆分)
│   ├── parser.go           # 核心
│   ├── parser_decl.go      # 声明
│   ├── parser_stmt.go      # 语句
│   └── parser_expr.go      # 表达式
├── generator/          # Go 代码生成器
│   ├── generator.go        # 核心 + pre-scan
│   ├── generator_types.go  # 类/接口/泛型
│   ├── generator_stmt.go   # 语句
│   └── generator_expr.go   # 表达式
├── src/                # 自举编译器源码 (.klx)
│   ├── ...                 # token/error/ast/lexer/parser/generator/llvmgen/main
│   └── stdlib_ir.klx       # 烘焙 stdlib IR 数据 (v0.6.9, 自动生成勿手改)
├── examples/           # 示例程序
│   ├── complete-tutorial/  # 56 个渐进式教程示例
│   ├── wasi-hello/         # WASI 示例 (Wasmtime/Node.js)
│   └── cloudflare-worker/  # Cloudflare Workers 示例
├── vscode-ext/         # VS Code 扩展
├── jetbrains-plugin/   # JetBrains 插件 (TextMate + LSP4IJ, v0.6.7)
├── scripts/            # 工具脚本 (test_bootstrap_all.sh, extract_stdlib_ir.py)
└── docs/               # 文档
```

## 编辑器集成

### VS Code
`vscode-ext/` 目录包含完整的 VS Code 扩展:
- 语法高亮
- 语言配置 (括号、注释、折叠)
- LSP 客户端集成

```bash
cd vscode-ext
npm install
# 在 VS Code 按 F5 启动扩展
```

### JetBrains IDE (IntelliJ / GoLand, v0.6.7)
`jetbrains-plugin/` 目录包含完整的 Gradle Kotlin 插件（IC 2024.3+）:
- TextMate 语法高亮（`.klx` 文件）
- LSP4IJ 桥接 `kylix lsp` — 补全、跳转定义、重命名、格式化、错误高亮
- 25 个 Live Templates（prog/func/class/controller/...）
- Kylix Run 配置

```bash
cd jetbrains-plugin
./gradlew buildPlugin
# 在 build/distributions/ 产出 zip,经 Settings → Plugins → Install Plugin from Disk 安装
```
完整手册见 `jetbrains-plugin/README.md`。

### 其他编辑器
Kylix LSP 支持任何带 LSP 客户端的编辑器:
```json
{
  "command": ["kylix", "lsp"],
  "filetypes": ["kylix"]
}
```

## 文档

- [小白上手教程](docs/TUTORIAL_FOR_BEGINNERS_CN.md) - 零基础到能上手,由浅入深
- [快速开始](docs/GETTING_STARTED.md) - 环境准备与第一步
- [IDE 用户手册](docs/KYLIX_IDE_USER_MANUAL.md) - 完整的 CLI 与编辑器指南
- [开发者指南](docs/KYLIX_DEV_GUIDE.md) - 架构、内部机制、贡献指南
- [工具说明](docs/KYLIX_TOOLS_EXPLAINED.md) - 适合新手的工具说明
- [KylixAdmin 开发指南（小白版）](docs/ADMIN_DEV_GUIDE_CN.md) - 从零跑通后台管理平台，加出自己的业务表
- [KylixAdmin 部署指南](docs/ADMIN_DEPLOY.md) - 单二进制上线、sqlite/postgres、systemd/Docker
- [Web 框架指南](docs/WEB_FRAMEWORK.md) - Web 服务器与 REST API 开发
- [ORM 指南](docs/ORM_GUIDE.md) - 数据库 ORM 与查询构造器
- [模板引擎指南](docs/TEMPLATE_GUIDE.md) - HTML 模板渲染
- [LLVM 后端](docs/llvm-backend.md) - 原生后端内部机制
- [自举开发指南](docs/SELFHOSTING_DEV_GUIDE.md) - bootstrap 编译器工作原理
- [用 Kylix 做 Android 和 iOS（零基础教程）](docs/MOBILE_TUTORIAL_CN.md) - 背单词：`kylix mobile doctor / check / serve / build`，含真实输出和排错；登录和 Notes 在进阶里指向多端指南
- [kylix mobile 命令](docs/MOBILE_COMMANDS.md) - doctor / check / serve / build（v0.16.0 引入）
- [移动端开发体验](docs/MOBILE_DX.md) - v0.16.0 验收记录
- [多端示例应用](docs/MOBILE_APPS.md) - Android / iOS 壳、共享 Kylix 核心、本机验收命令
- [WASI / wasm32](docs/WASI.md) - LLVM `wasm32-unknown-wasi` 纯逻辑目标与 Go wasip1 导入表

## 路线图

v0.17.0-dev 开发中，最新发布版为 v0.16.0。`kylix mobile doctor / check / serve / build` 驱动背单词示例 `apps/vocab`；设了 `ANDROID_NDK_HOME` 就不会改用 `ANDROID_NDK_ROOT`。零基础步骤在 [MOBILE_TUTORIAL_CN.md](docs/MOBILE_TUTORIAL_CN.md)。Android / iOS 示例壳仍共用 `apps/shared/mobilecore.klx`，对接 KylixAdmin 的 JSON 路由（[多端指南](docs/MOBILE_APPS.md)）。CI 检查 Android `.so`、iOS `.a`、vocab 的 mobile 命令，以及 LLVM `wasm32-unknown-wasi`（`--target wasi/wasm32`，[WASI 指南](docs/WASI.md)）。AES/PBKDF2 与 httpclient 在 android/ios 上仍不可用。模拟器与真机点击仍是手工步骤。下一站：**1.0.0**。完整路线图见 [ROADMAP.md](ROADMAP.md)。

## 跨平台编译

Kylix 编译为 Go 源码,然后利用 Go 内置的交叉编译产生原生二进制 — 无虚拟机,目标机器无需安装运行时。

### 工作原理

```
你的 .klx 文件
    ↓  kylix build  (Pascal → Go 转译)
生成的 .go 文件
    ↓  go build     (Go → 原生二进制)
原生可执行文件
```

### 不同平台构建

```bash
# Linux (Intel/AMD)
kylix build --target=linux/amd64 main.klx

# Windows (Intel/AMD)
kylix build --target=windows/amd64 main.klx

# macOS Apple Silicon (M1/M2/M3)
kylix build --target=darwin/arm64 main.klx

# macOS Intel
kylix build --target=darwin/amd64 main.klx

# Linux ARM (树莓派、ARM 云)
kylix build --target=linux/arm64 main.klx

# WebAssembly (浏览器/Node.js)
kylix build --wasm main.klx           # 标准 Go (~3 MB)
kylix build --wasm --tinygo main.klx  # TinyGo (~30 KB)
```

所有交叉编译都在本地完成 — 无需远程构建服务器。

最终二进制无外部依赖,终端用户无需安装 Go 或 Kylix 即可运行。

### 支持的目标

| 系统 | 架构 | `--target` 值 |
|----|-------------|-----------------|
| Linux | x86-64 | `linux/amd64` |
| Linux | ARM64 | `linux/arm64` |
| Windows | x86-64 | `windows/amd64` |
| macOS | x86-64 | `darwin/amd64` |
| macOS | Apple Silicon | `darwin/arm64` |
| WebAssembly | wasm | `--wasm` (含可选 `--tinygo`) |
| WASI | wasip1/wasm | `--wasi` (含可选 `--tinygo`) |
| WASI（LLVM） | wasm32 | `wasi/wasm32`（`--backend=llvm`；别名 `wasm`、`wasm32`、`wasi`） |
| Android | ARM64（API 30） | `android/arm64` |
| Android | x86-64 | `android/amd64`（别名 `android/x86_64`） |
| iOS | ARM64（iOS 16） | `ios/arm64` |
| iOS 模拟器 | ARM64 | `ios/simulator-arm64` |

Android 与 iOS 四行是 LLVM triple（`--backend=llvm`，见 `pkg/llvmgen/compile.go` 的 `tripleFor`）：`aarch64-linux-android30`、`x86_64-linux-android30`、`arm64-apple-ios16.0.0`、`arm64-apple-ios16.0.0-simulator`。链接 Android 需要 NDK（`FindAndroidNdk`，`ANDROID_NDK_HOME` / `ANDROID_NDK_ROOT`）。链接 iOS 需要 macOS 主机上的 Xcode（`xcrun`）。Go 后端把 `--target os/arch` 传给 `GOOS`/`GOARCH`；`simulator-arm64` 不是 Go 的架构名。LLVM 的 WASI 行是 `wasm32-unknown-wasi`，不导入 DOM；`--wasm` 仍是 `GOOS=js`。详见 [docs/EXPORT_C_ABI.md](docs/EXPORT_C_ABI.md)、[docs/WASI.md](docs/WASI.md)。

### LLVM 原生后端 (v0.3.0-alpha → v0.9.0)

Kylix 现在有实验性 LLVM 后端，直接从 AST 生成原生二进制，绕过 Go 工具链。

```bash
# 通过 LLVM 编译（需安装 llc + clang）
kylix build --backend=llvm main.klx

# 启用 LLVM 优化（-O0 / -O1 / -O2 / -O3）
kylix build --backend=llvm --llvm-opt=2 main.klx
```

管道：AST → LLVM IR (`.ll`) → 目标文件 (`.o`) → 原生二进制（via `llc` + `clang`）。Go 后端仍为默认。

**Milestone 1 + Phase 1 (v0.3.1) 支持：**
- 所有标量类型、算术/比较/逻辑运算、控制流、函数
- 类（vtable 虚函数分发）
- **静态数组**（`array[1..N] of T` → `alloca [N x T]`）
- **动态数组**（`array of T` → `{ ptr, i64, i64 }` slice 结构体）
- Pascal 1-based 索引自动转换为 LLVM 0-based
- 通过 `--llvm-opt=N` 启用 LLVM 优化 Pass（`llc -O=N`）

```pascal
program Arrays;
var
  fixed: array[1..5] of Integer;
  dyn: array of Integer;
  i: Integer;
begin
  for i := 1 to 5 do fixed[i] := i * i;
  WriteLn(fixed[3]);  // 9
end.
```

自 Milestone 2 起,LLVM 后端还覆盖了接口（fat pointer）、泛型类单态化、异常、lambda/闭包、Variant、DWARF 调试信息与 KylixBoot 注解自动装配 —— 详见 `docs/` 下的 LLVM 后端文档。

### LLVM stdlib（真实 IR 实现，v0.4.2 → v0.9.0）

LLVM 后端现在可以**无需 Go** 编译 stdlib 密集型程序。已有真实 IR 实现的模块：

- **db** — DbOpen / DbOpenSQLite / DbClose / DbExec / DbQueryScalar / **DbQueryRows**（`array of Variant`，每行一个 map，用 `row['col']` 取列值）
- **websocket**（v0.6.4）— 完整 RFC 6455 客户端+服务端：WsDial / WsAccept / WsSend / WsRecv / WsClose（文本帧、ping/pong 自动应答）
- **jwt**（v0.6.3）— HS256 JwtSign / JwtVerify（与 Go 后端逐字节一致）
- httpclient、sysutil、datetime、jsonutil、crypto、encoding、cache、boot、regex、net（TCP）

```pascal
// db.DbQueryRows — 每行是一个 map（列名 → 值）
var rows := DbQueryRows(db, 'SELECT name, age FROM users');
var row  := rows[0];
WriteLn(row['name']);   // variant-map 索引（v0.6.4）
```

```pascal
// websocket — RFC 6455 客户端（连接外部 echo 服务器）
var ws := WsDial('127.0.0.1:8080', '/echo');
WsSend(ws, 'hello');
WriteLn(WsRecv(ws));    // 服务端回显
WsClose(ws);
```

---

## 更新日志

最近版本（完整历史见 [CHANGELOG.md](CHANGELOG.md)）：

| 版本 | 亮点 |
|------|------|
| v0.16.0 | `kylix mobile` doctor/check/serve/build（`apps/vocab`）；指错的 `ANDROID_NDK_HOME` 不回落到 `ANDROID_NDK_ROOT`；非 macOS 的 iOS 目标在写出 `.a` 之前失败；CI 覆盖 vocab 的 doctor/check、两种 Android ABI，以及 vocab 模拟器 `.a`；零基础教程按这些命令重写 |
| v0.15.0 | Android/iOS 示例壳（共用 `mobilecore.klx`、多设备 JWT refresh、EncryptedSharedPreferences/Keychain）、Android `.so` 与 iOS `.a` 的 CI 产物门、LLVM `wasm32-unknown-wasi`（`--target wasi/wasm32`）、stdlib android/ios 平台分支（可移植 SHA-256/MD5、分端 sqlite；不链 libcurl/OpenSSL/libpq） |
| v0.14.0 | 编译器多端能力：`[Export]` / `[Export('c_symbol')]` 双端 C ABI、`kylix_free`、LLVM `--shared`（`.so`/`.dylib`/`.dll` 与 `.o`/`.a`）、Android/iOS triple（`android/arm64`、`android/amd64`、`ios/arm64`、`ios/simulator-arm64`） |
| v0.13.0 | KylixAdmin H5：可安装 PWA（manifest、service worker、192/512 图标、`≤900px` 卡片化）+ 登录限流（20 次失败/15 分钟/IP → 429） |
| v0.9.0 | 1.0.0-rc 打磨：KylixBoot 补齐（Session/CSRF/上传/Download/分页/layout）、bootstrap boot server（example60 E2E）、stdlib IR 重烘链路、CI 三平台全绿 + 性能门禁 + API 稳定性冻结 |
| v0.12.0 | KylixAdmin P5：纯 Kylix SQL 方言层 + **LLVM 端 libpq 后端**（同一份源码跑 sqlite/postgres，四形态逐字一致 E2E）、`[Entity]` 驱动建表与增量迁移、`[Embed]` 文件烘焙实现单二进制自包含 |
| v0.11.0 | KylixAdmin P3+P4：`[Entity]` 元数据驱动的通用 CRUD 引擎（编译器两端发射 `entitymeta` 模块）、仪表盘（零依赖 SVG 图）、个人中心、自研 UI 设计系统（三态主题）；双端 E2E 22 场景 |
| v0.10.0 | KylixAdmin P0+P2：LLVM 后端 Boehm GC（`--gc=boehm`，issue #1）+ 后台认证与 RBAC（PBKDF2/session/锁定/RBAC/审计，15 路由，双端 E2E 入 CI） |
| v0.8.0 | 自举 stdlib：纯 Kylix stringutil（三端单源）、per-request arena、htab magic 校验加固 |
| v0.7.2 | CI 全绿 + selfrepro 改走真实 --emit-llvm IR 链 + LLVM 类方法多返回 + Boot* 单一来源表 |
| v0.7.1 | Windows 一等公民：纯 Kylix regex 引擎、Winsock 网络、--target windows 交叉链接（llvm-mingw） |
| v0.7.0 | web 页面开发 + web 框架：error 类型、纯 Kylix 模板引擎、页面渲染 API、Redirect/错误页、example60 server E2E；教程 54/54 双后端 |
| v0.6.9 | bootstrap 无 Go 闭环：stdlib IR 烘焙、gen2 原生编译器、IR 不动点（gen1≡gen2≡gen3）、教程 sweep 51/51 |
| v0.6.8 | boot server 补强（POST body / req.JSON / JWT 真校验）+ stdlib 补全 + JetBrains 完善 |
| v0.6.7 | JetBrains 插件（TextMate + LSP4IJ + Live Templates）+ 安装手册 —— ROADMAP #9 完成 |
| v0.6.6 | boot HTTP server（真 HTTP/1.1,无 Go 可用）+ stdlib：JWT claims、cache TTL、HttpGetJSON、UrlEncode |
| v0.6.5 | WS 自回环 + 手写 SHA-1 + LLVM -O0 编译提速 30× |
| v0.6.4 | DbQueryRows（Variant map 行）+ 完整 websocket（RFC 6455） |
| v0.6.3 | jwt 双端真实现 + 捆绑 LLVM 分发 |
| v0.6.2 | 跨平台：target triple、Linux 51/51、kylix doctor、test/bench --backend=llvm |
| v0.6.1 | KylixRT：kylix run 无 Go 工具链（auto 探测后端） |
| v0.6.0 | 性能 benchmark + LLVM -O2 验证（575ms vs 11.5s） |

## 贡献

欢迎贡献!请随时提交 issue 和 pull request。

## 许可证

MIT License
