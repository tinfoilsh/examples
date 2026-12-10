import Foundation
import Tinfoil

@main
struct TinfoilExample {
    static let proxyURL = URL(string: "http://localhost:8080")!

    static func main() async {
        print("Tinfoil Swift SDK Example")
        print("=========================\n")

        do {
            print("Creating the client...")
            print("This will:")
            print("  1. Find a Tinfoil router and verify its enclave (remote attestation)")
            print("  2. Seal request bodies to the verified enclave's key (EHBP)")
            print("  3. Send requests through the proxy at \(proxyURL)\n")

            let router = try await RouterHTTPClient(options: .init(
                transport: .ehbp(proxyURL: proxyURL)
            ))
            if let facts = await router.currentVerification?.verifiedFacts {
                print("Verification completed:")
                print("  Enclave host: \(router.enclave)")
                print("  Config repo: \(facts.configRepo)")
                print("  Code digest: \(facts.codeDigest)\n")
            }

            // The proxy adds the API key, so the client sends none of its own.
            let client = try OpenAIClient(httpClient: router, apiKey: "")

            print("Client ready! Sending chat request...\n")

            let query = ChatQuery(
                messages: [
                    .user(.init(content: .string("Say hello in exactly 5 words.")))
                ],
                model: "gpt-oss-120b"
            )

            print("--- Streaming Response ---")
            for try await chunk in client.chatsStream(query: query) {
                if let content = chunk.choices.first?.delta.content {
                    print(content, terminator: "")
                    fflush(stdout)
                }
            }
            print("\n--- End Response ---\n")

            print("Example completed successfully!")

        } catch let error as TinfoilError {
            print("Error (\(error.category)): \(error.message)")

        } catch {
            print("Error: \(error)")
        }
    }
}
