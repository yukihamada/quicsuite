import Foundation
import Combine

@MainActor
class OllamaInstaller: ObservableObject {
    @Published var isInstalled = false
    @Published var isRunning = false
    @Published var installationProgress: String = ""
    @Published var error: String?
    
    private let ollamaPath = "/usr/local/bin/ollama"
    private let downloadURL = "https://ollama.ai/download/ollama-darwin"
    private var ollamaProcess: Process?
    
    init() {
        checkInstallation()
    }
    
    func checkInstallation() {
        isInstalled = FileManager.default.fileExists(atPath: ollamaPath)
        if isInstalled {
            checkIfRunning()
        }
    }
    
    func checkIfRunning() {
        Task {
            do {
                let url = URL(string: "http://127.0.0.1:11434/api/version")!
                let (_, response) = try await URLSession.shared.data(from: url)
                
                await MainActor.run {
                    if let httpResponse = response as? HTTPURLResponse,
                       httpResponse.statusCode == 200 {
                        isRunning = true
                    } else {
                        isRunning = false
                    }
                }
            } catch {
                await MainActor.run {
                    isRunning = false
                }
            }
        }
    }
    
    func installOllama() async {
        guard !isInstalled else { return }
        
        installationProgress = "Downloading Ollama..."
        
        do {
            // Download Ollama installer
            let url = URL(string: downloadURL)!
            let (data, _) = try await URLSession.shared.data(from: url)
            
            // Save to temp file
            let tempURL = FileManager.default.temporaryDirectory.appendingPathComponent("ollama-installer.zip")
            try data.write(to: tempURL)
            
            installationProgress = "Installing Ollama..."
            
            // Extract and install
            let unzipProcess = Process()
            unzipProcess.executableURL = URL(fileURLWithPath: "/usr/bin/unzip")
            unzipProcess.arguments = ["-o", tempURL.path, "-d", "/tmp/ollama-install"]
            
            try unzipProcess.run()
            unzipProcess.waitUntilExit()
            
            // Move to /usr/local/bin
            let moveProcess = Process()
            moveProcess.executableURL = URL(fileURLWithPath: "/bin/mv")
            moveProcess.arguments = ["/tmp/ollama-install/ollama", ollamaPath]
            
            try moveProcess.run()
            moveProcess.waitUntilExit()
            
            // Make executable
            let chmodProcess = Process()
            chmodProcess.executableURL = URL(fileURLWithPath: "/bin/chmod")
            chmodProcess.arguments = ["+x", ollamaPath]
            
            try chmodProcess.run()
            chmodProcess.waitUntilExit()
            
            installationProgress = "Installation complete!"
            isInstalled = true
            
            // Clean up
            try? FileManager.default.removeItem(at: tempURL)
            try? FileManager.default.removeItem(atPath: "/tmp/ollama-install")
            
        } catch {
            self.error = "Installation failed: \(error.localizedDescription)"
            installationProgress = ""
        }
    }
    
    func startOllama() async {
        guard isInstalled, !isRunning else { return }
        
        do {
            ollamaProcess = Process()
            ollamaProcess?.executableURL = URL(fileURLWithPath: ollamaPath)
            ollamaProcess?.arguments = ["serve"]
            
            // Redirect output to avoid blocking
            let pipe = Pipe()
            ollamaProcess?.standardOutput = pipe
            ollamaProcess?.standardError = pipe
            
            try ollamaProcess?.run()
            
            // Wait a moment for startup
            try await Task.sleep(nanoseconds: 2_000_000_000) // 2 seconds
            
            checkIfRunning()
            
        } catch {
            self.error = "Failed to start Ollama: \(error.localizedDescription)"
        }
    }
    
    func stopOllama() {
        ollamaProcess?.terminate()
        ollamaProcess = nil
        isRunning = false
    }
    
    func ensureOllamaReady() async {
        if !isInstalled {
            await installOllama()
        }
        
        if isInstalled && !isRunning {
            await startOllama()
        }
        
        // Pre-pull default models
        if isRunning {
            await preloadDefaultModels()
        }
    }
    
    private func preloadDefaultModels() async {
        // In production app, check license status for model selection
        let defaultModels: [String]
        
        #if CORE_VERSION
        // Core version: only free models
        defaultModels = ["smollm2:135m", "qwen3:1.7b"]
        #else
        // Pro version: include premium default
        defaultModels = ["qwen3:4b", "qwen3:1.7b", "smollm2:135m"]
        #endif
        
        for model in defaultModels {
            do {
                let url = URL(string: "http://127.0.0.1:11434/api/pull")!
                var request = URLRequest(url: url)
                request.httpMethod = "POST"
                request.setValue("application/json", forHTTPHeaderField: "Content-Type")
                
                let body = ["name": model]
                request.httpBody = try JSONSerialization.data(withJSONObject: body)
                
                // Start download (don't wait for completion)
                let _ = try await URLSession.shared.data(for: request)
                print("✅ Started preloading model: \(model)")
                
            } catch {
                print("⚠️ Failed to preload model \(model): \(error)")
            }
        }
    }
}