import SwiftUI
import CoreImage.CIFilterBuiltins

extension Notification.Name {
    static let setupComplete = Notification.Name("setupComplete")
}

struct ContentView: View {
    @EnvironmentObject var serverManager: ServerManager
    @EnvironmentObject var modelManager: ModelManager
    @ObservedObject private var ollamaService = OllamaService.shared
    @State private var appState: AppState = .launch
    @State private var showQRCode = true
    @State private var messageText = ""
    @State private var showingOllamaSetup = false
    
    enum AppState {
        case launch
        case setup
        case ready
    }
    
    var body: some View {
        ZStack {
            switch appState {
            case .launch:
                LaunchView()
                    .onReceive(NotificationCenter.default.publisher(for: .launchComplete)) { _ in
                        withAnimation(.easeInOut(duration: 0.5)) {
                            appState = .setup
                        }
                    }
                
            case .setup:
                StartupView()
                    .onReceive(NotificationCenter.default.publisher(for: .setupComplete)) { _ in
                        withAnimation(.easeInOut(duration: 0.5)) {
                            appState = .ready
                        }
                    }
                
            case .ready:
                ZStack {
                    ChatView()
                        .opacity(showQRCode ? 0 : 1)
                    
                    if showQRCode {
                        QRCodeView(showQRCode: $showQRCode)
                            .transition(.opacity.combined(with: .scale))
                    }
                }
                .animation(.easeInOut(duration: 0.3), value: showQRCode)
            }
        }
        .onChange(of: ollamaService.isRunning) { isRunning in
            if isRunning && serverManager.isServerRunning && appState == .setup {
                DispatchQueue.main.asyncAfter(deadline: .now() + 1.0) {
                    NotificationCenter.default.post(name: .setupComplete, object: nil)
                }
            }
        }
        .sheet(isPresented: $showingOllamaSetup) {
            OllamaSetupView()
        }
        .onAppear {
            // Check Ollama status on app launch
            if !ollamaService.isInstalled {
                showingOllamaSetup = true
            }
        }
    }
}

struct QRCodeView: View {
    @EnvironmentObject var serverManager: ServerManager
    @Binding var showQRCode: Bool
    @State private var qrImage: NSImage?
    @State private var pairingInfo: PairingInfo?
    
    var body: some View {
        VStack(spacing: 30) {
            Text("QuicPair Connection")
                .font(.largeTitle)
                .fontWeight(.bold)
            
            if let qrImage = qrImage {
                Image(nsImage: qrImage)
                    .interpolation(.none)
                    .resizable()
                    .scaledToFit()
                    .frame(width: 300, height: 300)
                    .padding()
                    .background(Color.white)
                    .cornerRadius(20)
            } else {
                ProgressView()
                    .frame(width: 300, height: 300)
            }
            
            VStack(spacing: 10) {
                Text("Scan with iPhone to connect")
                    .font(.headline)
                
                Text(serverManager.connectionURL)
                    .font(.system(.body, design: .monospaced))
                    .foregroundColor(.secondary)
                
                SecurityBadge(expanded: true)
                    .padding(.top, 8)
            }
            
            HStack(spacing: 20) {
                Button("Continue to Mac Chat") {
                    showQRCode = false
                }
                .buttonStyle(.borderedProminent)
                
                Button("Copy URL") {
                    NSPasteboard.general.clearContents()
                    NSPasteboard.general.setString(serverManager.connectionURL, forType: .string)
                }
                .buttonStyle(.bordered)
            }
            
            if serverManager.isClientConnected {
                Label("iPhone Connected", systemImage: "checkmark.circle.fill")
                    .foregroundColor(.green)
                    .padding()
                    .background(Color.green.opacity(0.1))
                    .cornerRadius(10)
            }
        }
        .padding(50)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Color(NSColor.windowBackgroundColor))
        .onAppear {
            generateQRCode()
        }
    }
    
    private func generateQRCode() {
        // First fetch pairing info from server
        Task {
            await fetchPairingInfo()
        }
    }
    
    private func fetchPairingInfo() async {
        guard let baseURL = URL(string: serverManager.connectionURL)?.deletingLastPathComponent().deletingLastPathComponent() else { return }
        let pairingURL = baseURL.appendingPathComponent("pairing/info")
        
        do {
            let (data, _) = try await URLSession.shared.data(from: pairingURL)
            if let info = try? JSONDecoder().decode(PairingInfo.self, from: data) {
                self.pairingInfo = info
                
                // Generate QR code with full pairing info
                let encoder = JSONEncoder()
                if let pairingData = try? encoder.encode(info) {
                    generateQRCodeFromData(pairingData)
                }
            }
        } catch {
            // Fallback to simple URL QR code
            generateQRCodeFromData(Data(serverManager.connectionURL.utf8))
        }
    }
    
    private func generateQRCodeFromData(_ data: Data) {
        let context = CIContext()
        let filter = CIFilter.qrCodeGenerator()
        
        filter.message = data
        filter.correctionLevel = "M"
        
        if let outputImage = filter.outputImage {
            let scaledImage = outputImage.transformed(by: CGAffineTransform(scaleX: 10, y: 10))
            
            if let cgImage = context.createCGImage(scaledImage, from: scaledImage.extent) {
                qrImage = NSImage(cgImage: cgImage, size: NSSize(width: 300, height: 300))
            }
        }
    }
}

struct ChatView: View {
    @EnvironmentObject var serverManager: ServerManager
    @EnvironmentObject var modelManager: ModelManager
    @ObservedObject private var ollamaService = OllamaService.shared
    @State private var messageText = ""
    @State private var messages: [ChatMessage] = []
    @State private var isLoading = false
    @State private var showingModelSelection = false
    @State private var showingOllamaSetup = false
    @State private var showingConversationHistory = false
    @State private var currentConversationID: String?
    
    private let userID = "mac-user-\(UUID().uuidString.prefix(8))"
    private let deviceID = "mac-\(UUID().uuidString.prefix(8))"
    
    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack {
                Image(systemName: "bolt.fill")
                    .font(.title2)
                    .foregroundColor(.accentColor)
                
                Text("QuicPair Chat")
                    .font(.title2)
                    .fontWeight(.semibold)
                
                Spacer()
                
                // Security Badge
                SecurityBadge(expanded: false)
                
                // New chat button
                Button(action: {
                    startNewChat()
                }) {
                    Image(systemName: "square.and.pencil")
                        .font(.title3)
                }
                .buttonStyle(.plain)
                .help("New Chat")
                
                // History button
                Button(action: {
                    showingConversationHistory = true
                }) {
                    Image(systemName: "clock.arrow.circlepath")
                        .font(.title3)
                }
                .buttonStyle(.plain)
                .help("Chat History")
                
                // Ollama status indicator
                Button(action: {
                    if !ollamaService.isInstalled {
                        showingOllamaSetup = true
                    }
                }) {
                    HStack(spacing: 4) {
                        Image(systemName: ollamaStatusIcon)
                            .foregroundColor(ollamaStatusColor)
                        Text(ollamaStatusText)
                            .font(.caption)
                    }
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
                
                // Current model display
                Button(action: {
                    showingModelSelection = true
                }) {
                    HStack(spacing: 4) {
                        Image(systemName: "brain")
                        Text(modelManager.selectedModel)
                            .font(.caption)
                    }
                }
                .buttonStyle(.bordered)
                .controlSize(.small)
                .disabled(!ollamaService.isRunning)
                
                if let ttft = serverManager.lastTTFT {
                    Label("\(ttft)ms", systemImage: "timer")
                        .font(.caption)
                        .foregroundColor(.green)
                }
            }
            .padding()
            .background(Color(NSColor.windowBackgroundColor))
            
            Divider()
            
            // Messages
            ScrollViewReader { proxy in
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 12) {
                        ForEach(messages) { message in
                            MessageBubble(message: message)
                                .id(message.id)
                        }
                        
                        if isLoading {
                            HStack {
                                ProgressView()
                                    .scaleEffect(0.8)
                                Text("Thinking...")
                                    .foregroundColor(.secondary)
                            }
                            .padding(.horizontal)
                        }
                    }
                    .padding()
                }
                .onChange(of: messages.count) { _ in
                    withAnimation {
                        proxy.scrollTo(messages.last?.id, anchor: .bottom)
                    }
                }
            }
            
            Divider()
            
            // Input
            HStack(spacing: 12) {
                TextField("Type a message...", text: $messageText)
                    .textFieldStyle(.plain)
                    .font(.body)
                    .onSubmit {
                        sendMessage()
                    }
                
                Button(action: sendMessage) {
                    Image(systemName: "arrow.up.circle.fill")
                        .font(.title2)
                }
                .buttonStyle(.plain)
                .disabled(messageText.isEmpty || isLoading)
            }
            .padding()
            .background(Color(NSColor.controlBackgroundColor))
        }
        .frame(minWidth: 600, minHeight: 400)
        .sheet(isPresented: $showingModelSelection) {
            ModelSelectionView()
        }
        .sheet(isPresented: $showingOllamaSetup) {
            OllamaSetupView()
        }
        .sheet(isPresented: $showingConversationHistory) {
            ConversationHistoryView()
        }
        .onAppear {
            // Start a new conversation if none exists
            if currentConversationID == nil {
                currentConversationID = UUID().uuidString
            }
        }
    }
    
    // MARK: - Ollama Status Helpers
    private var ollamaStatusIcon: String {
        switch ollamaService.status {
        case .notInstalled:
            return "exclamationmark.triangle"
        case .installing:
            return "arrow.down.circle"
        case .stopped:
            return "pause.circle"
        case .starting:
            return "arrow.clockwise"
        case .running:
            return "checkmark.circle"
        case .error:
            return "xmark.circle"
        }
    }
    
    private var ollamaStatusColor: Color {
        switch ollamaService.status {
        case .notInstalled, .error:
            return .red
        case .installing, .starting:
            return .orange
        case .stopped:
            return .gray
        case .running:
            return .green
        }
    }
    
    private var ollamaStatusText: String {
        switch ollamaService.status {
        case .notInstalled:
            return "Install Ollama"
        case .installing:
            return "Installing..."
        case .stopped:
            return "Start Ollama"
        case .starting:
            return "Starting..."
        case .running:
            return "Running"
        case .error(let message):
            return "Error"
        }
    }

    private func sendMessage() {
        guard !messageText.isEmpty else { return }
        
        let userMessage = ChatMessage(content: messageText, isUser: true)
        messages.append(userMessage)
        
        let prompt = messageText
        messageText = ""
        isLoading = true
        
        Task {
            let startTime = Date()
            
            do {
                let response = try await serverManager.generateResponse(for: prompt)
                
                await MainActor.run {
                    let ttft = Int(Date().timeIntervalSince(startTime) * 1000)
                    serverManager.lastTTFT = ttft
                    
                    let aiMessage = ChatMessage(content: response, isUser: false)
                    messages.append(aiMessage)
                    isLoading = false
                    
                    // Save conversation to history
                    saveConversation()
                }
            } catch {
                await MainActor.run {
                    let errorMessage = ChatMessage(content: "Error: \(error.localizedDescription)", isUser: false)
                    messages.append(errorMessage)
                    isLoading = false
                }
            }
        }
    }
    
    private func startNewChat() {
        messages.removeAll()
        currentConversationID = UUID().uuidString
        messageText = ""
        isLoading = false
    }
    
    private func saveConversation() {
        guard let conversationID = currentConversationID,
              !messages.isEmpty else { return }
        
        Task {
            do {
                let url = URL(string: "http://localhost:8443/api/conversations")!
                var request = URLRequest(url: url)
                request.httpMethod = "POST"
                request.setValue("application/json", forHTTPHeaderField: "Content-Type")
                
                let conversationMessages = messages.map { msg in
                    [
                        "id": UUID().uuidString,
                        "role": msg.isUser ? "user" : "assistant",
                        "content": msg.content,
                        "model": msg.isUser ? nil : modelManager.selectedModel,
                        "timestamp": ISO8601DateFormatter().string(from: Date()),
                        "device_id": deviceID
                    ].compactMapValues { $0 }
                }
                
                let title = messages.first?.content.prefix(50) ?? "New Chat"
                
                let body: [String: Any] = [
                    "id": conversationID,
                    "user_id": userID,
                    "messages": conversationMessages,
                    "created_at": ISO8601DateFormatter().string(from: Date()),
                    "updated_at": ISO8601DateFormatter().string(from: Date()),
                    "devices": [deviceID],
                    "title": String(title),
                    "model": modelManager.selectedModel
                ]
                
                request.httpBody = try JSONSerialization.data(withJSONObject: body)
                
                let (_, _) = try await URLSession.shared.data(for: request)
                print("Conversation saved: \(conversationID)")
            } catch {
                print("Failed to save conversation: \(error)")
            }
        }
    }
}

struct MessageBubble: View {
    let message: ChatMessage
    
    var body: some View {
        HStack {
            if message.isUser { Spacer() }
            
            Text(message.content)
                .padding(.horizontal, 16)
                .padding(.vertical, 10)
                .background(message.isUser ? Color.accentColor : Color(NSColor.controlBackgroundColor))
                .foregroundColor(message.isUser ? .white : .primary)
                .cornerRadius(16)
                .contextMenu {
                    Button("Copy") {
                        NSPasteboard.general.clearContents()
                        NSPasteboard.general.setString(message.content, forType: .string)
                    }
                }
            
            if !message.isUser { Spacer() }
        }
    }
}

struct OllamaSetupView: View {
    @ObservedObject private var ollamaService = OllamaService.shared
    @Environment(\.dismiss) private var dismiss
    
    var body: some View {
        VStack(spacing: 24) {
            // Header
            HStack {
                Image(systemName: "brain.head.profile")
                    .font(.largeTitle)
                    .foregroundColor(.accentColor)
                
                VStack(alignment: .leading) {
                    Text("AI Engine Setup")
                        .font(.title)
                        .fontWeight(.bold)
                    Text("QuicPair needs Ollama to run AI models locally")
                        .foregroundColor(.secondary)
                }
                
                Spacer()
            }
            
            // Status
            VStack(spacing: 16) {
                HStack {
                    Image(systemName: statusIcon)
                        .foregroundColor(statusColor)
                        .font(.title2)
                    
                    VStack(alignment: .leading) {
                        Text(statusTitle)
                            .font(.headline)
                        Text(statusDescription)
                            .font(.caption)
                            .foregroundColor(.secondary)
                    }
                    
                    Spacer()
                }
                
                if ollamaService.isInstalling {
                    ProgressView(value: ollamaService.installProgress)
                        .progressViewStyle(LinearProgressViewStyle())
                }
                
                if let error = ollamaService.errorMessage {
                    HStack {
                        Image(systemName: "exclamationmark.triangle")
                            .foregroundColor(.orange)
                        Text(error)
                            .foregroundColor(.secondary)
                    }
                    .padding()
                    .background(Color.orange.opacity(0.1))
                    .cornerRadius(8)
                }
            }
            .padding()
            .background(Color(NSColor.controlBackgroundColor))
            .cornerRadius(12)
            
            // Actions
            HStack(spacing: 16) {
                if ollamaService.isInstalled {
                    if ollamaService.isRunning {
                        Button("Continue") {
                            dismiss()
                        }
                        .buttonStyle(.borderedProminent)
                    } else {
                        Button("Start Ollama") {
                            Task {
                                await ollamaService.startOllama()
                            }
                        }
                        .buttonStyle(.borderedProminent)
                        
                        Button("Continue Anyway") {
                            dismiss()
                        }
                        .buttonStyle(.bordered)
                    }
                } else {
                    Button("Install Ollama") {
                        Task {
                            await ollamaService.installOllama()
                        }
                    }
                    .buttonStyle(.borderedProminent)
                    .disabled(ollamaService.isInstalling)
                    
                    Button("Cancel") {
                        dismiss()
                    }
                    .buttonStyle(.bordered)
                }
            }
            
            Spacer()
        }
        .padding()
        .frame(width: 500, height: 400)
    }
    
    private var statusIcon: String {
        switch ollamaService.status {
        case .notInstalled:
            return "exclamationmark.triangle"
        case .installing:
            return "arrow.down.circle"
        case .stopped:
            return "pause.circle"
        case .starting:
            return "arrow.clockwise"
        case .running:
            return "checkmark.circle.fill"
        case .error:
            return "xmark.circle"
        }
    }
    
    private var statusColor: Color {
        switch ollamaService.status {
        case .notInstalled, .error:
            return .red
        case .installing, .starting:
            return .orange
        case .stopped:
            return .gray
        case .running:
            return .green
        }
    }
    
    private var statusTitle: String {
        switch ollamaService.status {
        case .notInstalled:
            return "Ollama Not Installed"
        case .installing:
            return "Installing Ollama..."
        case .stopped:
            return "Ollama Stopped"
        case .starting:
            return "Starting Ollama..."
        case .running:
            return "Ollama Running"
        case .error:
            return "Error"
        }
    }
    
    private var statusDescription: String {
        switch ollamaService.status {
        case .notInstalled:
            return "Install Ollama to enable AI chat functionality"
        case .installing:
            return "Downloading and installing Ollama..."
        case .stopped:
            return "Start Ollama to begin using AI models"
        case .starting:
            return "Ollama is starting up..."
        case .running:
            return "Ready to use AI models"
        case .error(let message):
            return message
        }
    }
}
