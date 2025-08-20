import SwiftUI

@main
struct QuicPairApp: App {
    var body: some Scene {
        WindowGroup {
            VStack {
                Text("QuicSuite - QuicPair")
                    .font(.largeTitle)
                    .padding()
                
                Text("Integrated Secure AI Infrastructure")
                    .font(.headline)
                    .foregroundColor(.secondary)
                
                Spacer()
                
                HStack {
                    Button("Start Pairing") {
                        print("Start pairing clicked")
                    }
                    .buttonStyle(.borderedProminent)
                    
                    Button("Settings") {
                        print("Settings clicked")  
                    }
                    .buttonStyle(.bordered)
                }
                .padding()
                
                Text("Status: Ready")
                    .foregroundColor(.green)
                    .padding(.top)
                
                Spacer()
            }
            .frame(minWidth: 500, minHeight: 400)
            .padding()
        }
        .windowStyle(.titleBar)
        .windowToolbarStyle(.unified)
    }
}
