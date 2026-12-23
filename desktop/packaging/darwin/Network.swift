// SPDX-License-Identifier: AGPL-3.0-only
import Foundation
import Security
import SystemConfiguration

enum NetworkError: Error { case invalidRequest, noService, unauthorized, failed }

func primaryService() throws -> String {
    guard let store = SCDynamicStoreCreate(nil, "YumeBox" as CFString, nil, nil) else {
        throw NetworkError.noService
    }
    for family in ["IPv4", "IPv6"] {
        let key = "State:/Network/Global/" + family
        if let state = SCDynamicStoreCopyValue(store, key as CFString) as? [String: Any],
           let service = state["PrimaryService"] as? String { return service }
    }
    throw NetworkError.noService
}

func run(_ args: [String]) throws {
    if args == ["primary"] { print(try primaryService()); return }
    let writing = args.count == 4 && args.first == "set"
    guard writing || (args.count == 3 && args.first == "get") else { throw NetworkError.invalidRequest }
    let key = args[2]
    let manual = ["HTTP", "HTTPS", "SOCKS"].flatMap { scheme in
        ["Proxy", "Port", "Enable"].map { scheme + $0 }
    }
    let allowed = manual + ["ProxyAutoConfigEnable", "ProxyAutoDiscoveryEnable",
                            "ProxyAutoConfigURLString", "ExceptionsList", "ExcludeSimpleHostnames"]
    guard key == "all" || allowed.contains(key) else { throw NetworkError.invalidRequest }
    var authorization: AuthorizationRef?
    defer { if let auth = authorization { AuthorizationFree(auth, []) } }
    let preferences: SCPreferences?
    if writing {
        guard AuthorizationCreate(nil, nil, [], &authorization) == errAuthorizationSuccess,
              let auth = authorization else { throw NetworkError.unauthorized }
        preferences = SCPreferencesCreateWithAuthorization(nil, "YumeBox" as CFString, nil, auth)
    } else {
        preferences = SCPreferencesCreate(nil, "YumeBox" as CFString, nil)
    }
    guard let prefs = preferences else { throw NetworkError.unauthorized }
    if writing && !SCPreferencesLock(prefs, true) { throw NetworkError.unauthorized }
    defer { if writing { SCPreferencesUnlock(prefs) } }
    guard let service = SCNetworkServiceCopy(prefs, args[1] as CFString),
          let proto = SCNetworkServiceCopyProtocol(service, kSCNetworkProtocolTypeProxies) else {
        throw NetworkError.noService
    }
    var config = SCNetworkProtocolGetConfiguration(proto) as? [String: Any] ?? [:]
    if !writing {
        let snapshot = config.filter { allowed.contains($0.key) }
        let value: Any = key == "all" ? snapshot : (config[key] ?? NSNull())
        let data = try JSONSerialization.data(withJSONObject: value, options: [.fragmentsAllowed])
        FileHandle.standardOutput.write(data)
        return
    }
    let value = try JSONSerialization.jsonObject(with: Data(args[3].utf8), options: [.fragmentsAllowed])
    func set(_ key: String, _ value: Any) throws {
        if value is NSNull {
            config.removeValue(forKey: key)
        } else if key == "ExceptionsList" ? value is [String] :
                    ((key.hasSuffix("Proxy") || key == "ProxyAutoConfigURLString") ? value is String : value is NSNumber) {
            config[key] = value
        } else { throw NetworkError.invalidRequest }
    }
    if key == "all" {
        guard let changes = value as? [String: Any] else { throw NetworkError.invalidRequest }
        for name in allowed {
            try set(name, changes[name] ?? NSNull())
        }
    } else {
        try set(key, value)
    }
    guard SCNetworkProtocolSetConfiguration(proto, config as CFDictionary),
          SCPreferencesCommitChanges(prefs), SCPreferencesApplyChanges(prefs) else { throw NetworkError.failed }
}

do { try run(Array(CommandLine.arguments.dropFirst())) } catch { exit(1) }
