import Foundation
import SwiftUI
// TODO: Enable Sparkle after SPM integration
// import Sparkle

class UpdateManager: ObservableObject {
    static let shared = UpdateManager()
    
    // TODO: Enable after Sparkle integration
    // private let updaterController: SPUStandardUpdaterController
    
    @Published var canCheckForUpdates = false
    @Published var lastUpdateCheckDate: Date?
    @Published var automaticUpdateChecks = true {
        didSet {
            // TODO: Enable after Sparkle integration
            // updaterController.updater.automaticallyChecksForUpdates = automaticUpdateChecks
        }
    }
    
    init() {
        // TODO: Enable after Sparkle integration
        // updaterController = SPUStandardUpdaterController(startingUpdater: true, updaterDelegate: nil, userDriverDelegate: nil)
        // setupBindings()
    }
    
    private func setupBindings() {
        // TODO: Enable after Sparkle integration
        // updaterController.updater.publisher(for: \.canCheckForUpdates)
        //     .assign(to: &$canCheckForUpdates)
        // 
        // updaterController.updater.publisher(for: \.lastUpdateCheckDate)
        //     .assign(to: &$lastUpdateCheckDate)
        // 
        // updaterController.updater.publisher(for: \.automaticallyChecksForUpdates)
        //     .assign(to: &$automaticUpdateChecks)
    }
    
    func checkForUpdates() {
        // TODO: Enable after Sparkle integration
        // updaterController.checkForUpdates(nil)
        print("Check for updates (placeholder)")
    }
    
    var feedURL: URL? {
        get { URL(string: "https://yukihamada.github.io/QuicPair/appcast.xml") }
        set { /* TODO: Enable after Sparkle integration */ }
    }
    
    var updateCheckInterval: TimeInterval {
        get { 86400 }
        set { /* TODO: Enable after Sparkle integration */ }
    }
    
    var automaticallyDownloadsUpdates: Bool {
        get { false }
        set { /* TODO: Enable after Sparkle integration */ }
    }
}

struct UpdateSettingsView: View {
    @ObservedObject private var updateManager = UpdateManager.shared
    
    var body: some View {
        Form {
            Section("自動アップデート") {
                Toggle("アップデートを自動的に確認", isOn: $updateManager.automaticUpdateChecks)
                
                if let lastCheck = updateManager.lastUpdateCheckDate {
                    HStack {
                        Text("最終確認日時:")
                        Text(lastCheck, style: .relative)
                            .foregroundColor(.secondary)
                    }
                }
                
                Button("今すぐ確認") {
                    updateManager.checkForUpdates()
                }
                .disabled(!updateManager.canCheckForUpdates)
            }
        }
        .formStyle(.grouped)
        .frame(width: 400)
    }
}

struct CheckForUpdatesView: View {
    @ObservedObject private var updateManager = UpdateManager.shared
    
    var body: some View {
        Button("アップデートを確認...") {
            updateManager.checkForUpdates()
        }
        .disabled(!updateManager.canCheckForUpdates)
    }
}