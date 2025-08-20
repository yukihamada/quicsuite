import Foundation

class OllamaService: ObservableObject {
    static let shared = OllamaService()
    
    @Published var isInstalled = false
    @Published var isRunning = false
    @Published var isInstalling = false
    @Published var installProgress: Double = 0
    @Published var status: OllamaStatus = .notInstalled
    @Published var errorMessage: String?
    
    private let baseURL = "http://127.0.0.1:11434"
    
    enum OllamaStatus {
        case notInstalled
        case installing
        case stopped
        case starting
        case running
        case error(String)
    }
    
    init() {
        checkStatus()
    }
    
    func checkStatus() {
        // Simple check if Ollama is running
        guard let url = URL(string: "\(baseURL)/api/version") else { return }
        
        let task = URLSession.shared.dataTask(with: url) { [weak self] data, response, error in
            DispatchQueue.main.async {
                let httpResponse = response as? HTTPURLResponse
                let isOllamaRunning = error == nil && httpResponse?.statusCode == 200
                
                self?.isRunning = isOllamaRunning
                
                if isOllamaRunning {
                    self?.status = .running
                    self?.isInstalled = true
                } else {
                    self?.status = .stopped
                }
            }
        }
        task.resume()
    }
    
    func installOllama() async {
        // Simplified install - just mark as needing manual installation
        await MainActor.run {
            self.status = .error("Please install Ollama manually from https://ollama.ai")
            self.errorMessage = "Automatic installation coming soon"
        }
    }
    
    func startOllama() async {
        // Simplified start - just update status
        await MainActor.run {
            self.status = .starting
        }
        
        // Wait a bit and check
        try? await Task.sleep(nanoseconds: 2_000_000_000)
        
        await MainActor.run {
            self.checkStatus()
        }
    }
    
    func ensureOllamaRunning() async -> Bool {
        checkStatus()
        try? await Task.sleep(nanoseconds: 1_000_000_000)
        return isRunning
    }
}