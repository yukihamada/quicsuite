import Foundation
import StoreKit

@MainActor
class LicenseManager: ObservableObject {
    @Published var isProLicense = false
    @Published var licenseStatus: String = "Free"
    @Published var trialDaysLeft: Int = 7
    @Published var showPaywall = false
    
    private let productId = "com.hamada.quicpair.mac.pro"
    private let trialKey = "quicpair_trial_start_date"
    
    init() {
        checkLicenseStatus()
        checkTrialStatus()
    }
    
    private func checkLicenseStatus() {
        // Check Mac App Store receipt or license file
        if let receiptURL = Bundle.main.appStoreReceiptURL,
           FileManager.default.fileExists(atPath: receiptURL.path) {
            // Validate receipt (simplified)
            isProLicense = true
            licenseStatus = "Pro"
        } else {
            // Check for local license file
            if let licenseData = UserDefaults.standard.data(forKey: "pro_license"),
               validateLicense(licenseData) {
                isProLicense = true
                licenseStatus = "Pro"
            }
        }
    }
    
    private func checkTrialStatus() {
        let now = Date()
        
        if let trialStartDate = UserDefaults.standard.object(forKey: trialKey) as? Date {
            let daysSinceStart = Calendar.current.dateComponents([.day], from: trialStartDate, to: now).day ?? 0
            trialDaysLeft = max(0, 7 - daysSinceStart)
        } else {
            // Start trial
            UserDefaults.standard.set(now, forKey: trialKey)
            trialDaysLeft = 7
        }
    }
    
    private func validateLicense(_ data: Data) -> Bool {
        // Simple license validation
        // In production, use proper cryptographic verification
        return data.count > 0
    }
    
    // MARK: - Feature Checks
    
    func canUseModel(_ modelName: String) -> Bool {
        if isProLicense { return true }
        if trialDaysLeft > 0 { return true }
        
        // Free tier models
        let freeModels = ["smollm2:135m", "qwen3:1.7b"]
        return freeModels.contains(modelName)
    }
    
    func canDownloadModel(_ modelName: String) -> Bool {
        if isProLicense { return true }
        if trialDaysLeft > 0 { return true }
        
        let freeModels = ["smollm2:135m", "qwen3:1.7b", "qwen3:4b"]
        return freeModels.contains(modelName)
    }
    
    func getMaxConnections() -> Int {
        return (isProLicense || trialDaysLeft > 0) ? 5 : 1
    }
    
    func requiresUpgrade(for feature: String) -> Bool {
        if isProLicense { return false }
        if trialDaysLeft > 0 { return false }
        return true
    }
    
    func showPaywallForFeature(_ feature: String) {
        print("🔒 Feature '\(feature)' requires Pro license")
        showPaywall = true
    }
    
    // MARK: - Store Integration
    
    func activateProLicense() {
        // This would integrate with Mac App Store or external payment
        isProLicense = true
        licenseStatus = "Pro"
        UserDefaults.standard.set(Date(), forKey: "pro_activation_date")
        print("✅ QuicPair Pro activated")
    }
    
    func purchasePro() async {
        // Mac App Store integration would go here
        // For now, simulate purchase for development
        #if DEBUG
        await Task.sleep(1_000_000_000) // 1 second delay
        activateProLicense()
        #else
        // Production: integrate with StoreKit for macOS
        // This would handle the actual purchase flow
        showPaywall = true
        #endif
    }
    
    func restorePurchases() async {
        // Mac App Store restore functionality
        #if DEBUG
        // Development: restore if previously activated
        if UserDefaults.standard.object(forKey: "pro_activation_date") != nil {
            activateProLicense()
        }
        #else
        // Production: check Mac App Store receipts
        checkLicenseStatus()
        #endif
    }
    
    // MARK: - Enterprise Features
    
    func canUseEnterpriseFeatures() -> Bool {
        // Enterprise features require Pro license + additional validation
        return isProLicense && hasEnterpriseAccess()
    }
    
    private func hasEnterpriseAccess() -> Bool {
        // Check for enterprise license key or server validation
        if let enterpriseKey = UserDefaults.standard.string(forKey: "enterprise_license_key") {
            return validateEnterpriseLicense(enterpriseKey)
        }
        return false
    }
    
    private func validateEnterpriseLicense(_ key: String) -> Bool {
        // Enterprise license validation logic
        // In production, this would validate against a license server
        return key.hasPrefix("QUICPAIR_ENT_") && key.count > 20
    }
    
    func activateEnterpriseLicense(_ licenseKey: String) -> Bool {
        guard validateEnterpriseLicense(licenseKey) else { return false }
        
        UserDefaults.standard.set(licenseKey, forKey: "enterprise_license_key")
        activateProLicense() // Enterprise includes Pro features
        licenseStatus = "Enterprise"
        return true
    }
}

extension LicenseManager {
    var statusText: String {
        if isProLicense {
            return "QuicPair Pro"
        } else if trialDaysLeft > 0 {
            return "Trial (\(trialDaysLeft) days left)"
        } else {
            return "QuicPair Free"
        }
    }
    
    var statusColor: String {
        if isProLicense { return "green" }
        else if trialDaysLeft > 0 { return "blue" }
        else { return "gray" }
    }
}