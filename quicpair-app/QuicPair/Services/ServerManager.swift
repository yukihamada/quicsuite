import Foundation
import Network
import Combine
import Darwin

class ServerManager: ObservableObject {
    static let shared = ServerManager()
    
    @Published var isServerRunning = false
    @Published var isClientConnected = false
    @Published var connectionURL = ""
    @Published var lastTTFT: Int?
    
    private var listener: NWListener?
    private let port: UInt16 = 8443
    private weak var modelManager: AnyObject?
    
    init() {
        updateConnectionURL()
    }
    
    func setModelManager(_ manager: AnyObject) {
        self.modelManager = manager
    }
    
    func startServer() {
        // Mac app no longer runs its own server - it uses the Go WebRTC server
        isServerRunning = true
        updateConnectionURL()
        
        print("QuicPair: Using Go WebRTC server on port \(port)")
        print("QuicPair: Signaling URL: \(connectionURL)")
    }
    
    // Mac app no longer handles connections directly - WebRTC server handles them
    
    // Chat is now handled through WebRTC DataChannel
    
    // HTTP responses no longer needed - using WebRTC
    
    func generateResponse(for prompt: String) async throws -> String {
        // Use Go server's chat API endpoint
        let url = URL(string: "http://localhost:\(port)/api/chat")!
        var request = URLRequest(url: url)
        request.httpMethod = "POST"
        request.setValue("application/json", forHTTPHeaderField: "Content-Type")
        
        let selectedModelName = await (modelManager as? ModelManager)?.selectedModel ?? "smollm2:135m"
        let body: [String: Any] = [
            "model": selectedModelName,
            "messages": [["role": "user", "content": prompt]],
            "stream": false
        ]
        request.httpBody = try JSONSerialization.data(withJSONObject: body)
        
        let (data, response) = try await URLSession.shared.data(for: request)
        
        // Check response status
        if let httpResponse = response as? HTTPURLResponse {
            if httpResponse.statusCode != 200 {
                let errorMessage = String(data: data, encoding: .utf8) ?? "Unknown error"
                throw NSError(domain: "ServerManager", code: httpResponse.statusCode, 
                            userInfo: [NSLocalizedDescriptionKey: "Server error: \(errorMessage)"])
            }
        }
        
        // Parse non-streaming response
        if let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
           let message = json["message"] as? [String: Any],
           let content = message["content"] as? String {
            return content
        }
        
        // Try to get error message
        if let errorString = String(data: data, encoding: .utf8) {
            print("Error response: \(errorString)")
        }
        
        throw NSError(domain: "ServerManager", code: 1, userInfo: [NSLocalizedDescriptionKey: "Failed to parse response"])
    }
    
    private func updateConnectionURL() {
        // Always provide local IP for QR code
        if let ip = getLocalIPAddress() {
            connectionURL = "http://\(ip):\(port)/signaling/offer"
        } else {
            connectionURL = "http://localhost:\(port)/signaling/offer"
        }
    }
    
    private func getLocalIPAddress() -> String? {
        var address: String?
        var ifaddr: UnsafeMutablePointer<ifaddrs>?
        
        guard getifaddrs(&ifaddr) == 0 else { return nil }
        guard let firstAddr = ifaddr else { return nil }
        
        for ifptr in sequence(first: firstAddr, next: { $0.pointee.ifa_next }) {
            let interface = ifptr.pointee
            let addrFamily = interface.ifa_addr.pointee.sa_family
            
            if addrFamily == UInt8(AF_INET) {
                let name = String(cString: interface.ifa_name)
                if name == "en0" {
                    var hostname = [CChar](repeating: 0, count: Int(NI_MAXHOST))
                    getnameinfo(interface.ifa_addr, socklen_t(interface.ifa_addr.pointee.sa_len),
                               &hostname, socklen_t(hostname.count),
                               nil, socklen_t(0), NI_NUMERICHOST)
                    address = String(cString: hostname)
                }
            }
        }
        
        freeifaddrs(ifaddr)
        return address
    }
}
