import SwiftUI

struct ConversationHistoryView: View {
    @Environment(\.dismiss) private var dismiss
    @State private var conversations: [Conversation] = []
    @State private var isLoading = false
    @State private var selectedConversation: Conversation?
    @State private var searchText = ""
    
    let userID = "mac-user-\(UUID().uuidString.prefix(8))"
    
    var filteredConversations: [Conversation] {
        if searchText.isEmpty {
            return conversations
        }
        return conversations.filter { conv in
            conv.title.localizedCaseInsensitiveContains(searchText) ||
            conv.messages.contains { $0.content.localizedCaseInsensitiveContains(searchText) }
        }
    }
    
    var body: some View {
        NavigationView {
            // Sidebar
            VStack(spacing: 0) {
                // Search bar
                HStack {
                    Image(systemName: "magnifyingglass")
                        .foregroundColor(.secondary)
                    TextField("Search conversations...", text: $searchText)
                        .textFieldStyle(.plain)
                }
                .padding(8)
                .background(Color(NSColor.controlBackgroundColor))
                .cornerRadius(6)
                .padding()
                
                // Conversations list
                List(filteredConversations, selection: $selectedConversation) { conversation in
                    ConversationRow(conversation: conversation)
                        .tag(conversation)
                }
                .listStyle(.sidebar)
            }
            .frame(minWidth: 250, idealWidth: 300)
            
            // Detail view
            if let conversation = selectedConversation {
                ConversationDetailView(conversation: conversation)
            } else {
                VStack {
                    Text("Select a conversation")
                        .font(.title2)
                        .foregroundColor(.secondary)
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(Color(NSColor.controlBackgroundColor))
            }
        }
        .frame(minWidth: 800, minHeight: 600)
        .onAppear {
            loadConversations()
        }
    }
    
    private func loadConversations() {
        isLoading = true
        
        Task {
            do {
                let url = URL(string: "http://localhost:8443/api/conversations?user_id=\(userID)&limit=50")!
                let (data, _) = try await URLSession.shared.data(from: url)
                
                if let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
                   let convArray = json["conversations"] as? [[String: Any]] {
                    
                    let decoder = JSONDecoder()
                    decoder.dateDecodingStrategy = .iso8601
                    
                    let jsonData = try JSONSerialization.data(withJSONObject: convArray)
                    let loadedConversations = try decoder.decode([Conversation].self, from: jsonData)
                    
                    await MainActor.run {
                        self.conversations = loadedConversations
                        self.isLoading = false
                    }
                }
            } catch {
                print("Failed to load conversations: \(error)")
                await MainActor.run {
                    self.isLoading = false
                }
            }
        }
    }
}

struct ConversationRow: View {
    let conversation: Conversation
    
    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(conversation.title)
                .font(.headline)
                .lineLimit(1)
            
            if let lastMessage = conversation.messages.last {
                Text(lastMessage.content)
                    .font(.caption)
                    .foregroundColor(.secondary)
                    .lineLimit(2)
            }
            
            Text(conversation.updatedAt, style: .relative)
                .font(.caption2)
                .foregroundColor(.secondary)
        }
        .padding(.vertical, 4)
    }
}

struct ConversationDetailView: View {
    let conversation: Conversation
    
    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack {
                VStack(alignment: .leading) {
                    Text(conversation.title)
                        .font(.title2)
                        .fontWeight(.semibold)
                    Text("\(conversation.messages.count) messages")
                        .font(.caption)
                        .foregroundColor(.secondary)
                }
                
                Spacer()
                
                Button(action: exportConversation) {
                    Label("Export", systemImage: "square.and.arrow.up")
                }
                .buttonStyle(.bordered)
            }
            .padding()
            .background(Color(NSColor.controlBackgroundColor))
            
            Divider()
            
            // Messages
            ScrollView {
                LazyVStack(alignment: .leading, spacing: 12) {
                    ForEach(conversation.messages) { message in
                        MessageBubble(message: ChatMessage(
                            content: message.content,
                            isUser: message.role == "user"
                        ))
                    }
                }
                .padding()
            }
        }
    }
    
    private func exportConversation() {
        let savePanel = NSSavePanel()
        savePanel.allowedContentTypes = [.plainText]
        savePanel.nameFieldStringValue = "\(conversation.title).txt"
        
        if savePanel.runModal() == .OK, let url = savePanel.url {
            let content = conversation.messages.map { message in
                "\(message.role.uppercased()): \(message.content)"
            }.joined(separator: "\n\n")
            
            try? content.write(to: url, atomically: true, encoding: .utf8)
        }
    }
}

// MARK: - Models
struct Conversation: Codable, Identifiable, Hashable {
    let id: String
    let userID: String
    let messages: [Message]
    let createdAt: Date
    let updatedAt: Date
    let devices: [String]
    let title: String
    let model: String?
    let tags: [String]?
    
    enum CodingKeys: String, CodingKey {
        case id, messages, devices, title, model, tags
        case userID = "user_id"
        case createdAt = "created_at"
        case updatedAt = "updated_at"
    }
    
    static func == (lhs: Conversation, rhs: Conversation) -> Bool {
        lhs.id == rhs.id
    }
    
    func hash(into hasher: inout Hasher) {
        hasher.combine(id)
    }
}

struct Message: Codable, Identifiable {
    let id: String
    let role: String
    let content: String
    let model: String?
    let timestamp: Date
    let deviceID: String
    let metadata: [String: String]?
    
    enum CodingKeys: String, CodingKey {
        case id, role, content, model, timestamp, metadata
        case deviceID = "device_id"
    }
}