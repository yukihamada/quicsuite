import SwiftUI

struct StartupView: View {
    @EnvironmentObject var ollamaInstaller: OllamaInstaller
    @EnvironmentObject var serverManager: ServerManager
    @State private var currentStep = 0
    @State private var isReady = false
    
    private let setupSteps = [
        "Checking Ollama installation...",
        "Starting Ollama service...",
        "Starting WebRTC server...",
        "Preloading AI models...",
        "Ready to connect!"
    ]
    
    var body: some View {
        VStack(spacing: 30) {
            // Logo and title
            VStack(spacing: 16) {
                Image(systemName: "bolt.circle.fill")
                    .font(.system(size: 80))
                    .foregroundColor(.accentColor)
                
                Text("QuicPair")
                    .font(.largeTitle)
                    .fontWeight(.bold)
                
                Text("Private AI, Instant Connection")
                    .font(.headline)
                    .foregroundColor(.secondary)
            }
            
            // Setup progress
            VStack(spacing: 20) {
                // Progress indicator
                VStack(spacing: 12) {
                    ProgressView(value: Double(currentStep), total: Double(setupSteps.count - 1))
                        .progressViewStyle(.linear)
                        .frame(width: 300)
                    
                    Text(setupSteps[min(currentStep, setupSteps.count - 1)])
                        .font(.headline)
                        .multilineTextAlignment(.center)
                }
                
                // Status details
                VStack(alignment: .leading, spacing: 8) {
                    StatusRow(
                        title: "Ollama AI Engine",
                        status: ollamaInstaller.isInstalled ? (ollamaInstaller.isRunning ? .running : .installed) : .notInstalled
                    )
                    
                    StatusRow(
                        title: "WebRTC P2P Server",
                        status: serverManager.isServerRunning ? .running : .notInstalled
                    )
                    
                    StatusRow(
                        title: "Security (E2E Encryption)",
                        status: .running // Always enabled
                    )
                }
                .padding()
                .background(Color.gray.opacity(0.1))
                .cornerRadius(10)
                
                // Installation progress
                if !ollamaInstaller.installationProgress.isEmpty {
                    Text(ollamaInstaller.installationProgress)
                        .font(.caption)
                        .foregroundColor(.blue)
                }
                
                // Error display
                if let error = ollamaInstaller.error {
                    Text(error)
                        .font(.caption)
                        .foregroundColor(.red)
                        .multilineTextAlignment(.center)
                }
            }
            
            // Action buttons
            if isReady {
                Button("Continue to QuicPair") {
                    NotificationCenter.default.post(name: .setupComplete, object: nil)
                }
                .buttonStyle(.borderedProminent)
                .controlSize(.large)
            } else if ollamaInstaller.error != nil {
                Button("Retry Setup") {
                    startSetup()
                }
                .buttonStyle(.bordered)
            }
        }
        .padding(50)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Color(NSColor.windowBackgroundColor))
        .onAppear {
            startSetup()
        }
    }
    
    private func startSetup() {
        Task {
            // Step 1: Check Ollama
            currentStep = 0
            await ollamaInstaller.checkInstallation()
            
            try? await Task.sleep(nanoseconds: 500_000_000) // 0.5s
            
            // Step 2: Ensure Ollama is ready
            currentStep = 1
            await ollamaInstaller.ensureOllamaReady()
            
            try? await Task.sleep(nanoseconds: 500_000_000)
            
            // Step 3: Start WebRTC server
            currentStep = 2
            await MainActor.run {
                serverManager.startServer()
            }
            
            try? await Task.sleep(nanoseconds: 500_000_000)
            
            // Step 4: Preload models (already done in ensureOllamaReady)
            currentStep = 3
            try? await Task.sleep(nanoseconds: 1_000_000_000) // 1s
            
            // Step 5: Ready!
            currentStep = 4
            isReady = true
        }
    }
}

struct StatusRow: View {
    let title: String
    let status: ServiceStatus
    
    var body: some View {
        HStack {
            Text(title)
                .font(.subheadline)
            
            Spacer()
            
            HStack(spacing: 4) {
                Circle()
                    .fill(status.color)
                    .frame(width: 8, height: 8)
                
                Text(status.text)
                    .font(.caption)
                    .foregroundColor(status.color)
            }
        }
    }
}

enum ServiceStatus {
    case notInstalled
    case installed
    case running
    
    var color: Color {
        switch self {
        case .notInstalled: return .red
        case .installed: return .orange
        case .running: return .green
        }
    }
    
    var text: String {
        switch self {
        case .notInstalled: return "Not Ready"
        case .installed: return "Ready"
        case .running: return "Running"
        }
    }
}

#Preview {
    StartupView()
        .environmentObject(OllamaInstaller())
        .environmentObject(ServerManager())
}