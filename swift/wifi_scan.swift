// wifi_scan.swift — Compile: swiftc wifi_scan.swift -o wifi_scan -framework CoreWLAN -framework Foundation
// Performs a real WiFi scan using CoreWLAN and outputs JSON.
// Requires Location Services enabled for Terminal (System Settings > Privacy > Location Services).

import Foundation
import CoreWLAN

struct APInfo: Codable {
    let ssid: String
    let bssid: String
    let rssi: Int
    let channel: Int
    let band: String
    let noise: Int
}

func scan() -> [APInfo] {
    guard let iface = CWWiFiClient.shared().interface() else {
        fputs("Error: No WiFi interface found\n", stderr)
        return []
    }

    // Current connection info (always available, no scan needed)
    var results: [APInfo] = []

    if let ssid = iface.ssid(), let bssid = iface.bssid() {
        results.append(APInfo(
            ssid: ssid,
            bssid: bssid,
            rssi: iface.rssiValue(),
            channel: iface.wlanChannel()?.channelNumber ?? 0,
            band: iface.wlanChannel()?.channelBand == .band5GHz ? "5GHz" : "2.4GHz",
            noise: iface.noiseMeasurement()
        ))
    }

    // Full scan (requires Location Services)
    do {
        let networks = try iface.scanForNetworks(withName: nil)
        for network in networks {
            // Skip if we already have the current network
            if let bssid = network.bssid, results.contains(where: { $0.bssid == bssid }) {
                continue
            }
            results.append(APInfo(
                ssid: network.ssid ?? "(hidden)",
                bssid: network.bssid ?? "unknown",
                rssi: network.rssiValue,
                channel: network.wlanChannel?.channelNumber ?? 0,
                band: network.wlanChannel?.channelBand == .band5GHz ? "5GHz" : "2.4GHz",
                noise: network.noiseMeasurement
            ))
        }
    } catch {
        fputs("Scan failed (Location Services may be disabled): \(error)\n", stderr)
        // Still return current connection info
    }

    return results
}

let results = scan()
let encoder = JSONEncoder()
encoder.outputFormatting = .prettyPrinted

if let data = try? encoder.encode(results) {
    print(String(data: data, encoding: .utf8) ?? "[]")
} else {
    print("[]")
}
