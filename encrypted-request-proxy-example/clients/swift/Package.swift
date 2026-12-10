// swift-tools-version: 5.9
import PackageDescription

let package = Package(
    name: "TinfoilExample",
    platforms: [
        .macOS(.v14)
    ],
    dependencies: [
        .package(url: "https://github.com/tinfoilsh/tinfoil-swift", from: "0.9.0")
    ],
    targets: [
        .executableTarget(
            name: "TinfoilExample",
            dependencies: [
                .product(name: "Tinfoil", package: "tinfoil-swift")
            ],
            path: "Sources"
        )
    ]
)
