PLEASE_GO_VERSION = "1.27.0"

hashes = {
    "darwin_amd64": "90fc018399c7bb8d963e1aae1e93f9e613e60b8a48339efb628773d38acc6167",
    "darwin_arm64": "2df76041f473dce5ac8f71788b58b4a8fa2badb2756d719652c99a53dcc8032a",
    "freebsd_amd64": "1547a5482ab07a760009f800b84447439e85317ccddfb115e8ab6da234c3c519",
    "linux_amd64": "ac01deb2702b36cd6952af58f7357037a58b0e8e6a76835d6d0a2452b9cb888d",
    "linux_arm64": "623e09f359b873b94e80609678a40dfdeae7de651c1d6a1f0c00c0ee026cb5b1",
}

for a, h in hashes.items():
    native = f"{CONFIG.OS}_{CONFIG.ARCH}" == a
    remote_file(
        name = "please_go" if native else f"please_go_{a}",
        binary = True,
        hashes = [h],
        url = f"https://github.com/please-build/go-rules/releases/download/please-go-v{PLEASE_GO_VERSION}/please_go-{PLEASE_GO_VERSION}-{a}",
        visibility = ["PUBLIC"] if native else None,
    )
