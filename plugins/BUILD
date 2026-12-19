plugin_repo(
    name = "e2e",
    plugin = "plugin-integration-testing",
    revision = "v1.1.0",
)

plugin_repo(
    name = "cc",
    revision = "v0.3.2",
)

plugin_repo(
    name = "shell",
    revision = "v0.1.2",
)

# Used for go_repo which wants a Go plugin defined at the top level. When this is imported as a plugin that's fine;
# in this repo itself though we need to act as the plugin.
build_rule(
    name = "go",
    srcs = [
        "//:config",
        "//build_defs:all_files",
    ],
    outs = ["go"],
    cmd = 'mkdir "$OUT" && cp -r .plzconfig build_defs "$OUT"',
    _subrepo = True,
)

subrepo(
    name = "go",
    dep = ":go",
    plugin = True,
)
