import SwiftUI

struct ModelSelectionView: View {
    @EnvironmentObject var modelManager: ModelManager
    @Environment(\.dismiss) private var dismiss
    @State private var showingDownloadAlert = false
    @State private var modelToDownload: AIModel?
    @State private var selectedTab = "available"
    
    var body: some View {
        VStack(spacing: 0) {
            // Header
            HStack {
                Text("AI Models")
                    .font(.largeTitle)
                    .fontWeight(.bold)
                
                Spacer()
                
                Button("Refresh") {
                    Task {
                        await modelManager.refreshAvailableModels()
                    }
                }
                .disabled(modelManager.isLoading)
                
                Button("Done") {
                    dismiss()
                }
                .buttonStyle(.borderedProminent)
            }
            .padding()
            
            // Tab selector
            Picker("", selection: $selectedTab) {
                Text("Available Models").tag("available")
                Text("Custom Models (BYOW)").tag("custom")
            }
            .pickerStyle(.segmented)
            .padding(.horizontal)
            
            if selectedTab == "available" {
                AvailableModelsTab(modelManager: modelManager, showingDownloadAlert: $showingDownloadAlert, modelToDownload: $modelToDownload)
            } else {
                CustomModelsView()
            }
        }
        .frame(minWidth: 700, minHeight: 500)
        .alert("Download Model", isPresented: $showingDownloadAlert) {
            Button("Cancel", role: .cancel) {}
            Button("Download") {
                if let model = modelToDownload {
                    Task {
                        await modelManager.downloadModel(model.name)
                    }
                }
            }
        } message: {
            if let model = modelToDownload {
                Text("Download \(model.displayName) (\(model.size))? This may take several minutes.")
            }
        }
    }
}

struct AvailableModelsTab: View {
    let modelManager: ModelManager
    @Binding var showingDownloadAlert: Bool
    @Binding var modelToDownload: AIModel?
    
    var body: some View {
        VStack(spacing: 0) {
            if modelManager.isLoading {
                HStack {
                    ProgressView()
                        .scaleEffect(0.8)
                    Text("Loading models...")
                        .foregroundColor(.secondary)
                }
                .padding()
            }
            
            if let error = modelManager.error {
                HStack {
                    Image(systemName: "exclamationmark.triangle")
                        .foregroundColor(.orange)
                    Text(error)
                        .foregroundColor(.secondary)
                }
                .padding()
                .background(Color.orange.opacity(0.1))
                .cornerRadius(8)
                .padding(.horizontal)
            }
            
            // Models List
            List {
                ForEach(modelManager.availableModels) { model in
                    ModelRow(
                        model: model,
                        isSelected: model.name == modelManager.selectedModel,
                        onSelect: {
                            modelManager.selectModel(model.name)
                        },
                        onDownload: {
                            if !model.isDownloaded {
                                modelToDownload = model
                                showingDownloadAlert = true
                            }
                        }
                    )
                }
            }
            .listStyle(.plain)
        }
        .onAppear {
            Task {
                await modelManager.refreshAvailableModels()
            }
        }
    }
}

struct ModelRow: View {
    let model: AIModel
    let isSelected: Bool
    let onSelect: () -> Void
    let onDownload: () -> Void
    
    var body: some View {
        HStack(spacing: 12) {
            VStack(alignment: .leading, spacing: 4) {
                Text(model.displayName)
                    .font(.headline)
                    .foregroundColor(.primary)
                
                Text(model.description)
                    .font(.caption)
                    .foregroundColor(.secondary)
                    .lineLimit(2)
                
                HStack {
                    Label(model.size, systemImage: "externaldrive")
                        .font(.caption)
                        .foregroundColor(.secondary)
                    
                    if model.isDownloaded {
                        Label("Downloaded", systemImage: "checkmark.circle.fill")
                            .font(.caption)
                            .foregroundColor(.green)
                    } else {
                        Label("Available", systemImage: "icloud.and.arrow.down")
                            .font(.caption)
                            .foregroundColor(.blue)
                    }
                }
            }
            
            Spacer()
            
            VStack(spacing: 8) {
                if isSelected {
                    Image(systemName: "checkmark.circle.fill")
                        .foregroundColor(.accentColor)
                        .font(.title2)
                } else if model.isDownloaded {
                    Button("Select") {
                        onSelect()
                    }
                    .buttonStyle(.bordered)
                    .controlSize(.small)
                } else {
                    Button("Download") {
                        onDownload()
                    }
                    .buttonStyle(.borderedProminent)
                    .controlSize(.small)
                }
            }
        }
        .padding(.vertical, 8)
        .contentShape(Rectangle())
        .onTapGesture {
            if model.isDownloaded {
                onSelect()
            } else {
                onDownload()
            }
        }
    }
}

#Preview {
    ModelSelectionView()
        .environmentObject(ModelManager())
        .frame(width: 600, height: 500)
}