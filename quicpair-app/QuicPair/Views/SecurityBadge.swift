import SwiftUI

struct SecurityBadge: View {
    @EnvironmentObject var serverManager: ServerManager
    
    var expanded: Bool = false
    @State private var showingSecurityDetails = false
    
    private var securityLevel: SecurityLevel {
        // In the Mac app, we check if server is running and clients are connected
        if serverManager.isServerRunning && serverManager.isClientConnected {
            return .full
        } else if serverManager.isServerRunning {
            return .partial
        } else {
            return .none
        }
    }
    
    var body: some View {
        if expanded {
            ExpandedSecurityBadge(level: securityLevel)
        } else {
            CompactSecurityBadge(level: securityLevel, showingDetails: $showingSecurityDetails)
        }
        .popover(isPresented: $showingSecurityDetails) {
            SecurityDetailsView()
                .frame(width: 350, height: 400)
        }
    }
}

struct CompactSecurityBadge: View {
    let level: SecurityLevel
    @Binding var showingDetails: Bool
    
    var body: some View {
        Button(action: {
            showingDetails = true
        }) {
            HStack(spacing: 4) {
                Image(systemName: level.icon)
                    .font(.system(size: 12))
                if level != .none {
                    Text(level.shortText)
                        .font(.caption2)
                        .fontWeight(.medium)
                }
            }
            .foregroundColor(level.color)
        }
        .buttonStyle(.plain)
        .padding(.horizontal, 8)
        .padding(.vertical, 4)
        .background(level.color.opacity(0.15))
        .cornerRadius(6)
        .help(level.description)
    }
}

struct ExpandedSecurityBadge: View {
    let level: SecurityLevel
    
    var body: some View {
        HStack(spacing: 8) {
            Image(systemName: level.icon)
                .font(.title3)
                .foregroundColor(level.color)
            
            VStack(alignment: .leading, spacing: 2) {
                Text(level.title)
                    .font(.caption)
                    .fontWeight(.semibold)
                Text(level.description)
                    .font(.caption2)
                    .foregroundColor(.secondary)
            }
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 8)
        .background(
            RoundedRectangle(cornerRadius: 8)
                .fill(level.color.opacity(0.1))
                .overlay(
                    RoundedRectangle(cornerRadius: 8)
                        .stroke(level.color.opacity(0.3), lineWidth: 1)
                )
        )
    }
}

struct SecurityDetailsView: View {
    @EnvironmentObject var serverManager: ServerManager
    
    var body: some View {
        VStack(spacing: 16) {
            Text("Security Status")
                .font(.title2)
                .fontWeight(.semibold)
            
            Divider()
            
            // E2E Encryption Status
            SecurityStatusRow(
                title: "End-to-End Encryption",
                status: serverManager.isClientConnected ? .enabled : .disabled,
                icon: "lock.shield.fill",
                description: serverManager.isClientConnected
                    ? "Messages are encrypted with Noise IK protocol"
                    : "Waiting for client connection"
            )
            
            // WebRTC Security
            SecurityStatusRow(
                title: "WebRTC Security",
                status: serverManager.isServerRunning ? .enabled : .disabled,
                icon: "network.badge.shield.half.filled",
                description: serverManager.isServerRunning
                    ? "P2P server running with DTLS encryption"
                    : "Server not running"
            )
            
            // Strict Local Mode
            SecurityStatusRow(
                title: "Strict Local Mode",
                status: .enabled,
                icon: "house.lodge.fill",
                description: "Only local network connections allowed"
            )
            
            Spacer()
            
            Text("All connections are secured with multiple layers of encryption")
                .font(.caption)
                .foregroundColor(.secondary)
                .multilineTextAlignment(.center)
                .padding()
        }
        .padding()
    }
}

struct SecurityStatusRow: View {
    let title: String
    let status: SecurityStatus
    let icon: String
    let description: String
    
    var body: some View {
        HStack(spacing: 12) {
            Image(systemName: icon)
                .font(.title3)
                .foregroundColor(status.color)
                .frame(width: 24)
            
            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                    .font(.headline)
                
                Text(description)
                    .font(.caption)
                    .foregroundColor(.secondary)
                    .lineLimit(2)
            }
            
            Spacer()
            
            HStack(spacing: 4) {
                Circle()
                    .fill(status.color)
                    .frame(width: 6, height: 6)
                
                Text(status.text)
                    .font(.caption2)
                    .fontWeight(.medium)
                    .foregroundColor(status.color)
            }
        }
        .padding(8)
        .background(Color(NSColor.controlBackgroundColor))
        .cornerRadius(8)
    }
}

enum SecurityStatus {
    case enabled
    case disabled
    case warning
    
    var color: Color {
        switch self {
        case .enabled: return .green
        case .disabled: return .gray
        case .warning: return .orange
        }
    }
    
    var text: String {
        switch self {
        case .enabled: return "Active"
        case .disabled: return "Inactive"
        case .warning: return "Warning"
        }
    }
}

enum SecurityLevel {
    case full
    case partial
    case none
    
    var icon: String {
        switch self {
        case .full: return "lock.shield.fill"
        case .partial: return "lock.shield"
        case .none: return "lock.slash"
        }
    }
    
    var color: Color {
        switch self {
        case .full: return .green
        case .partial: return .orange
        case .none: return .gray
        }
    }
    
    var title: String {
        switch self {
        case .full: return "Fully Secured"
        case .partial: return "Server Ready"
        case .none: return "Not Active"
        }
    }
    
    var shortText: String {
        switch self {
        case .full: return "E2E"
        case .partial: return "Ready"
        case .none: return ""
        }
    }
    
    var description: String {
        switch self {
        case .full: return "End-to-end encrypted connection"
        case .partial: return "Server running, awaiting connection"
        case .none: return "Server not running"
        }
    }
}

#Preview {
    VStack(spacing: 20) {
        SecurityBadge(expanded: false)
            .environmentObject(ServerManager.shared)
        
        SecurityBadge(expanded: true)
            .environmentObject(ServerManager.shared)
    }
    .padding()
    .frame(width: 400)
}