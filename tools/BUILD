PLEASE_GO_VERSION = "1.28.0"

hashes = {
    "darwin_amd64": "a78345b05969bdf4afb8df4c8839f9b0b296029275ab81743518f643b1699673",
    "darwin_arm64": "e39a5845af6fee2bd3339533a8104cce1ea223bbd6767fa0997f95e2bed22cea",
    "freebsd_amd64": "67893670e2a50fecb0702cc3d046b94117b762c99c81ea5b85d26ce57ed0ec16",
    "linux_amd64": "2248f8c8944b9ed6a5625950cb5fa48ff15c0fd2d3e6ea9bedf8ae19575a7e51",
    "linux_arm64": "3a6582dc1ef3cb184bd18e55556767bb6d2bdcb69b4d847e0cdb1c752e35ff7c",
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
