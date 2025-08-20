import Foundation

struct PairingInfo: Codable {
    let url: String
    let publicKey: String
    let deviceID: String
    let timestamp: Int64
    let version: String
    
    enum CodingKeys: String, CodingKey {
        case url
        case publicKey = "public_key"
        case deviceID = "device_id"
        case timestamp
        case version
    }
}