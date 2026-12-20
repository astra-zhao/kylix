# Kylix Development Roadmap

> 最后更新: 2026-12-20<br>
> 当前版本: [v0.19.0](docs/v0.19.0.md) 正式版<br>
> 官网: [kylix.top](https://kylix.top)  
> 目标: Kylix 成为生产级、多后端、全栈 Pascal 语言

**✅ v0.16.0 已发布（2026-10-11）！** 移动端开发体验：`kylix mobile doctor / check / serve / build android amd64|arm64 / build ios simulator|device`。`apps/vocab` 的脚本改调这些子命令。指错的 `ANDROID_NDK_HOME` 不再落到有效的 `ANDROID_NDK_ROOT`。非 macOS 的 iOS 目标在写出 `.a` 之前失败，并写明需要 macOS、完整 Xcode、`xcodegen`。CI 的 `mobile-android` 跑 doctor、check、两种 ABI 和 iOS 拒绝；`mobile-ios` 多编一份 vocab 模拟器 `.a`；`llvm-windows` 检查 WSL 提示。零基础教程 [docs/MOBILE_TUTORIAL_CN.md](docs/MOBILE_TUTORIAL_CN.md)，命令说明 [docs/MOBILE_COMMANDS.md](docs/MOBILE_COMMANDS.md)，验收记录 [docs/MOBILE_DX.md](docs/MOBILE_DX.md)。AES/PBKDF2、httpclient、libpq 在移动端仍拒绝。模拟器点击仍是手工步骤。

**✅ v0.15.0 已发布（2026-10-09）！** 多端示例应用：`apps/shared/mobilecore.klx`（校验 + JSON 协议，无 HTTP）编进 KylixAdmin，并由 `[Export]` 供 `apps/android/`（Kotlin + JNI + OkHttp）与 `apps/ios/`（SwiftUI + Swift Package + URLSession）调用。`POST /api/login` 发 24 小时 access token 和 30 天 refresh token；`api_refresh` 每个 `jti` 一行（每用户最多 8），`POST /api/refresh` 与 `POST /api/logout` 只撤销提交的那一张。壳把会话放进 EncryptedSharedPreferences / Keychain。CI 在 Linux 上检查 Android ELF `.so`，在 macOS 上检查 iOS `.a` 符号并做 SDK 链接冒烟，并链 `examples/mobile-stdlib` 的可移植 stdlib 探针。LLVM `wasm32-unknown-wasi`（`--target wasi/wasm32`）与 stdlib 的 android/ios 平台分支一并落地。指南 [docs/MOBILE_APPS.md](docs/MOBILE_APPS.md)、[docs/WASI.md](docs/WASI.md)、[docs/MULTIPLATFORM.md](docs/MULTIPLATFORM.md)。AES/PBKDF2、httpclient、libpq 在移动端仍拒绝。真机登录步骤在指南里，CI 不装机、不启动模拟器。

**✅ v0.14.0 已发布（2026-10-07）！** 编译器多端能力：`[Export]` / `[Export('c_symbol')]` 双端 C ABI、`kylix_free`、LLVM `--shared`（`.so`/`.dylib`/`.dll`，以及 `.o`/`.a`）、triple `android/arm64`、`android/amd64`、`ios/arm64`、`ios/simulator-arm64`，`FindAndroidNdk()` 与 macOS 上的 Xcode 链接。指南 [docs/EXPORT_C_ABI.md](docs/EXPORT_C_ABI.md)。

**✅ v0.7.0 已发布！** web 页面开发 + web 框架：(1) **P0 `error` 类型语言特性**——`(T, error)` 多返回 + 裸 error + `ErrorStr`，host/LLVM/bootstrap 三端；(2) **P1 纯 Kylix 模板引擎**——`stdlib/template_engine.klx`（Mustache 风格 `{{}}`，12 过滤器 + each/if），三端同源可用；(3) **P2 页面渲染 API**——`res.HTML`/`req.Form`/`req.Cookie`/`static/` 静态资源，Go 与 LLVM 双端同步；(4) **P3 页面框架完善**——`res.Redirect`（302）+ 自定义 404/500 错误页 + 模板上下文（`AddVariant`/`SetContext`）；(5) **P5 教程接入**——example60 真实 BootRun server E2E（launch + curl + kill），Go/LLVM 54/54。**v0.6.9 bootstrap 无 Go 闭环与 IR 不动点保持**。**(6) P6 GitHub Release 工作流打通（2026-09-08 补录）**——tag 触发 CI 全绿 + Release 自动创建（5 平台二进制 + 双平台 bootstrap tarball + llvm-mingw 工具链）；顺带破案修复两个 Linux 潜伏 bug：ELF 零尺寸 vtable 同址致 `is` 恒真（commit 441b103）+ 自举 IR 硬编码 arm64 triple 致 Linux llc 产 Mach-O（commit fbb6509）。**下一步 → v0.7.1 net Winsock / regex pcre2（Windows 真机）**。详见 [CHANGELOG.md](CHANGELOG.md)。

**✅ v0.9.0 规划项全部完成，已于 2026-09-18 发布！** 1.0.0-rc 打磨：(1) **KylixBoot 框架补齐**——Session + CSRF、multipart 文件上传、`TResponse.Download/FileBytes/CSV`、分页、模板 layout/partials（三端同源）；(2) **bootstrap 端 boot server 实施**——example60 E2E 解除 SKIP（56 PASS + 1 SKIP），IR 不动点保持（gen1 ≡ gen2，26.7 万行逐字节）；(3) **stdlib IR 重烘链路闭环**——cover.klx/cover_boot.klx 入库 + verify 门 + 139→179 签名；(4) **CI 三平台 10 job 全绿**（2026-08-13 起首次，run 35241229836——破案 ci.yml YAML 语法错误 / llvm-mingw 无 llc → clang -x ir 回退 / selfrepro -lm/-no-pie）；(5) **性能回归门禁**（benchmarks/ci_gate.sh）；(6) **API 稳定性冻结承诺**（[docs/API_STABILITY.md](docs/API_STABILITY.md)）；(7) **文档与官网同步**（README 双语 + SUMMARY + html/index.html 全部更新到 v0.9.0）。**下一步 → v0.10.0 KylixAdmin 后台管理平台**。详见 [CHANGELOG.md](CHANGELOG.md)。

**✅ v0.6.9 已发布！** bootstrap 无 Go 闭环达成：(1) **stdlib IR 烘焙**——host 生成的 stdlib IR 按 13 段烘焙进 `src/stdlib_ir.klx`（免手写 15.5k 行 Go 移植），bootstrap 只做 call-site dispatch + wrapper 类方法；(2) **gen2 编译器诞生 + IR 不动点**——9 文件自举 IR（~220k 行）通过 llc 并链接出 gen2（纯原生无 Go），**gen1 ≡ gen2 ≡ gen3 逐字节一致（真正不动点）**；P4.10/P4.11 破案两大根因（for 计数器全局槽污染、`array of Boolean` 写读 stride 不一致）。**bootstrap emitter 补缺 20+ 项**（dot-name 方法/链式成员/record 类型系统/epilogue 重排/嵌套循环/alloca hoisting/构造函数 calloc 等，详见 CHANGELOG）。**教程 sweep 50/51 PASS**（bootstrap-vs-host 逐字 diff，`scripts/test_bootstrap_all.sh`；example15 lambda / example50 jwt 已于 P4.12 修复，example33 为 host 端 SKIP）。**下一步 → v0.7.0 web 框架**。详见 [CHANGELOG.md](CHANGELOG.md)。

**✅ v0.5.8 已发布！** Runtime 正确性达成 51/51（全部 go-build + 运行正确）。修复泛型类静态数组 `array[0..99] of T` 误发为 `[]T`（动态切片）→ `Items` len=0 → `self.Items[self.Count] = item` panic。改 `GenerateTypeExpression` 按 `arrType.Dynamic` 区分静态 `[Size]T` 与动态 `[]T`。example21 runtime 正确（Stack count: 3, Pop: 30/20, count: 1, Pop: World）。self-reproduction 不动点保持。详见 [CHANGELOG.md](CHANGELOG.md)。

**✅ v0.5.7 已发布！** LLVM 后端 bootstrap self-reproduction 不动点达成。main_self → main_self2 → main_self3，self_gen.go ≡ self_gen2.go（逐字节一致，真正不动点）。

**✅ v0.5.6 已发布！** LLVM 后端 bootstrap self-host 达成 51/51（100%）。自举源码 `src/*.klx`（7 文件 5250 行）经 LLVM 后端多文件构建成原生二进制 `main_self`（无 Go 依赖），编译全部 51 个教程示例产出的 Go 代码能 `go build` 成功并正确运行。本轮修复 28 个 codegen bug + 移植缺口（Exit/funcExit 出口块——v0.5.5"整数解析失败"真因、裸方法调用、strconcat 溢出、null 守卫、htb_get、record/enum 值类型、stdlib 函数派发+error 包装、KylixBoot 类型、lambda、字符串转义、多返回、泛型 TStack<Integer>、unit 段标记+forward 声明等）。关键发现：generator.klx vs generator.go 是两套代码，差异是移植缺口；LLVM addString decodeKylixString 把 `\\`→`\`——WriteEscapedGoString 须用拼接。详见 [CHANGELOG.md](CHANGELOG.md)。

**✅ v0.5.5 已发布！** LLVM 自举 parser 深层 bug 修复——record 字段值拷贝（malloc+memcpy 深拷贝，匹配 Go 值语义）。

**✅ v0.5.4 已发布！** LLVM 后端自举编译打通——自举源码经 LLVM 后端编译成原生二进制 `kylix_self_llvm`（127KB，无 Go 依赖），IR 生成成功（736KB）→ llc 通过 → 链接 → 运行 exit 0 产出 Go 代码。修复 20+ LLVM 后端缺口（类型系统、全局变量、record、外部方法、is/as RTTI、map 值类型化、builtin）。

---

## 总览

| 阶段 | 内容 | 状态 | 版本 |
|------|------|------|------|
| Phase 1-5 | 转译器 + IDE + 框架 + 语言增强 + stdlib | ✅ 完成 | v0.1.0 |
| Phase 6-9 | Bug修复 + 语言能力 + 自举 + 自举验证 | ✅ 完成 | v0.1.0–v0.1.2 |
| Phase 10-12 | v2.0 核心特性 + 工程质量 + 生产级发布 | ✅ 完成 | v0.1.3–v0.2.0 |
| **v0.2.1** | 增强类型系统 + stdlib Phase 1 | ✅ 完成 | v0.2.1 |
| **v0.2.2** | 工程质量 + stdlib Phase 2 | ✅ 完成 | v0.2.2 |
| **v0.2.3** | 开发者体验 (LSP/REPL/Debug/WASM) | ✅ 完成 | v0.2.3 |
| **v0.2.4** | 完善与生态 (i18n/推导/SetLength/包管理) | ✅ 完成 | v0.2.4 |
| **v0.2.5** | 工具链深化 (LSP/doc/bench/iter/方法修复) | ✅ 完成 | v0.2.5 |
| **v0.2.6** | 性能与优化 (并行编译/DCE/LSP基准) | ✅ 完成 | v0.2.6 |
| **v0.3.0** | LLVM 后端 + 包注册中心 + WASI | ✅ alpha | 2026-06-21 |
| **v0.3.1** | KylixBoot 框架 + 注解语法 + LLVM 数组 + 编译器修复 | ✅ 完成 | 2026-06-23 |
| **v0.3.2** | KylixBoot 注解栈（路由/DI/校验/安全/ORM）+ 诊断 | ✅ 完成 | 2026-06-26 |
| **v0.3.3** | Body Binding + JWT + OpenAPI + 包管理器集成 + 类型检查器 | ✅ 完成 | 2026-06-29 |
| **v0.4.0** | LLVM M3（异常/控制流/表达式）+ stdlib Phase 7 + VS Code v1.1 | ✅ 完成 | 2026-07-01 |
| **v0.4.1** | LLVM M4 高级特性（闭包/多返回值/inherited/优化） | ✅ 完成 | 2026-07-02 |
| **v0.4.2** | LLVM stdlib Phase 1 (sysutil 模块) | ✅ 完成 | 2026-07-03 |
| **v0.4.3** | LLVM stdlib Phase 1 (datetime 模块 + Arena Allocator) | ✅ 完成 | 2026-07-03 |
| **v0.4.4** | LLVM stdlib Phase 2 (8 模块 + KylixBoot 注解支持) | ✅ 完成 | 2026-07-07 |
| **v0.4.5** | LLVM stdlib Phase 3 + 优化 pass + 增量缓存 + DWARF 调试符号 | ✅ 完成 | 2026-07-08 |
| **v0.4.6** | DWARF 逐行调试（per-instruction DILocation + DILocalVariable） | ✅ 完成 | 2026-07-10 |
| **v0.4.7** | 静态数组下界修复 + jsonutil 嵌套对象解析 | ✅ 完成 | 2026-07-10 |
| **v0.4.8** | 泛型类方法 codegen + 类字段数组 GEP + DIBasicType 多类型 | ✅ 完成 | 2026-07-14 |
| **v0.4.9** | DWARF Phase 2（类方法/lambda DISubprogram + DILexicalBlock）+ jsonutil 嵌套数组 | ✅ 完成 | 2026-07-15 |
| **v0.5.0** | Variant 运行时（标量 + `array of Variant` + JsonGetArray 类型标签化） | ✅ 完成 | 2026-07-17 |
| **v0.5.1** | 完成 Variant 运行时（map[String]Variant 真实化 + Variant 算术） | ✅ 完成 | 2026-07-17 |
| **v0.5.2** | 自举编译器构建打通（多态基类 opt-in interface codegen + Args builtin；`src/*.klx` → 可运行 `kylix_self`，208→0 错误） | ✅ 完成 | 2026-07-18 |
| **v0.5.3** | 自举编译器 round-trip 打通 + 自繁殖（条件导入 + 字符串转义；`kylix_self2` 编译 hello 输出 `Hello, World!`，`kylix_self3` 自繁殖正确） | ✅ 完成 | 2026-07-19 |
| **v0.5.4** | LLVM 后端自举编译打通（类层次 RTTI + 全局变量 + record + 外部方法 + 20+ 运行时修复；`src/*.klx` → 原生二进制 127KB，运行产出 Go 代码） | ✅ 完成 | 2026-07-22 |
| **v0.5.5** | LLVM 自举 parser 深层 bug 修复（分配大小 + 返回类型 + record 返回槽；`WriteLn('Hello')`→完整参数 + `WriteLn(42)`→整数正确） | ✅ 完成 | 2026-07-22 |
| **v0.5.6** | LLVM 后端 bootstrap self-host 51/51（28 codegen bug + 移植缺口修复） | ✅ 完成 | 2026-07-28 |
| **v0.5.7** | LLVM 后端 bootstrap self-reproduction 不动点（main_self→main_self2→main_self3，self_gen.go≡self_gen2.go） | ✅ 完成 | 2026-07-29 |
| **v0.5.8** | Runtime 正确性（example21 泛型静态数组 array[0..N] of T → [N]T 修复；51/51 runtime 正确） | ✅ 完成 | 2026-07-30 |
| **v0.5.9** | 多态 gate + KylixBoot 注解自动装配（#2 validation ✓ + #3 多态 gate ✓ + #4 KylixBoot autowire ✓ + #5 ORM ✓） | ✅ 完成 | 2026-08-08 |
| **v0.6.0** | 性能 benchmark（#7）+ LLVM -O2 验证（#8）+ var 参数 host 支持 | ✅ 完成 | 2026-08-10 |
| **v0.6.1** | KylixRT 核心（`kylix run` auto 后端 + LLVM boot 自动装配 + 51 教程 LLVM 51/51） | ✅ 完成 | 2026-08-10 |
| **v0.6.2** | 跨平台（target triple + Linux 51/51 + kylix doctor + test/bench --backend=llvm） | ✅ 完成 | 2026-08-11 |
| **v0.6.3** | jwt 双端真实现 + 分发 B 捆绑 LLVM + Variant 传参 segfault 修复 | ✅ 完成 | 2026-08-16 |
| **v0.6.4** | DbQueryRows（Variant map 行）+ websocket 完整 5 函数（RFC 6455） | ✅ 完成 | 2026-08-18 |
| **v0.6.5** | WS 自回环 + 手写 SHA-1 修复 + KylixRT 完善 + 性能 30× | ✅ 完成 | 2026-08-20 |
| **v0.6.6** | boot HTTP server（路由表 + BootRun 真体）+ stdlib 补全 5 项 | ✅ 完成 | 2026-08-21 |
| **v0.6.7** | #9 JetBrains 插件（TextMate + LSP4IJ + Live Templates）+ 安装使用手册 | ✅ 完成 | 2026-08-22 |
| **v0.6.8** | boot server 补强（POST body/req.JSON/JWT 真校验）+ stdlib 补全 + 插件完善 | ✅ 完成 | 2026-08-23 |
| **v0.6.9** | bootstrap 无 Go 闭环（stdlib IR 烘焙 + gen2 编译器 + IR 不动点 + 教程 sweep 50/51） | ✅ 完成 | 2026-09-04 |
| **v0.7.0** | web 页面开发 + web 框架（error 类型 + 纯 Kylix 模板引擎 + 页面渲染 API + Redirect/错误页 + example60 server E2E）+ GitHub Release 工作流 | ✅ 完成 | 2026-09-06 |
| **v0.7.1** | Windows 一等公民：net Winsock 真实现 + regex 引擎（纯 Kylix 多文件同源）+ --target windows 交叉链接 + CI llvm-windows job | ✅ 完成 | 2026-09-10 |
| **v0.7.2** | CI 全绿 + 稳定性还债（selfrepro --emit-llvm 链 + 类方法多返回 + Boot* 单源表） | ✅ 完成 | 2026-09-10 |
| **v0.8.0** | 自举 stdlib（stringutil 三端同源 + arena 推广 + htab magic 校验） | ✅ 完成 | 2026-09-11 |
| **v0.9.0** | 1.0.0-rc 打磨（KylixBoot 补齐 + bootstrap boot server + 重烘闭环 + CI 全绿 + 性能门禁 + API 冻结 + 文档官网同步） | ✅ 完成 | 2026-09-18 |
| **v0.10.0** | KylixAdmin P0+P2：Boehm GC（--gc=boehm）+ 认证 RBAC（PBKDF2/Session/锁定/审计） | ✅ 完成 | 2026-09-19 |
| **v0.11.0** | KylixAdmin P3+P4：[Entity] 元数据驱动 CRUD 引擎 + 仪表盘 + 个人中心 + UI 设计系统 | ✅ 完成 | 2026-09-21 |
| **v0.12.0** | KylixAdmin P5：sqlite/postgres 双方言抽象 + LLVM libpq + [Embed] 单二进制自包含 | ✅ 完成 | 2026-09-22 |
| **v0.13.0** | H5 移动端：可安装 PWA（manifest/sw.js）+ 登录限流（IP 维度查 login_logs） | ✅ 完成 | 2026-09-24 |
| **v0.14.0** | 编译器多端能力：C ABI [Export] + --shared 动态库/静态库 + Android/iOS triple + NDK/Xcode 探测 | ✅ 完成 | 2026-10-07 |
| **v0.15.0** | 多端示例应用 + wasm32-unknown-wasi + stdlib android/ios 平台分支 + 移动端 CI 产物门 | ✅ 完成 | 2026-10-09 |
| **v0.16.0** | 移动端开发体验：`kylix mobile` doctor/check/serve/build、NDK HOME 不回落到 ROOT、零基础教程 | ✅ 完成 | 2026-10-11 |

---

## v0.5.8 — Runtime 正确性（51/51 全部 runtime 正确）✅

**目标**：从 "go-build 过" 到 "go-build + 运行正确"，达到真正的 51/51 runtime 正确。✅ 已达成。

### #1: example21 泛型 Push panic ✅ 已修复

**根因**：`GenerateTypeExpression` 对 `TArrayType` 总是发 `[]`（动态切片），不区分静态数组（`array[0..99] of T`，有 Size）和动态数组（`array of T`）。静态数组 `Items: array[0..99] of T` 被发为 `[]T`（len=0 切片）→ `self.Items[self.Count] = item` → `index out of range [0] with length 0` panic。

**修复**：检查 `arrType.Dynamic`——true 发 `[]`，false 发 `[Size]`。1 行改动。

**验证**：example21 runtime 正确（Stack count: 3 → Pop: 30/20 → count: 1 → Pop: World）。main_self + main_self2 都正确运行。self-reproduction 不动点保持（self_gen.go ≡ self_gen2.go）。全 51 教程无回归。

### #2: validation 注解完整化 → 移至 v0.5.9

需先移植 `parseAttributeList`（SkipAttributes → 保留注解到 AST），与 v0.5.9 的 KylixBoot 注解自动装配同批做更合理。

---

## v0.5.9 — 多态 gate + KylixBoot 注解自动装配

**目标**：让真实 KylixBoot 应用（注解驱动路由/DI）在 LLVM bootstrap 下正确工作。

### #2: validation 注解完整化 ✅（2026-08-08）

`GenerateValidationMethods` 移植到 `src/generator.klx`：扫描字段 `[Required]`/`[Email]`/`[Min]`/`[Max]`/`[MinLen]`/`[MaxLen]` → 生成 `Validate() map[string]string` + `IsValid() bool`（对齐宿主 `generator_validation_annotations.go`）。example45 通过。

### #3: 多态 usesPolymorphism gate ✅（2026-08-08）

**症状**：宿主编译 `src/*.klx` → `TNode` 为 `interface`；bootstrap 编译 → `TNode` 为 `struct`（is/as 断言、异构容器、self-reproduction 不一致）。

**修复**（3 处根因）：
- `GenerateClassDecl` 补宿主 `generator_types.go:46-66` 的多态 interface 分支（基类→空 interface + return），struct 分支跳过 poly interface 父类嵌入（`generator_types.go:68`）
- `CollectClassTypes` 无条件填充 `ClassIsBaseStr`（宿主 `classIsBase` 无条件填充；klx 原先用 per-file `prog.UsesPolymorphism` 门控 → 多文件时基类声明在无 is/as 的文件里被漏掉）
- `GenerateTypeExpression`/`GenerateTypeExpressionForCast` 多态基类写 `ident.Value`（interface 名，`x.(TBase)`），不再发 `'*'+name`

**验证**：宿主与 self_bin 编译 `src/*.klx` 均产出 `type TNode interface`，`go build` 均通过；test_poly 两路径语义一致。

### #4: KylixBoot 注解自动装配 ✅（2026-08-08）

`ScanBootAnnotations` + `EmitBootAutoWiring` 移植到 `src/generator.klx`：扫描 `[Controller]`/`[Get]`/`[Post]`/`[Put]`/`[Delete]`/`[Inject]`/`[Service]`/`[Component]`/`[Body]`/`[Authenticated]`/`[Role]` → 生成 `__kylix_svc_*`/`__kylix_ctrl_*` 实例化 + `BootRegisterInstance` + DI 注入 + `Boot<METHOD>(path, handler)` 路由（security / Body 绑定 / proc 分派）。example42/43/44/46/49 与 HEAD 一致。

### #5: ORM 注解 ✅（2026-08-08）

`ScanORMAnnotations`/`GenerateORMEntityMethods`/`GenerateORMRepositoryMethods` 移植到 `src/generator.klx`：`TOrmColumn`/`TOrmEntity`/`TOrmQuery`/`TOrmRepository` 类数组收集 `[Entity]`/`[Column]`/`[PrimaryKey]`/`[Repository]`/`[Query]` → 生成 `ToRow`/`FromRow` + `FindAll`/`FindById`/`Save`/`DeleteById` + 每个 `[Query]` 方法。example47 宿主 vs bootstrap 产物方法列表完全一致，go build + 运行一致。

**顺带修复**：`GenerateValidationMethods` 触发条件改为只认 validation 注解（否则 `[Entity]`/`[Column]` 等注解类多生成空 `Validate`/`IsValid`）；`GenerateClassDecl` 跳过无 body 类方法（否则 `[Query]` 无 body 声明 stub 与 ORM 生成版重复）。

**klx 编译器限制（本批踩坑）**：`var` 输出参数转译成值传递（非 Go 指针）——`OrmQueryReturnEntity` 用 var 参数不生效，改单返回函数；`(expr as T).Field` 链式解析失败（KLX004），需中间变量。

---

## v0.6.0 — KylixRT 生产就绪

**目标**：从"能编译自己"到"能编译生产级应用"。

### #6: CI/CD 自动化
GitHub Actions：`go test` + `test_all.sh` + self-reproduction 验证（`main_self → self_gen.go → go build → main_self2 → 51 教程`）。

### #7: 性能 benchmark
大型 .klx 程序（bootstrap 自身 5250 行）测编译时间。对比 Go 后端 vs LLVM 后端（-O0/-O2）。验证增量缓存效果。

### #8: LLVM 后端 -O2 优化验证
确认 -O2 不破坏正确性（目前 self-reproduction 用默认 opt）。跑 51 教程 with `--llvm-opt=2`。

### #9: JetBrains 插件 ✅（v0.6.7）
IntelliJ IDEA / GoLand 插件（语法高亮 + LSP 集成）。VS Code 插件已有（v1.1），JetBrains 是补充。

### #10: JsonEncode 双端 parity
Go 后端的 `JsonEncode` 用 `encoding/json` → LLVM 后端用手写 IR serializer。确保两端输出逐字节一致。

---

## v0.7.1 — Windows 一等公民（net/regex 真实现 + 交叉链接 + CI）

> 目标：Windows 从"尽力而为"升级为一等公民——net/regex 在 Windows 真实可用，任意平台可交叉产出 Windows 原生 .exe，CI 覆盖 Windows 链路。

### P0 — regex 收尾 ✅（2026-09-09 完成）
- [x] **Is\* 六验证器纯手写字符类**：删 POSIX regcomp（UCRT 无 `<regex.h>`，Windows 不可用），六个 Is* 逐字节扫描 + 字符类 helper（icmp range/or 链，零 libc 调用）——同一份 IR 三平台链接，Go/LLVM 25 项 parity
- [x] **RegexMatch / RegexFind / RegexFindAll / RegexReplace / RegexSplit**：纯 Kylix 编写 `stdlib/regex_engine.klx`（~870 行，回溯 VM：显式栈 + visited memo 防 `(a*)*` 空宽循环；字符类/`* + ? {n} {n,} {n,m}`+lazy/锚点/分组/alternation；9 字节定长指令字节码）。**设计转向**：不做 stdlib_ir.klx 烘焙——引擎是普通 Kylix unit，教程/程序以多文件构建方式引用（与 template_engine.klx 同模式），三端（host Go / host LLVM / bootstrap `--emit-llvm`）免费同源，无需烘焙管线。语义对齐 Go RE2：leftmost-first 优先序 + FindAll prevMatchEnd 空匹配规则（Replace/Split 跳过空匹配，文档化偏差）
- [x] **教程/测试**：`23_regex/example61_regex_engine.klx`（33 场景）三端接入 sweep（test_all.sh / test_all_llvm.sh / test_bootstrap_all.sh 多文件特判段）；33 场景与 Go `regexp` 包（RE2）对照逐字一致；**Go 55/55 · LLVM 55/55 · bootstrap sweep 53 PASS + 2 SKIP · 不动点 gen1≡gen2 保持（227k 行）**

### P1 — net Winsock 真实现（LLVM 端）✅（2026-09-10 完成）
- [x] **wrapper 架构**：7 个公开 TCP 函数（TcpDial/TcpWrite/TcpRead/TcpClose/TcpListenerClose/TcpListen/TcpAccept）体 OS 无关化（handle 统一 i64 存 8 字节堆 cell、错误统一 i64 -1）+ 9 个 `__kylix_net_*` OS 原语 wrapper（socket/connect/bind/listen/accept/send/recv/closeh/reuse）按 targetOS 发射 unix BSD sockets / Windows Winsock2 两套 define——同一份公开函数体双端共享
- [x] **Windows Winsock2 真实现**：WSAStartup-once（MAKEWORD(2,2)=514 + 512B WSADATA 全局）+ SOCKET=UINT_PTR(i64) + closesocket + ioctlsocket 阻塞模式（FIONBIO）+ send/recv i64→i32 trunc/sext（SOCKET_ERROR 保号）+ 链接 `-lws2_32`（IR 扫描自动加）；unix 分支 `fd sext/trunc i64` 保持
- [x] **顺带修复 SO_REUSEADDR 常量不可移植潜伏 bug**：Linux SOL_SOCKET=1/SO_REUSEADDR=2，但 macOS/BSD/Windows 都是 0xffff/4——旧代码统一用 1/2 导致 macOS 上 setsockopt 静默无效（正常退出 TIME_WAIT 30s 内 rebind EADDRINUSE）；现按 targetOS 选常量
- [x] **websocket Windows 分支 typed stub**（IR 形态合法：helper 依赖 unix 签名，Windows target 下短路返回）；DNS/UDP 仍 stub（挂 TECHNICAL_DEBT）
- [x] **测试**：`stdlib_net_test.go` 重写（unix wrapper 断言 10 项 + Windows 6 项 + 跨目标一致性）；unix 双进程 echo 实测 10/10（含 TIME_WAIT 立即重绑）；Windows IR 交叉检查 `llc -mtriple=x86_64-w64-mingw32` 产合法 COFF + Winsock 符号正确未解析；16 包 + Go sweep 55/55 全绿
- [x] Windows 真机验收（WSAStartup / closesocket / 错误码）→ 由 P3 CI llvm-windows job 覆盖（windows-latest runner = 真 Windows 环境，双进程 Winsock echo 全链路）

### P2 — `--target windows` 交叉链接
- [x] **FindMingwSysroot()**（compile.go）：搜索顺序 `$KYLIX_MINGW_ROOT` → 可执行文件旁 `llvm-mingw/` → PATH 上 mingw driver（`x86_64-w64-mingw32-clang/-gcc`）的祖父目录 → `~/llvm-mingw`、`/opt/llvm-mingw`、`/usr/local/llvm-mingw`；验证 `<root>/x86_64-w64-mingw32/lib` 存在，支持解包后的版本化目录嵌套一层
- [x] **Windows 链接分支改造**：优先用 llvm-mingw 自带 clang 做链接驱动 + `--ld-path=<sysroot>/bin/ld.lld` 显式指定链接器（`-fuse-ld=lld` 按 PATH 找名字，homebrew-only 安装必挂 "invalid linker name"）+ `--target=x86_64-w64-mingw32 --sysroot=<root>/x86_64-w64-mingw32`（mingw-w64 CRT + win32 import libs 含 ws2_32 全在 sysroot；mingw 默认 console subsystem，删除 MSVC 风格 `-Wl,/subsystem:console`）；**`tripleFor` windows/amd64 从 msvc 改 mingw triple**——msvc 下 llc 发射 MSVC 栈探针 `__chkstk`（mingw 无此符号），gnu triple 发 `___chkstk_ms`（compiler-rt 提供）；sysroot 缺失给友好错误（提示 mstorsjo releases + KYLIX_MINGW_ROOT）。**坑：`exec.Command` 必须在全部 `-l` 库 append 之后再构建**——windows 分支提前建 cmd 会持有旧参数切片，库全部丢失
- [x] **unix 库门控**：`-lcrypto`/`-lsqlite3`/`-lcurl` 加 `targetOS != "windows"` 门控（crypto/db/http 的 Windows 实现是已知缺口，记 TECHNICAL_DEBT）；ws2_32 已有 IR 扫描门控
- [x] **端到端验证**：llvm-mingw macos-universal 下载解包 → `KYLIX_MINGW_ROOT=... kylix build --backend=llvm --target=windows/amd64` 交叉出 .exe（`file` 验 PE32+ console）→ 纯计算 + net（Winsock）程序均编译通过（macOS 上注意 `xattr -dr com.apple.quarantine <llvm-mingw目录>`——隔离属性 + 无签名会被 Gatekeeper SIGKILL）
- [x] Release 资产补 .exe 交叉产物冒烟（release.yml `cross-exe-smoke` job：ubuntu hosted llvm-mingw-ucrt-ubuntu-22.04 + `--target=windows/amd64` 交叉 hello.klx → `file` 断言 PE32+ console x86-64；独立 job 不阻塞 release 发布，红即 P2 链路坏）

### P3 — CI llvm-windows job
- [x] **llvm-windows job 升级为真跑**（ci.yml，windows-latest runner = 真 Windows 环境）：解压 mstorsjo llvm-mingw ucrt-x86_64 zip（`Invoke-WebRequest` + `Expand-Archive`，固定版本 20260826）→ bin 入 PATH + `KYLIX_MINGW_ROOT` env → `kylix doctor`（advisory）→ 4 个代表教程编译运行（hello/if_else/类方法/stdlib）→ **example61 regex 引擎**（多文件纯 Kylix unit，断言 0 个 `^F ` + 输出含 done）→ **net 双进程 Winsock echo**（listener+dialer 两 .klx CI 内联，WSAStartup/listen/accept/dial/write/read 全链路真机验收）
- [x] **v6.2 教训规避**：choco/winget/官方 exe 装不上 LLVM 的问题用 portable zip 绕开（llvm-mingw 自带 clang/llc/opt/ld.lld，兼做 IR 工具链和链接 sysroot，`FindLLVM` PATH 命中）；CI 程序（双进程 echo + example61 构建）已在 macOS 本地用同一份源码预验证

### P4 — 工程债快赢（搭车）
- [x] **增量缓存指纹加入编译器二进制自哈希**（pkg/compiler/cache.go）：`codegenHash()` 对运行中的 kylix 可执行文件做 SHA-256（进程内缓存），写入 `CacheEntry.CodegenHash` 并在 Load 时比对——编译器一重编（emitter/parser/typecheck 任何改动）全部缓存条目自动失效，不再需要手动清 `.kylix-cache`；`CacheVersion` 常量保留作结构性格式变更的硬重置；exe 读取失败时降级为旧 mtime+size 行为
- [x] **"三处名单"一致性单测**（generator/stdlib_boot_names_test.go，解析源文本而非反射未导出 map）：(1) `TestBootNameLists_Converged`——host Go `generator_stdlib.go` 的 boot strToSet 与 LLVM `pkg/llvmgen/stdlib.go` 的 boot map 必须集合相等（对称差即 v0.7.0 `undefined: BootNotFoundPage` bug 类），漂移时报缺名字 + 提示双端都要加；(2) `TestBootNames_Dispatchable`——LLVM 名单里每个 Boot* 必须在 `emitBootCall` 有 case 或 `bootStubReturnTypes` 有条目（否则默认按 i64 误类型）

### 验证门槛
16 包全绿 · Go+LLVM 教程 55/55 · bootstrap sweep 53 PASS + 2 SKIP · IR 不动点 gen1≡gen2 保持 · CI llvm-windows job 绿 · Windows 真机 net/regex 冒烟通过

---

## 后续版本规划（v0.7.2 → 1.0.0）

### v0.7.2 — CI 全绿 + 稳定性还债
- [x] **CI fixpoint job 修复**（09-04 起红）：✅ 改走 `--emit-llvm` IR 链（gen1 ≡ gen2 逐字节真验证，~227k 行；LLVM 19 apt.llvm.org——发行版 18 错译 bootstrap IR）；Go 自繁殖路径随 bootstrap main.klx 退役
- [x] CI Lint job 修复（早于 v0.7.0 存在）：13 文件 gofmt 格式化归零
- [x] Linux Go codegen 垃圾输出：随路径退役处置——bootstrap `src/main.klx` 非 `--emit-llvm` 调用显式报错（`Go-codegen path is retired`），release.yml 诊断步骤改验证报错行为
- [x] LLVM 端类方法多返回支持：vtable 槽聚合返回 `%__ret_<Class>_<Method>`（预扫描注册 + MethodInfo.MultiRetTypes + emitTupleBuild/destructure 打通）——`(q, r) := obj.M()` 与 `var q, r := obj.M()` 两形式与 host 输出一致；模板引擎 RenderString/ErrorMsg 绕行模式可退役
- [x] boot/stdlib "三处名单"单一来源化：`internal/bootapi.BootFunctions` 单源表，Go host + LLVM 两端 import；顺带修复 LLVM jwt 名单缺 BootRegisterJwtAuth 漂移残留；dispatch 侧由 TestBootNames_Dispatchable 守护

### v0.8.0 — 自举 stdlib（真自包含）✅（2026-09-11）
- [x] 纯 Kylix stdlib 扩展：`stdlib/stringutil.klx`（20 函数，多文件构建三端同源，regex_engine 模式）+ example62 教程三端逐字 parity + 顺带修 host LLVM `var x := <数组返回函数>` 元素推断 bug
- [x] 内存管理：per-request arena 推广（TResponse handle 纳入，消 malloc 泄漏）；htab 入口 magic 校验（24B 布局 + 7 入口 `__kylix_htab_check` + exit 217，host/bootstrap/烘焙数据三处同步）
- [x] LLVM boot server：多 cookie 槽（Set-Cookie 行增长缓冲）+ 自定义头/cookie realloc（`emitBootAppendToSlot`，1024 上限解除）
- [x] bootstrap 端 boot server 评估：结论记 TECHNICAL_DEBT.md（~800 行固定 define 可烘焙 + 注解装配 emitter 移植 ~600 行 Kylix；归 v0.9.0 实施）

### v0.9.0 — 1.0.0-rc 打磨
- [x] bootstrap 端 boot server 实施 ✅（v0.9.0 P2：提取器 boot 段 + src/llvmgen.klx 注解装配 17 方法 + TResponse fluent 6 方法 + cover_boot.klx 重烘 179 签名）→ example60 sweep SKIP 解除（56 PASS + 1 SKIP）+ IR 不动点保持（gen1 ≡ gen2，267,261 行）
- [x] 重烘链路修复 ✅（v0.9.0 P2：cover.klx / cover_boot.klx 入库 + rebake 脚本含 verify 门 + 重烘 139→179 签名；剩余小尾巴——cover 机械生成 + 段表自动生成——记 TECHNICAL_DEBT 低风险顺带处理）
- [x] **KylixBoot 框架补齐（[ADMIN_PLATFORM.md](docs/ADMIN_PLATFORM.md) P1 硬前置 + 对齐 Spring Boot 欠账）✅**（v0.9.0 P1.6+P1.7：模板 layout/partials 三端同源 + 服务端 Session + CSRF + multipart 文件上传 + 分页 BootPagerHTML + Response.Download/FileBytes/CSV——均 LLVM 端 E2E 与 Go 行为一致；bootstrap 端 boot server 随 P2 落地，功能债记 TECHNICAL_DEBT）
- [x] 三平台 CI 稳定全绿 ✅（v0.9.0：10 job 全绿——Test/Lint/selfrepro fixpoint/perf-gate + linux amd64+arm64 / darwin arm64 / windows 原生（llvm-mingw）教程+ex61+Winsock 真机；2026-08-13 起首次全绿，破案 ci.yml YAML 语法错误（v0.7.2 起全 workflow 0s 失败）+ llvm-mingw Windows zip 无 llc（clang -x ir 回退）+ selfrepro -lm/-no-pie）
- [x] 性能回归基线 ✅（v0.9.0：benchmarks/ci_gate.sh 四场景宽松天花板门禁 + ci.yml perf-gate job，首跑 PASS）
- [x] API 稳定性审查 ✅（v0.9.0：[docs/API_STABILITY.md](docs/API_STABILITY.md)——冻结承诺分级（Stable/Experimental/Internal）+ CLI/stdlib 声明面/语言语法三张冻结清单 + 不冻结范围 + 弃用流程（标记→保留一个大版本→major 移除）+ release 前 checklist）
- [x] 文档与官网同步 ✅（v0.9.0：README.md + README_CN.md + SUMMARY.md 三份主文档全面同步到 v0.9.0——badge/🚀 高亮列表（补 v0.7.1–v0.9.0 四条）/教程计数 56/56 + bootstrap sweep 56 PASS + 1 SKIP/Current status 行/版本历史表（补 4 行）/目录树 56/测试状态表/后续规划改指 v0.10+ KylixAdmin；顺手修正 v0.6.9 历史条目的 sweep 数字（52→51/51，P4.12 终态）；官网 html/index.html 同步（页面就在仓库内：title/og/badge/JSON-LD version、stats 54→56、WHATS NEW 区块改写为 v0.9.0 四卡片、教程/路线/CTA/页脚文案与数字、sitemap lastmod））

### v0.10.0 — KylixAdmin P2+P3 前半（[ADMIN_PLATFORM.md](docs/ADMIN_PLATFORM.md)）
- [x] **LLVM 后端 Boehm GC（issue #1，硬前置）✅（2026-09-18，run 35350407964 全绿）**：CLI `--gc=boehm`——用户数据分配点（类构造/record/字符串/动态数组/Variant box/闭包/map）→ `GC_malloc`/`GC_malloc_atomic` + `-lgc` 链接；**内部临时 buffer（boot_pages/jsonutil 解析等有配对 free 的）保留 malloc/free 不变**——长跑 server 自动回收语义与 Go 后端对齐；KylixAdmin 常驻场景内存安全
  - [x] 教程示例 `example64_gc`（`26_memory` 章节：循环分配大量对象/字符串/数组后丢弃 → 回收 → 输出稳定校验值；三端 sweep 接入——Go 后端天然 GC 走默认编译、LLVM 端 `--gc=boehm` 编译运行、bootstrap 链路）
  - [x] CI 验证：linux/darwin job 装 libgc（apt/brew）+ example64 `--gc=boehm` E2E + 输出 parity 断言；windows 交叉默认路径不受影响（未装 libgc 时 `--gc=boehm` 报明确错误而非链接炸）；`kylix doctor` 补 libgc 探测项
  - [x] 文档：README/llvm-backend.md 更新内存语义（自动回收选项 + limitation 收窄）
  - 方向承诺：**不走手动 Free/Dispose 路线**（与 Go 后端语义无法对齐 + 会被 1.0 API 冻结锁死），1.0.0 前「内存自动回收、语言不提供 Free/Dispose」写入 [API_STABILITY.md](docs/API_STABILITY.md)；长期评估 ARC 作确定性回收选项（嵌入式/移动端友好）
- [x] 登录/登出/会话管理（**PBKDF2-HMAC-SHA256 替代 BCrypt**——Go/LLVM 哈希格式跨形态兼容 + Session（登录后 Regenerate 防固定）+ CSRF + 失败锁定（users 表持久化，5 次锁 15 分钟，跨重启）+ Remember-me 30 天）✅
- [x] RBAC 完整模型（用户/角色/权限点 五表 + `[Role]` 守卫真体化（LLVM 端原为空桩）+ `__perms` 登录快照 + 菜单按权限渲染）✅
- [x] 审计（登录日志 login_logs + 操作日志 op_logs，变更路由调用点记录）✅
- [x] 用户/角色管理页（sqlite，`apps/admin/`：4 控制器 15 路由 + 5 视图模板 + 自研 CSS；**双端 E2E** `apps/admin/e2e.sh`——Go/LLVM 同源 Kylix 代码跑同一 12 场景 curl 序列，归一化 transcript 逐字 diff + CI `admin-e2e` job）✅

### v0.11.0 — KylixAdmin P3 后半 + P4 ✅（2026-09-21）
- [x] 通用 CRUD 引擎（扫 `[Entity]` 元数据驱动：列表/表单/详情/删除自动产出，新增实体只需 Entity + 一行注册）
  - [x] **编译器元数据发射双端**：新 stdlib 模块 `entitymeta`（Go `stdlib/entitymeta.go` + LLVM `pkg/llvmgen/stdlib_entitymeta.go`，固定数组全局 + 线性扫描访问器），Go 端扩展 `ormEntity` 收集 + join 校验注解、LLVM 端**新写** `pkg/llvmgen/orm_annotations.go`（此前 LLVM 对 ORM/校验注解零支持）；注解扩展 `[Label]/[Searchable]/[Hidden]/[Nullable]/[Default]/[ReadOnly]`，编码规则单一来源 `internal/entitymetaapi`（两端共用，杜绝漂移）；编译期诊断拒绝标签中的分隔符
  - [x] **纯 Kylix 引擎**：`lib/crud.klx`（元数据解析/白名单 SQL/校验/写入）+ `lib/crudrender.klx`（行/表单/分页器/侧栏）+ `lib/crudhooks.klx`（编译期分派钩子）+ `controllers/entity.klx`（6 条 `/admin/:entity` 泛化路由）；`[ReadOnly]` 实体拒写、白名单列 + 全参数化、`data-*` 稳定钩子
  - [x] **全实体迁移**：users/roles/logs 手写 handler 删除（main.klx 775 → 103 行），日志页拆为两个只读实体；侧栏由元数据动态生成；演示实体 `notes`（新增业务表 = 注解类 + 一行 DDL + 权限种子）
- [x] 仪表盘（统计卡片 + 纯 SVG 图表零依赖）+ 个人中心（改密/头像上传）
  - [x] 仪表盘：统计卡（用户数/Notes/今日登录/今日操作）+ 近 7 天登录 SVG 柱状图（**整数几何**，零依赖、零浮点、UTC 日界保证双端一致）
  - [x] 个人中心：改密（当前口令 `Pbkdf2Compare` 校验 + 长度/一致性 + 审计）、显示名、**头像**（base64 data URL 走 urlencoded 表单——LLVM 端 multipart 会被 CSRF 门拒绝且二进制按 NUL 截断，JS `FileReader` 渐进增强、无 JS 仍可用）
- [x] UI 设计系统（自研 CSS：布局/表格/分页器/模态框/表单/亮暗主题/响应式，无 CDN 无构建链）
  - [x] `static/admin.css` 设计令牌 + 组件（统计卡/表格斑马纹悬浮/分页器/表单校验/按钮三态/flash/徽章/头像/响应式 ≤900px）
  - [x] **三态主题**：服务端按 cookie 渲染 `<html data-theme="light|dark|auto">`（首屏无闪烁），`auto` 跟随系统；`GET /theme?t=&next=` 切换（白名单 + 本地路径校验防开放重定向）
  - [x] `static/admin.js` 渐进增强（删除确认/侧栏折叠记忆/主题 cookie 长效化/头像 base64/flash → toast）
  - [x] 顺带修复：分页器 CSS 类名与两端实际发射不匹配（v0.10.0 起的死代码）
- [x] 编译器配套修复：**LLVM cookie 解析器不跳过 `;` 后的空格** → 第二个及之后的 cookie 一律读不到（会话 cookie 恰好排第一才未暴露）；**`DbQueryScalar` 遇 NULL 列**：LLVM 段错误（`strdup(NULL)`）、Go 返回 `"<nil>"` → 两端统一为「NULL → 空串」；双端新增 `req.Path()`
- [x] **双端 E2E 22 场景**（`apps/admin/e2e.sh`，Go/LLVM 归一化 transcript 逐字 diff）：新增搜索/排序/分页保序、未知实体 404、只读实体 403、演示实体全 CRUD + 审计、校验失败回填、口令列不外泄、仪表盘、改密、头像、主题切换与开放重定向守卫；CI `admin-e2e` job；**不进三教程 sweep**（Go 58/58、LLVM 58/58、bootstrap 57 PASS + 1 SKIP 计数不变）
- 文档：新增 [docs/ADMIN_CRUD_GUIDE.md](docs/ADMIN_CRUD_GUIDE.md)（注解 → 页面的完整用法与双端 parity 约束说明）

### v0.12.0 — KylixAdmin P5（postgres + 发布）✅（2026-09-22）
- [x] **方言抽象**（类型映射 + 分页/搜索收口）——sqlite ↔ postgres 业务代码零改动
  - [x] 纯 Kylix 方言层 `apps/admin/lib/dialect.klx`（`SqlType`/`SqlPKColumn`/`SqlWAL`/`SqlLike`(ILIKE)/表内省），运行期由 DSN 推断
  - [x] **占位符改写下沉 db 层**（`?`→`$n` 单一咽喉点，Go 与 LLVM 各一处；不改写调用点）
  - [x] **LLVM 端 libpq 后端**（`pkg/llvmgen/stdlib_db_pg.go`）：`PQexecParams` + `PQftype` OID 分派（与 sqlite 的 column_type 逐条对齐）+ IR 版 `?`→`$n` + 错误通道；`DbOpenPg` 独立入口点，**只有用到 pg 的程序才发射、才链 `-lpq`**
  - [x] 值归一（Go `[]byte`→string 与 LLVM「其余 OID→text」对称）+ 错误旁路 `DbLastError`（生成的代码丢弃 error 半边，这是唯一失败信号）
  - [x] **四形态 E2E 逐字一致**（sqlite×{Go,LLVM} ≡ postgres×{Go,LLVM}，23 场景）；CI 新增 postgres service job（`--locale=C` + libpq-dev）
  - [x] PoC 前置验证：pg 参数推断 / **collation 与 LIKE 大小写**（C collation 强制、必须 ILIKE）/ NULL·bool parity / 连接泄漏定量（第 101 次撞 max_connections）
- [x] 连接池参数暴露（`DbSetMaxOpenConns/IdleConns/ConnMaxLifetime` + `AdminOpen` 进程级单句柄）+ **`[Entity]` 注解驱动自动建表/增量迁移**
  - [x] `apps/admin/lib/migrate.klx`：元数据生成 `CREATE TABLE`；已存在则内省 → `ALTER TABLE ADD COLUMN`；类型漂移只告警；`schema_migrations` 版本表
  - [x] 注解补齐：`[Unique]`；`[Default('v')]` 语义扩展到 DDL 默认值；复合主键表保留手写 DDL（明确逃生口）
  - [x] `apps/admin/migrate_check.sh` 专测增量路径（3 列 → 10 列），sqlite/pg 双方言，入 CI
- [x] 一键部署（单二进制 + 内嵌资源）
  - [x] **`[Embed('views', 'static')]` 编译器语言特性**：程序头属性 + 两端烘焙 + `ReadFile`/`BootStatic` 先查内嵌表再回落磁盘（应用代码零改动）
  - [x] 默认库路径 `~/.kylixadmin/admin.db` + 启动自述行 `[kyadmin] dialect=… db=… port=…`
  - [x] `docs/ADMIN_DEPLOY.md`（构建/配置/双方言/迁移边界/systemd·Docker·nginx/安全清单/排障）
  - [x] `apps/admin/deploy_check.sh` 自包含门（空目录跑通登录+列表+静态资源）+ release.yml 发布 `kylixadmin-<os>-<arch>`

### v0.13.0 — H5 多端路线 A（[MULTIPLATFORM.md](docs/MULTIPLATFORM.md)）✅（2026-09-24）
- [x] **响应式 PWA**（同 URL + CSS/JS 增强，非独立 h5/ 页面组）：manifest.json + sw.js（cache-first 静态资源、页面 network-only）+ 192/512 PNG 图标 + base.tpl 接线（manifest link / apple-touch-icon / theme-color）+ admin.js SW 注册（https/localhost 条件）+ admin.css ≤900px 断点增强（表格卡片化/触控 44px/折叠态禁用）
- [x] 登录限流（应用层，查 login_logs：20 失败/15 分钟/IP → 429；不写 login_logs 防自增殖；与账号锁定互补）
- [x] ~~JWT refresh token~~ → v0.15 示例已落地（`POST /api/refresh`，见 [docs/MOBILE_APPS.md](docs/MOBILE_APPS.md)）
- [x] `docs/H5_GUIDE.md`——验收：手机浏览器可安装使用 admin 移动版
- [x] MIME 对齐：LLVM 端 `.json` 补 charset=utf-8（与 Go 一致）；两端 MIME 漂移记入 TECHNICAL_DEBT
- [x] **25 场景 × 4 形态 E2E 逐字一致**（sqlite×{Go,LLVM} ≡ postgres×{Go,LLVM}）

### v0.14.0 — 编译器多端能力（Android/iOS 前置）✅（2026-10-07 完成）
- [x] **C ABI `[Export]` 注解落地**（双端：Go `//export` + LLVM un-mangled 全局 C 符号/cdecl + `kylix_free` 内存释放契约）
- [x] **共享动态库与静态库**（`--shared` 生成 `.so` / `.dylib` / `.dll` + `-relocation-model=pic` + `@llvm.global_ctors` 模块构造器；支持直接输出 `.o` 和 `.a`）
- [x] **tripleFor 扩展**：`android/arm64` (`aarch64-linux-android30`)、`android/amd64`、`ios/arm64` (`arm64-apple-ios16.0.0`)、`ios/simulator-arm64`
- [x] **移动端交叉工具链探测与隔离**：`FindAndroidNdk()` 自动探测 NDK，macOS 自动桥接 Xcode `xcrun -sdk iphoneos clang`；隔离桌面专用库避免缺失依赖
- [x] **C 宿主调用验证**：C 测试程序通过 `dlopen`/`dlsym` 调用导出的加法、乘法、字符串运算、`kylix_free` 内存回收及全局构造器初始化 100% PASS
- [x] **交付标志**：`docs/EXPORT_C_ABI.md` 指南 + 本地编译出 Android AArch64 ELF 目标文件与 iOS ARM64 动态库/静态库

### v0.15.0 — 多端示例应用 + wasm ✅（2026-10-09 完成）
- [x] `apps/android/`（Kotlin + JNI 薄壳：登录 + 列表，连 KylixAdmin API）+ `apps/ios/`（SwiftUI + Swift Package 薄壳）。共享单元 `apps/shared/mobilecore.klx`（校验 + JSON 协议；HTTP 留在 OkHttp / URLSession）。多设备 refresh（每 `jti` 一行，上限 8）+ `POST /api/logout`；壳用 EncryptedSharedPreferences / Keychain 持久化，到期前或 401 时刷新。自动验证是宿主 Go/LLVM parity + C ABI `dlopen`（`apps/shared/host_check.sh`）和 admin E2E S26/S27/S28。模拟器/真机需本机 NDK 或 macOS+Xcode，见 [docs/MOBILE_APPS.md](docs/MOBILE_APPS.md)
- [x] CI 产物形态门禁：`mobile-android`（ubuntu-latest，NDK r26d）对 `android/arm64` 与 `android/amd64` 的 `libkylixlogic.so` 做 `file` ELF 断言，并核对动态符号表里的 `mc_*` / `kylix_free`。`mobile-ios`（macos-15）对 simulator 与 device 的 `libkylixcore.a` 核对符号表，再用 Xcode SDK 链成 arm64 Mach-O（`IOSSIMULATOR` / `IOS`）。真机登录仍是 [docs/MOBILE_APPS.md](docs/MOBILE_APPS.md) 里的手工步骤，CI 不签名、不装机、不启动模拟器。
- [x] stdlib android/ios 平台分支：datetime `localtime_r`；sysutil `GetTempDir`（android `/data/local/tmp`，ios `confstr`）；net `SO_REUSEADDR`（android 用 Linux 常量，ios 用 Darwin）；exc `setjmp`。SHA-256/MD5 用 `portable/hash.c`，不链 `-lcrypto`。ios sqlite 链系统 `libsqlite3.tbd`；android sqlite 编译 amalgamation（脚本拉取，不入库）。httpclient、libpq、AES/PBKDF2 在这两个目标上拒绝，不把桌面库链进手机。验收 `examples/mobile-stdlib/check.sh`
- [x] wasm32-unknown-wasi triple + `pkg/wasi` 真实现（`wasi_snapshot_preview1` 纯逻辑子集 12 个导入；DOM 不进 wasm）。`kylix build --backend=llvm --target wasi/wasm32`。单独的 `--wasi` 仍是 Go `GOOS=wasip1`。指南 [docs/WASI.md](docs/WASI.md)。验收：`examples/wasi-logic/check.sh` 与 CI job `wasi-wasm32`

### v0.16.0 — 移动端开发体验 ✅（2026-10-11 发布）

v0.15.0 已经能编出 Android `.so` 和（在 Mac 上）iOS `.a`。本版把背单词路径收成 `kylix mobile` 子命令。CLI 版本 `0.16.0`。依据和验收写在 [docs/MOBILE_DX.md](docs/MOBILE_DX.md)，命令说明在 [docs/MOBILE_COMMANDS.md](docs/MOBILE_COMMANDS.md)，零基础步骤在 [docs/MOBILE_TUTORIAL_CN.md](docs/MOBILE_TUTORIAL_CN.md)。

- [x] `kylix mobile doctor`：分开「背单词必需 / Android NDK / 仅 Mac 的 iOS / 这个例子不用的 libcurl」。指错 NDK 时打印试过的路径和 `linux-x86_64` 这类预编译目录名
- [x] `kylix mobile check` 与 `kylix mobile serve`：check 覆盖 Go/LLVM 逐字节和 curl 三步（浏览、标记、复习不含 apple）；serve 把 8091 留在前台。CI 跑 check，锁住教程里的成功行
- [x] `kylix mobile build android amd64|arm64`：固定三个 `.klx`、正确的 `jniLibs` 目录、ELF 与 `vc_*` 符号检查，并写明哪一种模拟器该用哪一份
- [x] 构建中间的 `.ll` / `.o` 不要留在 `apps/vocab/` 源码旁边
- [x] `.gitignore` 的 `*.txt` 不再挡住新的 `CMakeLists.txt`
- [x] 非 macOS 上的 iOS 构建失败信息写明需要 macOS、完整 Xcode、`xcodegen`；不在 Linux 上产出不能用的 `.a`
- [x] 不把 `httpclient` 链进手机，不在 CI 里点击模拟器

### v0.17.0 — 编译器稳定性

- [x] 主编译器及自举编译器修复相邻注释和未闭合输入诊断，增加跨后端回归脚本。
- [x] 本地验证两代自举 IR 一致，记录[测试范围](docs/v0.17.0.md)。
- [x] 复用标准库符号表，57 个教程按依赖通过检查。5 个多文件教程已在本地用 LLVM 构建和运行。
- [x] 自举错误退出码和桌面 LLVM 链接依赖修复，验证 `Halt(7)` 在三个后端均返回 7。
- [x] [跨平台 CI](https://github.com/astra-zhao/kylix/actions/runs/49788552028) 15 项通过。Go、LLVM 教程和自举对照结果见[验证记录](docs/v0.17.0.md)。

### v0.18.0 — 开发工具和独立移动端库（2026-12-17）

- [x] LSP 根据前缀、标准库导入和当前文件类成员提供补全。
- [x] CLI 源码断点、调试构建和 VS Code 光标调试命令。
- [x] 独立项目创建、源码检查、本机库调用、iOS 两种目标的静态归档。
- [x] Android x86_64 与 arm64-v8a 的 NDK 构建、C 调用方和背单词 JNI 链接。
- [x] VS Code 扩展宿主验证三条终端命令，覆盖开关 LSP 和含空格路径。
- [x] iOS 双目标 SDK 链接，iPhone 16 模拟器原生库执行、KylixAdmin 登录退出和词卡翻页。
- [x] Android 14 ARM64 模拟器执行原生库，验证登录退出、词卡翻页、标记和复习。
- 发布前跨平台回归记录见 [GitHub Actions](https://github.com/astra-zhao/kylix/actions/workflows/ci.yml)。

### v0.19.0 — 性能与标准库（2026-12-20）

- [x] Go 标准库固定正则按需编译与复用，补充并发回归测试和[性能对照](docs/v0.19.0.md)。
- [x] JSON 文件与 HTTP 响应按字节解码，Go 与 LLVM 数组访问对照，修复负索引。
- [x] 复用词法分析单字符字面量，增加内存分配和双后端执行检查。

后续计划为 v1.0.0-rc 兼容性验收。范围与日期待定。

### 1.0.0 — 正式版（gate）
- [ ] v0.7.1–v0.16.0 全部完成（含 KylixAdmin 旗舰 showcase + H5/Android/iOS 多端能力；v0.16.0 是移动端「少步骤、报错可读」）
- [ ] 三平台 CI 全绿 + bootstrap 无 Go 闭环 + IR 不动点 + 教程三端全绿
- [ ] Release 资产完整（5 平台二进制 + bootstrap tarball + llvm-mingw 工具链）
- [ ] SECURITY/UPGRADING 文档 + 版本化承诺（1.x 向后兼容）
- [ ] KylixAdmin 验收清单全过（[ADMIN_PLATFORM.md](docs/ADMIN_PLATFORM.md) 第六节）+ 多端验收清单全过（[MULTIPLATFORM.md](docs/MULTIPLATFORM.md) 第六节）

---

## 长期愿景（v6.0+）

| 方向 | 说明 |
|------|------|
| **KylixRT** | 完整运行时——bootstrap 产出的二进制可直接编译+运行任意 Kylix 程序，无需 Go 工具链 |
| **跨平台** | Linux/Windows/ARM64 原生二进制（目前只验证 macOS arm64） |
| **stdlib 扩展** | 更多 stdlib 模块（grpc/mqtt/kafka...） |
| **LLVM 后端 stdlib Phase 4+** | LLVM 后端的 stdlib 从手写 IR 升级为从 .klx 声明生成 |
| **自举 stdlib** | stdlib 本身用 Kylix 编写（.klx），经 bootstrap 编译 → 真正自包含 |

---

## 📊 累计统计 (v4.0-dev)

| 指标 | 数量 |
|------|------|
| Go 测试包 | 16 个（全部通过）|
| Go 级测试 | ~350+ |
| Kylix 级 stdlib 测试 | 140+ 个（14 模块）|
| 纯 Kylix stdlib 函数 | 110+ |
| CLI 命令 | 19 个 |
| 教程示例 | 55+ 个（含 stdlib Phase 7 新增）|
| 原生构建目标 | 5 (linux/darwin/windows × amd64/arm64) |
| WASM 目标 | 2 (Go 标准 + TinyGo) |
| WASI 目标 | 2 (Go wasip1 + TinyGo) |
| LLVM 后端 | ✅ Milestone 4（stdlib Phase 3 完成，3 模块真实化）|
| LLVM 测试 | 274 个（含 stdlib 60+ 个 + debug/DCE/cache 25 个 + 数组下界 2 个 + DIBasicType 1 个 + 方法/lambda subprogram + lexical block + Variant 19 个）|
| LLVM 教程编译通过率 | 49→51（100%，含 example56_variant Variant 数组 + example57_variant_map Variant map，双端 parity）|
| LLVM 增量缓存 | ✅ v0.4.5（llc 跳过，32x 加速）|
| LLVM 调试符号 | ✅ v0.4.6/v0.4.8/v0.4.9（DWARF `-g` flag，逐行单步 + 变量检视 + per-llvmType DIBasicType + 方法/lambda DISubprogram + DILexicalBlock）|
| LLVM 静态数组 | ✅ v0.4.7（真实 LowerBound，array[0..N]/array[1..N]/array[5..N] 均正确）|
| LLVM 泛型类 | ✅ v0.4.8（TStack<T>.Create() → Push/Pop 完整 codegen，example21 输出正确）|
| LLVM jsonutil | ✅ v0.4.7/v0.4.9/v0.5.0（嵌套对象 JsonGetMap + 嵌套数组 JsonGetArray/JsonArrayLen/JsonArrayGetString + v0.5.0 类型标签 Variant box）|
| LLVM Variant 运行时 | ✅ v0.5.0/v0.5.1（boxed `{tag, payload}`：标量 + array of Variant + JsonGetArray + **map[String]Variant 真实化** + variant_compare/as_int/as_bool + Variant 算术 add/sub/mul/div + 双端 parity）|
| KylixBoot 测试 | 23 个 |
| 包注册中心 | ✅ REST API + Web 前端 |
| VS Code 扩展 | ✅ v1.1（语法高亮 + LSP + 代码片段 25 个）|

---

## v0.3.0-alpha ✅ (2026-06-21) — 架构突破

已在 TASKS.md 和 CHANGELOG.md 详细记录。核心交付：
- LLVM 原生后端 Milestone 1（24 测试）
- 包注册中心服务端（registry/ + kylix publish）
- WASI 支持（--wasi flag + pkg/wasi/）
- stdlib Phase 4 纯 Kylix 化（jsonutil/regex/datetime）
- 编译器 bug 修复（external 解析）
- 入门教程 29 个示例

---

## ✅ v0.3.1 (2026-06-23) — KylixBoot 框架 + 注解语法 + LLVM 数组 + 编译器修复

详见 TASKS.md 和 CHANGELOG.md。核心交付：

### 已完成
- [x] **KylixBoot 框架核心运行时** —— `pkg/boot/`（~700 行，23 测试）
  - Router（路径参数 `/users/:id`）、Server（优雅停机）
  - DI 容器（Singleton/Transient/Instance + 反射 Inject）
  - 全局快捷方式（`boot.GET`、`boot.POST`、`boot.Use`、`boot.Listen`）
  - Config（环境变量回退）
  - 内置中间件：Logger / Recover / CORS / Auth / RateLimit / RequestID
  - 桥接 `stdlib/boot_bridge.go` 重新导出
  - LSP 声明文件 `stdlib/klx/boot.klx`
- [x] **注解语法 `[Name]` / `[Name(args)]`** —— `ast.Attribute` + `parser/parser_attribute.go`
  - 作用于 `ClassDecl`、`TypeDecl`、`FunctionDecl`、`VarDecl`
  - 顶层和类体内均可使用
  - 新示例 `example41_attributes.klx`
- [x] **KLX-C01 修复** —— `var p: TClass` 现在生成 `*TClass` 而非 `interface{}`
- [x] **KLX-C02 修复** —— 单引号字符串中 `${...}` 正确生成 STRING_INTERPOLATION
- [x] **KLX-C03 修复** —— lambda/匿名函数返回类型保留
- [x] **KLX-C04 修复** —— match 语句生成 tagless `switch { case _v == p: }`（不再生成无效 Go）
- [x] **KLX-C05 修复** —— `uses sysutil/jsonutil/datetime/regex/httpclient` 在 program 中注入符号
  - `generator/generator_stdlib.go`（~270 行）映射 40+ stdlib 函数
- [x] **LLVM Milestone 2 Phase 1** —— 数组 + 优化
  - `pkg/llvmgen/array.go`（~200 行）：静态 `array[1..N] of T` → `alloca [N x T]`
  - 动态 `array of T` → `{ ptr, i64, i64 }` slice 结构体
  - Pascal 1-based 索引自动转 LLVM 0-based
  - 编译期常量求值（`array[1..N]` 处理 `((N-1)+1)`）
  - `--llvm-opt=0/1/2/3` CLI 标志（`llc -O=N`）
  - 6 个新测试（总数 30）
- [x] **教程扩展** —— `example40_declarative_oop.klx` + `example41_attributes.klx`，32/34 通过（~94%）

---

## 📋 v0.3.2 — 自动装配 + ORM 注解 + LLVM Milestone 2 Phase 2/3

> 预计: 2026-Q3 | 工作量: 8 周

### P0 — 注解处理器自动装配

KylixBoot 框架的注解需要自动绑定到 DI/路由层（v3.1 完成了 AST + 运行时，v3.2 把它们连接起来）。

- [ ] 编译时扫描 `[Controller('/path')]` 类 → 自动调用 `boot.GET('/path/...', handler)`
- [ ] `[Get('/sub')]` / `[Post]` / `[Put]` / `[Delete]` 方法注解 → 注册到全局路由表
- [ ] `[Inject]` 字段 → 编译时生成 DI 容器 `Resolve(typeOf(Field))` 调用
- [ ] `[Component]` / `[Service]` 类 → 自动注册到容器
- [ ] 错误处理：注解参数缺失/重复路径的编译期诊断

### P0 — ORM 注解

声明式数据访问层，对接现有 `stdlib/orm`。

- [ ] `[Entity('table_name')]` 类注解 → 自动表映射
- [ ] `[Column('col')]` / `[PrimaryKey]` / `[AutoIncrement]` 字段注解
- [ ] `[Repository]` 类注解 → 自动生成 CRUD 方法
- [ ] `[Query('SELECT ...')]` 方法注解 → 编译为参数化 SQL
- [ ] 支持 SQLite / PostgreSQL / MySQL
- [ ] 从 `[Entity]` 自动推导迁移 SQL

### P1 — LLVM Milestone 2 Phase 2 (接口 fat pointer)

- [ ] 接口 codegen：`{ ptr vtable, ptr data }` fat pointer
- [ ] 每个接口方法生成 thunk
- [ ] 接口断言 `obj is IFoo` / `obj as IFoo` 的 LLVM 指令
- [ ] 工作量：1–2 周

### P1 — LLVM Milestone 2 Phase 3 (泛型单态化)

- [ ] 模板展开：每个 `TBox<Integer>`、`TBox<String>` 生成独立函数/类型
- [ ] AST 克隆 + 类型参数替换
- [ ] 工作量：2–3 周

### P1 — 校验注解

- [ ] `[Required]` —— 字段非空校验
- [ ] `[Min(n)]` / `[Max(n)]` —— 数值边界
- [ ] `[MinLen(n)]` / `[MaxLen(n)]` —— 字符串长度
- [ ] `[Email]` / `[Regex(pattern)]` —— 格式校验
- [ ] 自动 400 响应

### P2 — 安全注解

- [ ] `[Authenticated]` —— 要求登录
- [ ] `[Role('admin')]` —— 角色校验
- [ ] JWT 令牌生成与验证

### P2 — 包注册中心部署 ✅ 脚手架已交付

- [x] `registry/deploy/` 脚手架（Dockerfile / docker-compose / nginx.conf / Makefile / CI workflow）
- [x] DNS + TLS 后 `make up` 即可上线
- [ ] 搜索索引、全文检索
- [ ] 包统计仪表板
- [ ] GitHub Actions 自动发布 workflow

### P2 — stdlib Phase 6 (网络/加密/编码) ✅ 已完成

- [ ] `net` — TCP/UDP 客户端、HTTP 代理、DNS 查询
- [ ] `crypto` — SHA256/MD5/HMAC/AES/BCrypt
- [ ] `encoding` — Base64/Hex/CSV/URL/JSON-Lines
- [ ] `os` — 进程管理、信号、管道、环境变量

## ✅ v0.4.0 — LLVM M3 + stdlib Phase 7 + IDE 插件

> 发布: 2026-07-01 | 状态: 已发布

### 目标

三条并行主线：LLVM 后端成熟化、stdlib 扩展、开发者工具链。Go 后端持续保留；脱离 Go 是 v5.0+ 的长期目标。

### 主线 1: LLVM 后端 Milestone 3

- [x] 异常处理 codegen（try/except/finally + raise → setjmp/longjmp + 全局异常槽 + on E: Type 子类型匹配）✅ v4.0 M3
- [x] 字符串插值 codegen（`${expr}` → malloc 缓冲 + strcat/snprintf）✅ v4.0 M3
- [x] 控制流语句补全（break/continue/case/match/foreach + 循环标签保存/恢复）✅ v4.0 M3
- [x] 表达式覆盖提升（WriteLn 多参数/零参数、ArrayLiteral、SliceExpression、TupleLiteral、AwaitExpression）✅ v4.0 M3
- [x] 关键 bug 修复（多变量声明、类型自动转换 i1↔i64↔double、__kylix_is_subtype SSA dominance）✅ v4.0 M3
- [x] 元组 LHS 赋值 stub（多返回值 `(q, r) := func()` 降级为注释，IR 仍合法）✅ v4.0 M3
- [x] **14/15 基础教程通过 LLVM 编译到原生二进制**（example15_lambda 因闭包架构限制预期失败）✅ v4.0 M3

> 闭包、完整多返回值、inherited、优化通道属 v0.4.1（M4），见下文。

### 主线 2: stdlib Phase 7

- [x] `http` 模块：HTTP 客户端（GET/POST/PUT/DELETE，连接池，超时，响应对象）✅ v4.0 Phase 7
- [x] `websocket` 模块：WebSocket 客户端 + 服务端（RFC 6455，纯 stdlib，ping/pong 自动应答）✅ v4.0 Phase 7
- [ ] `httpserver` 模块：高性能 HTTP 服务器（纯 stdlib，不依赖 net/http wrapper）
- [x] `db` 模块：数据库便捷封装 + 连接池（SQLite/MySQL/PostgreSQL，参数化查询）✅ v4.0 Phase 7
- [x] `cache` 模块：内存 LRU 缓存 + TTL（线程安全，Sweep 惰性回收）✅ v4.0 Phase 7
- [ ] `cache` Redis 适配器（远程缓存，依赖 redis client）
- [ ] `websocket` 模块：WebSocket 服务端支持

### 主线 3: IDE 插件

- [x] **VS Code 扩展 v1.1**：语法高亮（含 KylixBoot 注解 + stdlib 函数）+ LSP 集成 + 编译/运行命令 + 快捷键 + 状态栏 + 编译器路径解析 ✅ v4.0
- [x] **VS Code 代码片段**：25 个片段（program/unit、function/procedure、class/record、控制流、try/except、WriteLn、KylixBoot controller/routes、ORM entity）✅ v4.0
- [x] **JetBrains 插件**：IntelliJ / GoLand 支持
- [ ] LSP 增强：补全精度提升、重构支持（改名、提取函数）
- [ ] DAP 调试适配器（配合 VS Code 断点调试）

---

## ✅ v0.4.1 — LLVM M4 高级特性

> 发布: 2026-07-02 | 状态: 已发布 | 详细计划见 [docs/v0.4.1-plan.md](docs/v0.4.1-plan.md)

### 目标

LLVM 后端达到与 Go 后端的功能对等（常见用例）。**实际交付：27/49 教程通过 LLVM 编译，01-04 章节（19文件）与 Go 后端输出逐字节一致。**

### Priority 1: 闭包/Lambda 支持 ✅

当前 lambda 生成 null ptr stub，导致 example15_lambda 编译失败。

- [x] 捕获变量分析（AST walker 构建 capture list）
- [x] 环境结构体生成（`%__env_f = type { i64, ptr }`）
- [x] 函数指针降级（lambda body → 命名函数 `@__lambda_f(ptr %env, args)`）
- [x] 闭包结构体（`{func_ptr, env_ptr}` pair）+ 调用约定
- [x] 多变量捕获、块体闭包（表达式体 lambda 暂不支持，见已知限制）
- [x] example15_lambda.klx 通过

### Priority 2: 完整多返回值 ✅

当前 `(q, r) := func()` 生成静默注释，变量未初始化。

- [x] 函数返回结构体类型 + insertvalue/extractvalue
- [x] 元组解构赋值正确工作

### Priority 3: inherited 关键字 ✅

父类方法调用不支持。

- [x] 类层次遍历查找方法实际定义类（`DefiningClass` 字段）
- [x] 生成直接函数调用（绕过 vtable）
- [x] 正确传递 self 指针
- [x] 多层继承链测试通过

### 额外交付（原计划外）：04_oop 系统性修复 ✅

- [x] vtable 继承（子类 vtable 含父类方法槽位）
- [x] vtable 函数指针按 `DefiningClass` 生成
- [x] 虚方法调用 void 返回类型签名修复
- [x] `self.Field` 访问崩溃修复（self 参数 vs alloca 变量的 load 语义区分）
- [x] 显式类型变量赋值类型推断修复
- [x] 04_oop 章节 4/4 教程通过，与 Go 后端逐字节一致

### Priority 4: 优化通道 ✅

LLVM 代码比 Go 慢 2–5x，无优化。

- [x] `--llvm-opt` flag（O1/O2/O3 级别）
- [x] `opt` 工具集成（IR 级优化：mem2reg/内联/循环归纳/DCE）+ `llc -O<N>`（codegen 级）
- [x] 基准测试（fib 递归、loop_sum 循环求和、primes 素数筛）
- [x] **实测：loop_sum 20x 提速（循环归纳为闭式常量），fib 1.7x 提速** — 远超原定 1.5x 目标

### 成功指标（实际达成）

| 指标 | v0.4.0 | v0.4.1 目标 | v0.4.1 实际 |
|------|--------|-------------|-------------|
| LLVM 教程通过率 | 14/15 (93%，基础章节) | 25+/35 (71%+) | 27/49，01-04 章节 100% |
| Lambda 支持 | ❌ | ✅ | ✅ |
| 多返回值 | Stub | ✅ | ✅ |
| inherited | ❌ | ✅ | ✅ |
| OOP 字段/方法访问 | 部分崩溃 | — | ✅ 系统性修复 |
| 优化性能 | 2–5x 慢于 Go | 1.5x 以内 | loop_sum 20x / fib 1.7x 提速 |

### 已知限制（v0.4.1）

- 表达式体 lambda（`function(x): T -> expr`）— parser 不识别返回类型后的 `->`
- `inherited` 作表达式（`result := inherited F(x)`）— parser 仅支持语句形式
- stdlib 重度教程（08、13–20 章节）仍需 Go 工具链 — LLVM stdlib 属 v0.4.2 范围

---

## 📋 v0.4.2 — LLVM 工具链深化 + stdlib Phase 8

> 预计: 2026 Q4 | 工作量: 2–3 月

### 目标

LLVM 后端工具链成熟化，补充 stdlib 常用模块，提升开发者体验。

### 主线 1: LLVM 工具链

- [x] **增量编译**：缓存 LLVM IR 每模块，只重编变更文件，链接预编译 .o（✅ v0.4.5）
- [x] **调试符号**：发出 DWARF 调试信息，支持 GDB/LLDB 逐行单步 + 变量检视（`kylix build --backend=llvm -g`）（✅ v0.4.6，per-instruction DILocation + DILocalVariable）
- [ ] **交叉编译**：无需本机安装 LLVM 的目标构建（预编译 IR + 链接器）
- [x] **LLVM stdlib Phase 1**：用 LLVM 编译核心 stdlib 模块（sysutil/datetime，纯 Kylix 无 Go wrapper）（✅ v0.4.2/v0.4.3）

### 主线 2: stdlib Phase 8

- [ ] `logging` 模块：结构化日志（leveled + JSON 输出）
- [ ] `profiling` 模块：CPU/内存 profiling
- [ ] `reflection` 模块：运行时类型信息（基础 RTTI）
- [ ] `httpserver` 模块：高性能 HTTP 服务器（与 web/KylixBoot 分工明确）
- [ ] `cache` Redis 适配器（远程缓存）

### 主线 3: IDE 与生态

- [x] **JetBrains 插件**：IntelliJ / GoLand 支持
- [ ] LSP 增强：补全精度提升、重构支持
- [ ] DAP 调试适配器（配合 VS Code 断点调试）
- [ ] 包注册中心部署上线（kylix.top/packages）

---

### 长期愿景（v5.0+）

> 预计: 2027+ | 工作量: 6–12 月 | 完全脱离 Go 依赖

自研运行时 KylixRT，完全脱离 Go 工具链：

```
.klx → LLVM IR → 原生二进制（无 Go 依赖）
```

**前提**：LLVM 后端能编译全部 Kylix stdlib（M3/M4 完成后评估）。

#### 核心工作

- [ ] **自研运行时 KylixRT**
  - 垃圾回收器（标记-清扫 或 集成 Boehm GC）
  - 字符串/动态数组/映射（纯 C 实现，替代 Go string/slice/map）
  - 协程库或线程池（替代 goroutine）
- [ ] **stdlib 纯 Kylix 重写**
  - 移除所有 `stdlib/*.go` 包装文件
  - 用 Kylix + C FFI 重写核心功能
- [ ] **自举编译器**
  - Kylix 编译器用 Kylix 重写（当前是 Go）
  - `kylix compile kylix_compiler.klx --backend=llvm`
  - 生成的编译器可编译自己

#### 里程碑标准

- ✅ LLVM 后端可编译所有 stdlib 模块
- ✅ LLVM 后端可编译 Kylix 编译器自身
- ✅ 生成的二进制零 Go 依赖（完全独立）

---

## 🐛 已知问题跟踪

### 编译器层

| ID | 问题 | 严重度 | 状态 |
|----|------|--------|------|
| KLX-C01 | `var p: TClass` 生成 `interface{}` 导致字段不可访问 | 高 | ✅ v0.3.1 |
| KLX-C02 | 字符串插值 `${var}` 不展开 | 中 | ✅ v0.3.1 |
| KLX-C03 | 匿名函数 `function(x):T` 返回类型丢失 | 中 | ✅ v0.3.1 |
| KLX-C04 | `match` 语句生成无效 Go 代码 | 高 | ✅ v0.3.1 |
| KLX-C05 | `uses` 模块在 `program` 中符号不可见 | 高 | ✅ v0.3.1 |
| KLX-G01 | `example21_generic_class` 运行时异常（泛型实例化） | 中 | ✅ v0.3.1 |
| KLX-M01 | `example33_use_module` 多文件 unit 编译问题 | 中 | ✅ v0.3.1（Go）/ ✅ v0.4.4（LLVM） |

### LLVM 后端层

| ID | 问题 | 状态 |
|----|------|------|
| KLX-L01 | 数组 codegen（array of T / array[1..N]）| ✅ v0.3.1 (Phase 1) |
| KLX-L02 | 接口 fat pointer | ✅ v0.3.2 (Phase 2) |
| KLX-L03 | 泛型单态化 | ✅ v0.3.2 (Phase 3) |
| KLX-L04 | 异常处理（try/except）| ✅ v0.4.0 (M3) |
| KLX-L05 | 优化 Pass | ✅ v0.3.1（`--llvm-opt=N`）|

---

## 🎓 社区与生态

### 近期 (v4.0)
- [ ] 发布 v0.4.0 公告（LLVM M3 生产可用）
- [ ] VS Code 扩展发布到 Marketplace
- [ ] 完整教程（55+ 示例，含 Phase 7）
- [ ] LLVM 后端使用指南（docs/llvm-backend.md）

### 中期 (v4.1–v4.2)
- [ ] 包注册中心 kylix.top/packages 上线
- [ ] GitHub Actions Kylix 模板
- [x] JetBrains 插件（IntelliJ/GoLand）
- [ ] 企业级项目模板库

### 长期 (v5.0+)
- [ ] 会议演讲 / 工作坊
- [ ] 企业赞助 / 基金会
- [ ] 学术论文（类型系统 + LLVM 后端设计）

---

## 设计决策记录

1. **KylixBoot 框架策略**: 第一阶段用代码生成实现注解语义（无运行时反射），第二阶段等 LLVM 后端成熟后迁移到编译时属性处理。

2. **LLVM 后端分阶段策略**: M1（基础）→ M2（完整语言）→ M3（异常/控制流/表达式）→ M4（闭包/多返回值/优化）。Go 后端始终保留作 fallback 与快速开发路径。

3. **LLVM 异常处理路线决策（v4.0 M3）**: 选择路线 C（全局异常槽 + setjmp/longjmp + 类型 ID），而非 Itanium C++ EH ABI（invoke/landingpad/resume + __cxa_*）。理由：手写 IR 文本下 C++ ABI 极易错位，且需链接 libc++abi 违反"仅依赖 libc"约束。setjmp/longjmp 全是 call/load/store/br/icmp，IR 字符串拼接可行；finally 用代码复制（3 份）保证确定性。

4. **双后端并存策略**: Go 后端（默认，工具链成熟、快速开发）与 LLVM 后端（opt-in，原生二进制、体积小）长期并存。不追求单一后端淘汰，按场景选用。

5. **v5.0 脱离 Go 的时机**: 等 LLVM 后端能编译 Kylix 标准库（所有 stdlib）+ 编译器自身之后再正式宣布 Go 独立。不提前承诺。

6. **编译器 bug 修复优先级**: `uses` 在 program 中的符号注入 > `var p: TClass` 类型推导 > 字符串插值 > match codegen > lambda 返回类型。
