import CoreBluetooth
import Foundation

// BLE scanner that discovers nearby peripherals and outputs JSON to stdout.
// Compile: swiftc ble_scan.swift -o /tmp/ble_scan -framework CoreBluetooth -framework Foundation

struct BLEDeviceInfo: Codable {
    let name: String
    let uuid: String
    let rssi: Int
    let txPower: Int?
    let services: [String]
    let manufacturer: String?
}

class BLEScanner: NSObject, CBCentralManagerDelegate {
    var centralManager: CBCentralManager!
    var discovered: [String: BLEDeviceInfo] = [:]
    var scanDuration: TimeInterval = 3.0

    override init() {
        super.init()
        centralManager = CBCentralManager(delegate: self, queue: nil)
    }

    func centralManagerDidUpdateState(_ central: CBCentralManager) {
        switch central.state {
        case .poweredOn:
            central.scanForPeripherals(withServices: nil, options: [
                CBCentralManagerScanOptionAllowDuplicatesKey: false
            ])
            DispatchQueue.main.asyncAfter(deadline: .now() + scanDuration) {
                central.stopScan()
                self.outputResults()
                exit(0)
            }
        case .unauthorized:
            fputs("error: Bluetooth access unauthorized. Grant permission in System Settings > Privacy & Security > Bluetooth\n", stderr)
            exit(1)
        case .poweredOff:
            fputs("error: Bluetooth is powered off\n", stderr)
            exit(1)
        case .unsupported:
            fputs("error: Bluetooth LE is not supported on this device\n", stderr)
            exit(1)
        default:
            break
        }
    }

    func centralManager(_ central: CBCentralManager,
                         didDiscover peripheral: CBPeripheral,
                         advertisementData: [String: Any],
                         rssi RSSI: NSNumber) {
        let uuid = peripheral.identifier.uuidString
        let name = peripheral.name ?? advertisementData[CBAdvertisementDataLocalNameKey] as? String ?? "Unknown"
        let rssiVal = RSSI.intValue

        // TX Power (if advertised)
        var txPower: Int? = nil
        if let tp = advertisementData[CBAdvertisementDataTxPowerLevelKey] as? NSNumber {
            txPower = tp.intValue
        }

        // Service UUIDs
        var services: [String] = []
        if let serviceUUIDs = advertisementData[CBAdvertisementDataServiceUUIDsKey] as? [CBUUID] {
            services = serviceUUIDs.map { $0.uuidString }
        }

        // Manufacturer data (as hex string)
        var manufacturer: String? = nil
        if let mfgData = advertisementData[CBAdvertisementDataManufacturerDataKey] as? Data {
            manufacturer = mfgData.map { String(format: "%02x", $0) }.joined()
        }

        discovered[uuid] = BLEDeviceInfo(
            name: name,
            uuid: uuid,
            rssi: rssiVal,
            txPower: txPower,
            services: services,
            manufacturer: manufacturer
        )
    }

    func outputResults() {
        let devices = Array(discovered.values)
        let encoder = JSONEncoder()
        if let data = try? encoder.encode(devices),
           let json = String(data: data, encoding: .utf8) {
            print(json)
        } else {
            print("[]")
        }
    }
}

let scanner = BLEScanner()
RunLoop.main.run(until: Date(timeIntervalSinceNow: 4.0))
