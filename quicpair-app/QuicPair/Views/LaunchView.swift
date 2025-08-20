import SwiftUI

struct LaunchView: View {
    @EnvironmentObject var ollamaInstaller: OllamaInstaller
    @EnvironmentObject var serverManager: ServerManager
    @State private var isLaunching = false
    @State private var showAdvancedOptions = false
    @State private var autoStart = true
    
    var body: some View {
        VStack(spacing: 40) {
            // Logo and branding
            VStack(spacing: 16) {
                Image(systemName: "bolt.circle.fill")
                    .font(.system(size: 100))
                    .foregroundColor(isLaunching ? .blue : .accentColor)
                    .opacity(isLaunching ? 0.7 : 1.0)
                
                Text("QuicPair")
                    .font(.largeTitle)
                    .fontWeight(.bold)
                
                Text("Private AI Chat • Instant P2P Connection")
                    .font(.headline)
                    .foregroundColor(.secondary)
                    .multilineTextAlignment(.center)
            }
            
            // Quick status overview
            VStack(spacing: 12) {
                StatusIndicator(
                    title: "AI Engine",
                    isReady: ollamaInstaller.isInstalled && ollamaInstaller.isRunning,
                    icon: "brain.head.profile"
                )
                
                StatusIndicator(
                    title: "P2P Server",
                    isReady: serverManager.isServerRunning,
                    icon: "network"
                )
                
                StatusIndicator(
                    title: "Security (E2E)",
                    isReady: true, // Always ready
                    icon: "lock.shield"
                )
            }
            .padding()
            .background(Color.gray.opacity(0.1))
            .cornerRadius(12)
            
            // Main action
            VStack(spacing: 16) {
                Button(action: {
                    startQuicPair()
                }) {
                    HStack {
                        if isLaunching {
                            ProgressView()
                                .scaleEffect(0.8)
                                .progressViewStyle(CircularProgressViewStyle(tint: .white))
                        } else {
                            Image(systemName: "play.fill")
                        }
                        Text(isLaunching ? "Starting..." : "Start QuicPair")
                            .fontWeight(.semibold)
                    }
                    .frame(maxWidth: .infinity)
                    .padding()
                    .background(Color.accentColor)
                    .foregroundColor(.white)
                    .cornerRadius(12)
                }
                .disabled(isLaunching)
                .controlSize(.large)
                
                // Advanced options toggle
                Button("Advanced Options") {
                    showAdvancedOptions.toggle()
                }
                .foregroundColor(.secondary)
            }
            
            // Advanced options
            if showAdvancedOptions {
                VStack(spacing: 12) {
                    Toggle("Auto-start on app launch", isOn: $autoStart)
                    
                    HStack {
                        Button("Reinstall Ollama") {
                            reinstallOllama()
                        }
                        .buttonStyle(.bordered)
                        
                        Button("Reset Settings") {
                            resetSettings()
                        }
                        .buttonStyle(.bordered)
                    }
                }
                .padding()
                .background(Color.gray.opacity(0.05))
                .cornerRadius(8)
                .transition(.opacity.combined(with: .scale))
            }
            
            Spacer()
        }
        .padding(50)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Color(NSColor.windowBackgroundColor))
        .onAppear {
            if autoStart {
                DispatchQueue.main.asyncAfter(deadline: .now() + 0.5) {
                    startQuicPair()
                }
            }
        }
        .animation(.easeInOut, value: showAdvancedOptions)
    }
    
    private func startQuicPair() {
        isLaunching = true
        
        Task {
            // Start the setup process
            await ollamaInstaller.ensureOllamaReady()
            
            await MainActor.run {
                serverManager.startServer()
            }
            
            // Wait a moment for everything to initialize
            try? await Task.sleep(nanoseconds: 2_000_000_000)
            
            await MainActor.run {
                isLaunching = false
                // Trigger transition to main app
                NotificationCenter.default.post(name: .launchComplete, object: nil)
            }
        }
    }
    
    private func reinstallOllama() {
        Task {
            ollamaInstaller.stopOllama()
            // Force reinstall
            await ollamaInstaller.installOllama()
        }
    }
    
    private func resetSettings() {
        UserDefaults.standard.removeObject(forKey: "selectedModel")
        UserDefaults.standard.removeObject(forKey: "primaryPairedDevice")
        UserDefaults.standard.removeObject(forKey: "primaryPairedDeviceName")
        UserDefaults.standard.removeObject(forKey: "recentConnections")
        
        // Reset Ollama
        ollamaInstaller.stopOllama()
    }
}

struct StatusIndicator: View {
    let title: String
    let isReady: Bool
    let icon: String
    
    var body: some View {
        HStack {
            Image(systemName: icon)
                .font(.title3)
                .foregroundColor(isReady ? .green : .gray)
                .frame(width: 30)
            
            Text(title)
                .font(.subheadline)
                .foregroundColor(.primary)
            
            Spacer()
            
            HStack(spacing: 4) {
                Circle()
                    .fill(isReady ? .green : .gray)
                    .frame(width: 8, height: 8)
                
                Text(isReady ? "Ready" : "Pending")
                    .font(.caption)
                    .foregroundColor(isReady ? .green : .gray)
            }
        }
    }
}

extension Notification.Name {
    static let launchComplete = Notification.Name("launchComplete")
}

#Preview {
    LaunchView()
        .environmentObject(OllamaInstaller())
        .environmentObject(ServerManager())
        .frame(width: 600, height: 700)
}