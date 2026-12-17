# KylixAdmin Android 壳

Kotlin + JNI 薄壳：登录，然后列出 Notes。业务协议在 `apps/shared/mobilecore.klx`，HTTP 用 OkHttp。

第一次做请看 [零基础教程](../../docs/MOBILE_TUTORIAL_CN.md) 的背单词（`kylix mobile`，`apps/vocab`）。本目录是登录和 Notes，命令和边界在 [docs/MOBILE_APPS.md](../../docs/MOBILE_APPS.md)。

```bash
# 仓库根目录，NDK 已安装
bash apps/android/build_core.sh arm64
# 然后用 Android Studio 打开 apps/android/
```

使用 Android 14 ARM64 模拟器执行自动化测试，见 [Android 界面测试](../../docs/MOBILE_APPS.md#android-ui-tests)。两个示例均需要 NDK 26.3.11579264 和 CMake 3.22.1。
