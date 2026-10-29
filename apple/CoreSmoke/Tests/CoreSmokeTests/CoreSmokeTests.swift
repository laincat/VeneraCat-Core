import Foundation
import VeneraCatCore
import XCTest

/// Plays the client: answers HTTP from a table, keeps data in memory.
final class FakeHost: NSObject, MobileHostProtocol {
    var routes: [String: String] = [:]
    var data: [String: String] = [:]
    private let lock = NSLock()

    func http(_ requestJSON: String?, error: NSErrorPointer) -> String {
        guard let json = requestJSON?.data(using: .utf8),
              let req = try? JSONSerialization.jsonObject(with: json) as? [String: Any],
              let url = req["url"] as? String
        else { return "" }
        lock.lock(); defer { lock.unlock() }
        let body = routes.first { url.hasPrefix($0.key) }?.value ?? ""
        let resp: [String: Any] = [
            "status": body.isEmpty ? 404 : 200,
            "headers": ["Content-Type": ["text/html"]],
            "bodyBase64": Data(body.utf8).base64EncodedString(),
            "finalUrl": url,
        ]
        return String(data: try! JSONSerialization.data(withJSONObject: resp), encoding: .utf8)!
    }

    func cancelHTTP(_ id: Int64) {}
    func verify(_ challengeJSON: String?, error: NSErrorPointer) -> String { #"{"userAgent":"Smoke"}"# }
    func loadData(_ key: String?, dataKey: String?, error: NSErrorPointer) -> String {
        lock.lock(); defer { lock.unlock() }
        return data["\(key ?? "")/\(dataKey ?? "")"] ?? ""
    }
    func saveData(_ key: String?, dataKey: String?, valueJSON: String?) throws {
        lock.lock(); defer { lock.unlock() }
        data["\(key ?? "")/\(dataKey ?? "")"] = valueJSON
    }
    func deleteData(_ key: String?, dataKey: String?) throws {
        lock.lock(); defer { lock.unlock() }
        data["\(key ?? "")/\(dataKey ?? "")"] = nil
    }
    func loadSetting(_ key: String?, settingKey: String?, error: NSErrorPointer) -> String { "" }
    func isLogged(_ key: String?) -> Bool { false }
    func log(_ level: String?, title: String?, content: String?) {}
}

final class CoreSmokeTests: XCTestCase {
    func makeCore(_ host: FakeHost) throws -> MobileCore {
        var err: NSError?
        let config = #"{"appVersion":"1.6.0","locale":"zh_CN","platform":"ios","defaultUserAgent":"Smoke/1"}"#
        guard let core = MobileNew(config, host, &err) else { throw err ?? NSError(domain: "smoke", code: 1) }
        return core
    }

    func testComicSourceEndToEnd() throws {
        let host = FakeHost()
        host.routes["https://mini.test/s"] = #"<ul><li><a href="c1">One</a></li><li><a href="c2">Two</a></li></ul>"#
        let core = try makeCore(host)
        defer { try? core.close() }

        let src = """
        class Mini extends ComicSource {
            name = "Mini"; key = "mini"; version = "1.0.0"
            author = {name: "Smoke", url: "https://smoke.test"}
            search = { load: async (k, o, p) => {
                const res = await Network.get("https://mini.test/s?q=" + k, {})
                const doc = new HtmlDocument(res.body)
                const comics = doc.querySelectorAll("a").map(a => new Comic({id: a.attributes.href, title: a.text}))
                doc.dispose()
                this.saveData("big", {n: 12345678901234567890n})
                return {comics, maxPage: 1}
            } }
        }
        """
        let rec = try core.install(0, typ: "comic", body: src, origin: "smoke", indexURL: "", sha256: "")
        XCTAssertTrue(rec.contains(#""key":"mini""#), rec)
        XCTAssertTrue(rec.contains(#""name":"Smoke""#), rec)

        let start = Date()
        let out = try core.callComic(core.newCall(), key: "mini", path: "search.load", argsJSON: #"["kw", [], 1]"#)
        let elapsed = Date().timeIntervalSince(start)
        XCTAssertTrue(out.contains(#""title":"Two""#), out)
        XCTAssertEqual(host.data["mini/big"], #"{"n":12345678901234567890}"#)
        print("SMOKE search.load took \(Int(elapsed * 1000)) ms")
    }

    func testCryptoAndHashFromCore() throws {
        let core = try makeCore(FakeHost())
        defer { try? core.close() }
        let src = """
        class H extends ComicSource { name = "H"; key = "h"; version = "1"
          go() { return Convert.hexEncode(Convert.md5(Convert.encodeUtf8("abc"))) } }
        """
        _ = try core.install(0, typ: "comic", body: src, origin: "", indexURL: "", sha256: "")
        XCTAssertEqual(try core.callComic(0, key: "h", path: "go", argsJSON: "[]"), #""900150983cd24fb0d6963f7d28e17f72""#)
    }

    func testBadInputIsAnErrorNotACrash() throws {
        let core = try makeCore(FakeHost())
        defer { try? core.close() }
        XCTAssertThrowsError(try core.callComic(0, key: "missing", path: "x", argsJSON: "not json"))
        XCTAssertThrowsError(try core.restore("{"))
    }

    func testEngineStartupCost() throws {
        let core = try makeCore(FakeHost())
        defer { try? core.close() }
        let n = 20
        let start = Date()
        for i in 0..<n {
            _ = try core.install(0, typ: "comic",
                                 body: "class S\(i) extends ComicSource { name = 'S'; key = 's\(i)'; version = '1' }",
                                 origin: "", indexURL: "", sha256: "")
        }
        let perSource = Date().timeIntervalSince(start) / Double(n) * 1000
        print("SMOKE install per source \(String(format: "%.1f", perSource)) ms")
        XCTAssertLessThan(perSource, 200)
    }
}
