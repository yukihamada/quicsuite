import SwiftUI

struct ProUpgradeView: View {
    @EnvironmentObject var licenseManager: LicenseManager
    @Environment(\.dismiss) private var dismiss
    @State private var isPurchasing = false
    @State private var showEnterpriseForm = false
    
    let feature: String
    
    var body: some View {
        VStack(spacing: 24) {
            // Header
            VStack(spacing: 16) {
                Image(systemName: "crown.fill")
                    .font(.system(size: 48))
                    .foregroundColor(.yellow)
                
                Text("Upgrade to QuicPair Pro")
                    .font(.largeTitle)
                    .fontWeight(.bold)
                
                Text("Unlock the full power of private AI")
                    .font(.headline)
                    .foregroundColor(.secondary)
            }
            
            // Feature comparison
            VStack(spacing: 16) {
                FeatureComparisonRow(
                    icon: "brain",
                    feature: "AI Models",
                    freeValue: "2 models",
                    proValue: "20+ models"
                )
                
                FeatureComparisonRow(
                    icon: "clock",
                    feature: "Usage Time",
                    freeValue: "Basic models only",
                    proValue: "All premium models"
                )
                
                FeatureComparisonRow(
                    icon: "laptopcomputer.and.iphone",
                    feature: "Connections",
                    freeValue: "1 device",
                    proValue: "5 devices"
                )
                
                FeatureComparisonRow(
                    icon: "message.fill",
                    feature: "History",
                    freeValue: "Session only",
                    proValue: "Unlimited"
                )
                
                FeatureComparisonRow(
                    icon: "shield.fill",
                    feature: "Support",
                    freeValue: "Community",
                    proValue: "Priority"
                )
            }
            .padding()
            .background(Color(NSColor.controlBackgroundColor))
            .cornerRadius(12)
            
            // Pricing
            VStack(spacing: 12) {
                HStack {
                    VStack(alignment: .leading) {
                        Text("QuicPair Pro")
                            .font(.headline)
                            .fontWeight(.semibold)
                        
                        Text("All premium models and features")
                            .font(.caption)
                            .foregroundColor(.secondary)
                    }
                    
                    Spacer()
                    
                    VStack(alignment: .trailing) {
                        Text("$9.99/month")
                            .font(.title2)
                            .fontWeight(.bold)
                        
                        Text("7-day free trial")
                            .font(.caption)
                            .foregroundColor(.green)
                    }
                }
                .padding()
                .background(Color.accentColor.opacity(0.1))
                .cornerRadius(8)
            }
            
            // Action buttons
            VStack(spacing: 12) {
                Button(action: {
                    purchasePro()
                }) {
                    HStack {
                        if isPurchasing {
                            ProgressView()
                                .progressViewStyle(CircularProgressViewStyle())
                        }
                        Text(isPurchasing ? "Processing..." : "Start Free Trial")
                            .fontWeight(.semibold)
                    }
                    .frame(maxWidth: .infinity)
                    .padding()
                    .background(Color.accentColor)
                    .foregroundColor(.white)
                    .cornerRadius(8)
                }
                .disabled(isPurchasing)
                
                Button("Restore Previous Purchase") {
                    Task {
                        await licenseManager.restorePurchases()
                        if licenseManager.isProLicense {
                            dismiss()
                        }
                    }
                }
                .foregroundColor(.secondary)
                
                Button("Enterprise License") {
                    showEnterpriseForm = true
                }
                .foregroundColor(.secondary)
                .font(.caption)
            }
            
            // Footer
            VStack(spacing: 4) {
                Text("• Cancel anytime from Mac App Store")
                Text("• Your data stays private and local")
                Text("• All AI processing on your device")
            }
            .font(.caption)
            .foregroundColor(.secondary)
            .multilineTextAlignment(.center)
        }
        .padding(32)
        .frame(width: 480)
        .sheet(isPresented: $showEnterpriseForm) {
            EnterpriseActivationView()
                .environmentObject(licenseManager)
        }
    }
    
    private func purchasePro() {
        isPurchasing = true
        
        Task {
            await licenseManager.purchasePro()
            isPurchasing = false
            
            if licenseManager.isProLicense {
                dismiss()
            }
        }
    }
}

struct FeatureComparisonRow: View {
    let icon: String
    let feature: String
    let freeValue: String
    let proValue: String
    
    var body: some View {
        HStack {
            Image(systemName: icon)
                .foregroundColor(.accentColor)
                .frame(width: 24)
            
            Text(feature)
                .fontWeight(.medium)
            
            Spacer()
            
            VStack(alignment: .trailing, spacing: 2) {
                Text(proValue)
                    .font(.subheadline)
                    .fontWeight(.semibold)
                
                Text("vs \(freeValue)")
                    .font(.caption)
                    .foregroundColor(.secondary)
            }
            
            Image(systemName: "crown.fill")
                .foregroundColor(.yellow)
                .font(.caption)
        }
    }
}

struct EnterpriseActivationView: View {
    @EnvironmentObject var licenseManager: LicenseManager
    @Environment(\.dismiss) private var dismiss
    @State private var licenseKey = ""
    @State private var isActivating = false
    @State private var error: String?
    
    var body: some View {
        VStack(spacing: 24) {
            VStack(spacing: 16) {
                Image(systemName: "building.2.fill")
                    .font(.system(size: 48))
                    .foregroundColor(.blue)
                
                Text("Enterprise License")
                    .font(.largeTitle)
                    .fontWeight(.bold)
                
                Text("Enter your QuicPair Enterprise license key")
                    .foregroundColor(.secondary)
            }
            
            VStack(alignment: .leading, spacing: 8) {
                Text("License Key")
                    .fontWeight(.medium)
                
                TextField("QUICPAIR_ENT_XXXXXX...", text: $licenseKey)
                    .textFieldStyle(.roundedBorder)
                    .font(.system(.body, design: .monospaced))
                
                if let error = error {
                    Text(error)
                        .foregroundColor(.red)
                        .font(.caption)
                }
            }
            
            HStack(spacing: 12) {
                Button("Cancel") {
                    dismiss()
                }
                
                Button("Activate License") {
                    activateEnterprise()
                }
                .disabled(licenseKey.isEmpty || isActivating)
                .buttonStyle(.borderedProminent)
            }
            
            VStack(alignment: .leading, spacing: 8) {
                Text("Enterprise Features:")
                    .fontWeight(.medium)
                
                VStack(alignment: .leading, spacing: 4) {
                    Text("• Team management dashboard")
                    Text("• Self-hosted server options")
                    Text("• Custom model support")
                    Text("• Priority technical support")
                    Text("• Compliance configurations")
                }
                .font(.caption)
                .foregroundColor(.secondary)
            }
        }
        .padding(32)
        .frame(width: 400)
    }
    
    private func activateEnterprise() {
        isActivating = true
        error = nil
        
        if licenseManager.activateEnterpriseLicense(licenseKey) {
            dismiss()
        } else {
            error = "Invalid license key. Please check and try again."
        }
        
        isActivating = false
    }
}

#Preview {
    ProUpgradeView(feature: "Premium Models")
        .environmentObject(LicenseManager())
}