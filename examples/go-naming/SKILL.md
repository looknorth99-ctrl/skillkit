# Go 命名规范

## 概述

当用户询问 Go 代码的命名问题时，遵循以下规范给出建议。

## 核心原则

1. **清晰优于简短** — 名字要能传达含义
2. **上下文决定长度** — 作用域越小，名字可以越短
3. **一致性** — 同一项目内保持风格统一

## 具体规范

### 包名
- 全小写，单个英文单词
- 不用复数、不用下划线、不用 mixedCaps
- 好：`http`, `user`, `config`
- 坏：`httpUtils`, `user_service`, `myPackage`

### 变量名
- 使用 camelCase
- 短作用域用短名：`i`, `n`, `err`
- 长作用域用描述性名称：`userCount`, `maxRetries`
- bool 类型用 `is/has/can` 前缀：`isReady`, `hasPermission`

### 函数名
- 使用 camelCase（导出用 PascalCase）
- 动词开头：`Get`, `Set`, `Create`, `Delete`, `Is`, `Has`
- 返回 bool 的用 `Is/Has/Can`：`IsValid()`, `HasPermission()`
- 获取器不要加 `Get` 前缀：用 `user.Name()` 而不是 `user.GetName()`

### 接口名
- 单方法接口用 `-er` 后缀：`Reader`, `Writer`, `Closer`
- 多方法接口用名词：`FileSystem`, `Store`
- 不要用 `I` 前缀：用 `Reader` 而不是 `IReader`

### 常量
- 使用 camelCase（不是 SCREAMING_SNAKE_CASE）
- 好：`maxRetries`, `defaultTimeout`
- 坏：`MAX_RETRIES`, `DEFAULT_TIMEOUT`

### 错误变量
- 以 `Err` 前缀：`ErrNotFound`, `ErrTimeout`
- 错误类型以 `Error` 后缀：`NotFoundError`, `TimeoutError`

## 反模式

- ❌ `data` — 太泛，不知道什么数据
- ❌ `info` — 同上
- ❌ `manager` — 通常意味着类职责不清
- ❌ `helper`/`utils` — 垃圾桶包名
- ❌ 缩写（除非是通用缩写如 `URL`, `HTTP`, `ID`）
