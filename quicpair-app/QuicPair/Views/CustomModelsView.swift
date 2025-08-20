import SwiftUI
import UniformTypeIdentifiers

struct CustomModelsView: View {
    @State private var customModels: [CustomModel] = []
    @State private var isLoading = false
    @State private var showingAddModel = false
    @State private var errorMessage: String?
    
    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack {
                VStack(alignment: .leading) {
                    Text("Custom Models (BYOW)")
                        .font(.title2)
                        .fontWeight(.semibold)
                    Text("Bring Your Own Weights - Add custom AI models")
                        .font(.caption)
                        .foregroundColor(.secondary)
                }
                
                Spacer()
                
                Button(action: {
                    showingAddModel = true
                }) {
                    Label("Add Model", systemImage: "plus.circle.fill")
                }
                .buttonStyle(.borderedProminent)
            }
            .padding()
            
            Divider()
            
            // Models List
            if isLoading {
                Spacer()
                ProgressView("Loading custom models...")
                Spacer()
            } else if customModels.isEmpty {
                EmptyStateView()
            } else {
                List {
                    ForEach(customModels) { model in
                        CustomModelRow(model: model, onRemove: {
                            removeModel(model.name)
                        })
                    }
                }
                .listStyle(.inset)
            }
            
            // Config Path Info
            HStack {
                Image(systemName: "folder")
                    .foregroundColor(.secondary)
                Text("Configuration: ~/.quicpair/models.json")
                    .font(.caption)
                    .foregroundColor(.secondary)
                Spacer()
                Button("Refresh") {
                    loadCustomModels()
                }
                .buttonStyle(.plain)
                .font(.caption)
            }
            .padding()
            .background(Color(NSColor.controlBackgroundColor))
        }
        .frame(minWidth: 600, minHeight: 400)
        .onAppear {
            loadCustomModels()
        }
        .sheet(isPresented: $showingAddModel) {
            AddCustomModelView(onAdd: { model in
                addModel(model)
                showingAddModel = false
            })
        }
        .alert("Error", isPresented: .constant(errorMessage != nil)) {
            Button("OK") {
                errorMessage = nil
            }
        } message: {
            Text(errorMessage ?? "")
        }
    }
    
    private func loadCustomModels() {
        isLoading = true
        
        Task {
            do {
                let url = URL(string: "http://localhost:8443/api/models/custom")!
                let (data, _) = try await URLSession.shared.data(from: url)
                
                if let json = try? JSONDecoder().decode(CustomModelsResponse.self, from: data) {
                    await MainActor.run {
                        self.customModels = json.customModels
                        self.isLoading = false
                    }
                }
            } catch {
                await MainActor.run {
                    self.errorMessage = "Failed to load custom models: \(error.localizedDescription)"
                    self.isLoading = false
                }
            }
        }
    }
    
    private func addModel(_ model: CustomModel) {
        Task {
            do {
                let url = URL(string: "http://localhost:8443/api/models/custom/add")!
                var request = URLRequest(url: url)
                request.httpMethod = "POST"
                request.setValue("application/json", forHTTPHeaderField: "Content-Type")
                request.httpBody = try JSONEncoder().encode(model)
                
                let (_, response) = try await URLSession.shared.data(for: request)
                
                if let httpResponse = response as? HTTPURLResponse,
                   httpResponse.statusCode == 200 {
                    await MainActor.run {
                        loadCustomModels()
                    }
                } else {
                    throw NSError(domain: "CustomModels", code: 1, userInfo: [NSLocalizedDescriptionKey: "Failed to add model"])
                }
            } catch {
                await MainActor.run {
                    self.errorMessage = "Failed to add model: \(error.localizedDescription)"
                }
            }
        }
    }
    
    private func removeModel(_ name: String) {
        Task {
            do {
                let url = URL(string: "http://localhost:8443/api/models/custom/remove")!
                var request = URLRequest(url: url)
                request.httpMethod = "POST"
                request.setValue("application/json", forHTTPHeaderField: "Content-Type")
                request.httpBody = try JSONEncoder().encode(["name": name])
                
                let (_, response) = try await URLSession.shared.data(for: request)
                
                if let httpResponse = response as? HTTPURLResponse,
                   httpResponse.statusCode == 200 {
                    await MainActor.run {
                        loadCustomModels()
                    }
                } else {
                    throw NSError(domain: "CustomModels", code: 1, userInfo: [NSLocalizedDescriptionKey: "Failed to remove model"])
                }
            } catch {
                await MainActor.run {
                    self.errorMessage = "Failed to remove model: \(error.localizedDescription)"
                }
            }
        }
    }
}

struct CustomModelRow: View {
    let model: CustomModel
    let onRemove: () -> Void
    
    var body: some View {
        HStack {
            VStack(alignment: .leading, spacing: 4) {
                HStack {
                    Text(model.displayName)
                        .font(.headline)
                    
                    Text("(\(model.name))")
                        .font(.caption)
                        .foregroundColor(.secondary)
                    
                    ModelTypeBadge(type: model.type)
                }
                
                if let path = model.path, !path.isEmpty {
                    HStack {
                        Image(systemName: "doc")
                            .font(.caption)
                            .foregroundColor(.secondary)
                        Text(path)
                            .font(.caption)
                            .foregroundColor(.secondary)
                            .lineLimit(1)
                    }
                }
                
                if let license = model.license, !license.isEmpty {
                    HStack {
                        Image(systemName: "doc.text")
                            .font(.caption)
                            .foregroundColor(.secondary)
                        Text("License: \(license)")
                            .font(.caption)
                            .foregroundColor(.secondary)
                    }
                }
                
                if let addedAt = model.addedAt {
                    Text("Added: \(formatDate(addedAt))")
                        .font(.caption2)
                        .foregroundColor(.secondary)
                }
            }
            
            Spacer()
            
            Button(action: onRemove) {
                Image(systemName: "trash")
                    .foregroundColor(.red)
            }
            .buttonStyle(.plain)
        }
        .padding(.vertical, 4)
    }
    
    private func formatDate(_ dateString: String) -> String {
        let formatter = ISO8601DateFormatter()
        if let date = formatter.date(from: dateString) {
            let displayFormatter = DateFormatter()
            displayFormatter.dateStyle = .medium
            displayFormatter.timeStyle = .short
            return displayFormatter.string(from: date)
        }
        return dateString
    }
}

struct ModelTypeBadge: View {
    let type: String
    
    var body: some View {
        Text(type.uppercased())
            .font(.caption2)
            .fontWeight(.medium)
            .padding(.horizontal, 6)
            .padding(.vertical, 2)
            .background(backgroundColor)
            .foregroundColor(foregroundColor)
            .cornerRadius(4)
    }
    
    private var backgroundColor: Color {
        switch type.lowercased() {
        case "ollama": return .blue.opacity(0.2)
        case "pytorch": return .orange.opacity(0.2)
        case "onnx": return .green.opacity(0.2)
        case "coreml": return .purple.opacity(0.2)
        default: return .gray.opacity(0.2)
        }
    }
    
    private var foregroundColor: Color {
        switch type.lowercased() {
        case "ollama": return .blue
        case "pytorch": return .orange
        case "onnx": return .green
        case "coreml": return .purple
        default: return .gray
        }
    }
}

struct EmptyStateView: View {
    var body: some View {
        VStack(spacing: 20) {
            Image(systemName: "cube.box")
                .font(.system(size: 60))
                .foregroundColor(.secondary)
            
            Text("No Custom Models")
                .font(.title2)
                .fontWeight(.semibold)
            
            Text("Add your own AI models to use with QuicPair")
                .foregroundColor(.secondary)
                .multilineTextAlignment(.center)
            
            Text("Supported formats: Ollama, PyTorch, ONNX, CoreML")
                .font(.caption)
                .foregroundColor(.secondary)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .padding(40)
    }
}

struct AddCustomModelView: View {
    let onAdd: (CustomModel) -> Void
    @Environment(\.dismiss) var dismiss
    
    @State private var name = ""
    @State private var displayName = ""
    @State private var modelType = "ollama"
    @State private var path = ""
    @State private var license = ""
    @State private var parameters: [String: String] = [:]
    
    let modelTypes = ["ollama", "pytorch", "onnx", "coreml"]
    
    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack {
                Text("Add Custom Model")
                    .font(.title2)
                    .fontWeight(.semibold)
                Spacer()
            }
            .padding()
            
            Divider()
            
            // Form
            Form {
                Section("Model Information") {
                    TextField("Model Name (e.g., llama-custom:7b)", text: $name)
                        .help("Internal name used for API calls")
                    
                    TextField("Display Name", text: $displayName)
                        .help("Friendly name shown in UI")
                    
                    Picker("Model Type", selection: $modelType) {
                        ForEach(modelTypes, id: \.self) { type in
                            Text(type.capitalized).tag(type)
                        }
                    }
                    
                    TextField("Model Path (optional)", text: $path)
                        .help("Path to model weights file")
                    
                    TextField("License (optional)", text: $license)
                        .help("Model license information")
                }
                
                Section("Parameters (Optional)") {
                    Text("Additional parameters for model configuration")
                        .font(.caption)
                        .foregroundColor(.secondary)
                    
                    // In a real implementation, this would be a dynamic form
                    // For now, just showing the concept
                }
            }
            .padding()
            
            Divider()
            
            // Actions
            HStack {
                Button("Cancel") {
                    dismiss()
                }
                .buttonStyle(.bordered)
                
                Spacer()
                
                Button("Add Model") {
                    let model = CustomModel(
                        name: name,
                        displayName: displayName,
                        type: modelType,
                        path: path.isEmpty ? nil : path,
                        parameters: parameters,
                        license: license.isEmpty ? nil : license,
                        addedAt: nil
                    )
                    onAdd(model)
                }
                .buttonStyle(.borderedProminent)
                .disabled(name.isEmpty || displayName.isEmpty)
            }
            .padding()
        }
        .frame(width: 500, height: 400)
    }
}

// Models
struct CustomModel: Codable, Identifiable {
    let name: String
    let displayName: String
    let type: String
    let path: String?
    let parameters: [String: String]
    let license: String?
    let addedAt: String?
    
    var id: String { name }
    
    enum CodingKeys: String, CodingKey {
        case name
        case displayName = "display_name"
        case type
        case path
        case parameters
        case license
        case addedAt = "added_at"
    }
}

struct CustomModelsResponse: Codable {
    let customModels: [CustomModel]
    let configPath: String
    
    enum CodingKeys: String, CodingKey {
        case customModels = "custom_models"
        case configPath = "config_path"
    }
}

#Preview {
    CustomModelsView()
}