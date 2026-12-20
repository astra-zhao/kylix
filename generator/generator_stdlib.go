// generator_stdlib.go — stdlib function dispatch for `uses` modules.
//
// When a Kylix program uses `uses strutil;` and calls `Reverse('hello')`,
// this file maps `Reverse` → `stdlib.Reverse(...)`.
//
// Functions that return (value, error) are wrapped in an inline func to discard
// the error and return only the value, matching Kylix's single-return semantics.
package generator

import (
	"kylix/ast"
	"kylix/internal/bootapi"
	"kylix/internal/entitymetaapi"
	"slices"
)

// stdlibModuleFuncs maps module name → set of exported function names.
// Only includes functions actually exported by the Go stdlib package.
// Pure Kylix modules (strutil, mathutil, arrayutil, collections) are NOT included
// here — they require unit compilation and cannot be called from program files yet.
var stdlibModuleFuncs = map[string]map[string]bool{
	"sysutil": strToSet(
		"FileOpen", "ReadFile", "WriteFile", "AppendFile",
		"FileExists", "DirExists", "CreateDir", "DeleteFile",
		"CopyFile", "ListDir", "ListFiles", "GetFileSize",
		"ReadLines", "WriteLines",
		"PathJoin", "PathDir", "PathBase", "PathExt",
		"GetWorkingDir", "SetWorkingDir", "GetTempDir",
		"GetEnv", "SetEnv", "Sleep",
	),
	"jsonutil": strToSet(
		"JsonEncode", "JsonEncodePretty",
		"JsonDecode", "JsonDecodeMap", "JsonDecodeArray",
		"JsonGetString", "JsonGetInt", "JsonGetFloat", "JsonGetBool",
		"JsonGetMap", "JsonGetArray", "JsonArrayLen", "JsonArrayGetString", "JsonHasKey", "JsonIsValid",
		"JsonReadFile", "JsonWriteFile",
	),
	"datetime": strToSet(
		"Now", "Today", "MakeDate", "MakeTime", "ParseDate", "ParseDateTime",
		"GetTimestamp", "GetTimestampMs",
	),
	"regex": strToSet(
		"IsAlpha", "IsAlphaNumeric",
		"IsNumeric", "IsEmail", "IsURL", "IsIP",
		"RegexCompile", "RegexMustCompile",
		"RegexMatch", "RegexFind", "RegexFind2", "RegexReplace", "RegexSplit",
	),
	"net": strToSet(
		"TcpDial", "TcpWrite", "TcpRead", "TcpClose",
		"TcpListen", "TcpAccept", "TcpListenerClose",
		"UdpDial", "UdpSend", "UdpRecv", "UdpClose",
		"DnsLookup", "DnsLookupCNAME",
	),
	"crypto": strToSet(
		"Sha256", "Sha512", "Md5", "HmacSha256",
		"AesEncrypt", "AesDecrypt",
		"BCryptHash", "BCryptCompare",
		"Pbkdf2Hash", "Pbkdf2Compare",
		"RandomBytes", "RandomToken",
	),
	"encoding": strToSet(
		"Base64Encode", "Base64Decode",
		"Base64URLEncode", "Base64URLDecode",
		"HexEncode", "HexDecode",
		"UrlEncode", "UrlDecode",
		"CsvEncode", "CsvDecode",
		"JsonLinesEncode", "JsonLinesDecode",
	),
	"httpclient": strToSet(
		"NewHttpClient", "HttpGet", "HttpPost", "HttpGetJSON",
		"HttpPut", "HttpDelete", "HttpPostJSON",
		"HttpDoGet", "HttpDoPost",
	),
	"web": strToSet(
		"NewServer",
	),
	"orm": strToSet(
		"NewDatabase", "NewORM", "NewQueryBuilder", "NewMigrationManager",
	),
	"db": strToSet(
		"DbOpen", "DbOpenSQLite", "DbOpenPg", "DbExec", "DbQueryRows", "DbQueryScalar", "DbClose",
		// v0.12.0 P5: pool tuning + the error side channel (the generated code
		// discards the (T, error) half of the other db calls).
		"DbSetMaxOpenConns", "DbSetMaxIdleConns", "DbSetConnMaxLifetime", "DbLastError",
	),
	// v0.11.0: [Entity] annotation metadata registry consumed by the pure-Kylix
	// CRUD engine. The list lives in internal/entitymetaapi so the LLVM
	// backend's module table cannot drift from this one.
	"entitymeta": strToSet(entitymetaapi.EntityMetaFunctions...),
	"cache": strToSet(
		"NewCache",
	),
	"websocket": strToSet(
		"WsDial", "WsAccept", "WsSend", "WsRecv", "WsClose",
		"WsDialConnect", "WsDialFinish", // v0.6.5 two-phase handshake
	),
	"container":  strToSet("NewContainer"),
	"config":     strToSet("NewConfig", "NewAppConfig"),
	"autoconfig": strToSet("NewAutoConfig"),
	"middleware": strToSet(
		"NewCORSMiddleware", "NewLoggingMiddleware", "NewRecoveryMiddleware",
		"NewAuthMiddleware", "NewRateLimitMiddleware", "LoggerMiddleware",
		"NewRequestIDMiddleware", "GetRequestID", "GetAuthToken",
	),
	"validation": strToSet("NewValidator", "NewRequestValidator"),
	// v0.7.0 P1: the template unit is now pure Kylix (stdlib/template_engine.klx,
	// multi-file compile) — no Go-side implementation, so no heuristic entry.
	// v0.7.2: the boot list is the single source of truth in
	// internal/bootapi (shared with the LLVM backend's module list) — do
	// not add Boot* names here directly.
	"boot": strToSet(bootapi.BootFunctions...),
	"jwt": strToSet(
		"JwtSign", "JwtVerify", "JwtSubject", "JwtGetString", "JwtGetInt",
		bootapi.BootRegisterJwtAuth,
	),
}

// stdlibErrorFuncReturnTypes maps error-returning stdlib functions to their
// concrete Go return type. Used to avoid `interface{}` wrapping issues when
// assigning the result to a typed variable.
var stdlibErrorFuncReturnTypes = map[string]string{
	"ReadFile":        "string",
	"ParseDate":       "*stdlib.TDateTime",
	"ParseDateTime":   "*stdlib.TDateTime",
	"RegexCompile":    "*stdlib.TRegex",
	"HttpGet":         "string",
	"HttpPost":        "string",
	"HttpGetJSON":     "map[string]interface{}",
	"HttpPut":         "string",
	"HttpDelete":      "string",
	"HttpPostJSON":    "map[string]interface{}",
	"HttpDoGet":       "*stdlib.THttpResponse",
	"HttpDoPost":      "*stdlib.THttpResponse",
	"WsDial":          "*stdlib.TWsConn",
	"WsAccept":        "*stdlib.TWsConn",
	"WsRecv":          "string",
	"WsDialConnect":   "*stdlib.TWsConn", // v0.6.5 two-phase handshake
	"WsDialFinish":    "bool",
	"ListDir":         "[]string",
	"ListFiles":       "[]string",
	"ReadLines":       "[]string",
	"GetFileSize":     "int64",
	"FileOpen":        "*stdlib.TTextFile",
	"JsonDecode":      "interface{}",
	"JsonDecodeMap":   "map[string]interface{}",
	"JsonDecodeArray": "[]interface{}",
	"JsonReadFile":    "interface{}",
	"TcpDial":         "*stdlib.TTcpConn",
	"TcpListen":       "*stdlib.TTcpListener",
	"TcpAccept":       "*stdlib.TTcpConn", // v0.6.5: WsAccept takes a TcpAccept result
	"UdpDial":         "*stdlib.TUdpConn",
	"DnsLookup":       "[]string",
	"DnsLookupCNAME":  "string",
	"AesEncrypt":      "string",
	"AesDecrypt":      "string",
	"BCryptHash":      "string",
	"RandomBytes":     "string",
	"RandomToken":     "string",
	"Base64Decode":    "string",
	"HexDecode":       "string",
	"UrlDecode":       "string",
	"CsvDecode":       "[][]string",
	"JsonLinesDecode": "[]map[string]interface{}",
	"JwtSign":         "string",
	"JwtVerify":       "map[string]interface{}",
	"DbOpen":          "*stdlib.Database",
	"DbOpenSQLite":    "*stdlib.Database",
	"DbOpenPg":        "*stdlib.Database", // v0.12.0: postgres entry point
	"DbExec":          "int64",
	"DbQueryRows":     "[]map[string]interface{}",
	"DbQueryScalar":   "string",
	"DbLastError":     "string", // v0.12.0: most recent statement error
}

// stdlibErrorFuncs are stdlib functions that return (T, error) in Go.
// The generator wraps them to discard the error.
var stdlibErrorFuncs = map[string]bool{
	"ReadFile": true, "WriteFile": true, "AppendFile": true,
	"FileOpen": true, "CreateDir": true, "DeleteFile": true,
	"CopyFile": true, "ListDir": true, "ListFiles": true,
	"ReadLines": true, "WriteLines": true, "GetFileSize": true,
	"ParseDate": true, "ParseDateTime": true,
	"RegexCompile": true,
	"HttpGet":      true, "HttpPost": true, "HttpGetJSON": true,
	"HttpPut": true, "HttpDelete": true, "HttpPostJSON": true,
	"HttpDoGet": true, "HttpDoPost": true,
	"WsDial": true, "WsAccept": true, "WsRecv": true,
	"WsDialConnect": true, // v0.6.5 two-phase handshake (WsDialFinish returns bool, not error)
	"JsonDecode":    true, "JsonDecodeMap": true, "JsonDecodeArray": true,
	"JsonReadFile": true,
	"AesEncrypt":   true, "AesDecrypt": true,
	"BCryptHash": true, "RandomBytes": true, "RandomToken": true,
	"Base64Decode": true, "HexDecode": true, "UrlDecode": true,
	"CsvDecode": true, "JsonLinesDecode": true,
	"TcpDial": true, "TcpListen": true, "UdpDial": true,
	"TcpAccept": true, // v0.6.5: WsAccept takes a TcpAccept result
	"DnsLookup": true, "DnsLookupCNAME": true,
	"JwtSign": true, "JwtVerify": true,
	"DbOpen": true, "DbOpenSQLite": true, "DbOpenPg": true,
	"DbExec": true, "DbQueryRows": true, "DbQueryScalar": true,
}

// stdlibProcedureFuncs are stdlib functions that return no value (procedures).
var stdlibProcedureFuncs = map[string]bool{
	"WriteFile": true, "AppendFile": true, "CreateDir": true,
	"DeleteFile": true, "CopyFile": true, "WriteLines": true,
	"SetWorkingDir": true, "SetEnv": true, "Sleep": true,
	"Stdout": true, "Stderr": true, "WasiExit": true,
	// v0.11.0: entity-metadata registration (emitted by codegen, listed here so
	// the single-source list stays complete on both backends).
	entitymetaapi.RegisterEntity:      true,
	entitymetaapi.RegisterEntityField: true,
	entitymetaapi.SetEntityNames:      true,
	// v0.12.0 P5: pool tuning returns nothing.
	"DbSetMaxOpenConns": true, "DbSetMaxIdleConns": true, "DbSetConnMaxLifetime": true,
}

func strToSet(names ...string) map[string]bool {
	s := make(map[string]bool, len(names))
	for _, n := range names {
		s[n] = true
	}
	return s
}

// resolveStdlibFunc returns (goFuncName, moduleName) if funcName belongs to
// one of the `uses` modules, otherwise ("", "").
func (g *Generator) resolveStdlibFunc(funcName string) (string, string) {
	// Skip if the function is user-defined (takes precedence)
	if g.userFuncs[funcName] {
		return "", ""
	}
	for mod, funcs := range stdlibModuleFuncs {
		if g.usedModules[mod] && funcs[funcName] {
			return funcName, mod
		}
	}
	return "", ""
}

// generateStdlibCall emits a stdlib.FuncName(...) call.
// Functions returning (T, error) are wrapped to discard the error.
// Procedures (void) call directly.
func (g *Generator) generateStdlibCall(funcName string, args []ast.Expression) {
	goCall := "stdlib." + funcName

	if stdlibErrorFuncs[funcName] {
		if stdlibProcedureFuncs[funcName] {
			// procedure that returns error: discard silently
			g.write("func() { " + goCall + "(")
			g.writeArgList(args)
			g.write(") }()")
		} else {
			// function returning (T, error): wrap to return T only
			// Use concrete type when known to avoid type-assertion friction.
			retType := "interface{}"
			if t, ok := stdlibErrorFuncReturnTypes[funcName]; ok {
				retType = t
			}
			g.write("func() " + retType + " { _v, _ := " + goCall + "(")
			g.writeArgList(args)
			g.write("); return _v }()")
		}
	} else if stdlibProcedureFuncs[funcName] {
		g.write(goCall + "(")
		g.writeArgList(args)
		g.write(")")
	} else {
		g.write(goCall + "(")
		g.writeArgList(args)
		g.write(")")
	}
}

// writeArgList emits comma-separated generated arguments.
func (g *Generator) writeArgList(args []ast.Expression) {
	for i, arg := range args {
		if i > 0 {
			g.write(", ")
		}
		g.generateExpression(arg)
	}
}

// HasStdlibModule and StdlibExports share the code generator's dispatch
// table with the project checker without exposing mutable module maps.
func HasStdlibModule(module string) bool { return stdlibModuleFuncs[module] != nil }

func StdlibExports(module, name string) bool { return stdlibModuleFuncs[module][name] }

// StdlibNames returns sorted module names for an empty module, or a copy of
// one module's exported function names. Editors need no source checkout.
func StdlibNames(module string) []string {
	var names []string
	if module == "" {
		for name := range stdlibModuleFuncs {
			names = append(names, name)
		}
	} else {
		for name := range stdlibModuleFuncs[module] {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}
