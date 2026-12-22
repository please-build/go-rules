subinclude("//build_defs:go")

# This is an integration test proving we can run within a test directory; without the
# package driver running, gosec will get import errors from the package and fail.
gentest(
    name = "gosec_test",
    outs = ["gosec_test.ok"],
    cmd = [
        'export PLZ_GOPACKAGESDRIVER_SEARCHDIR="$TMP_DIR"',
        'export GOPACKAGESDRIVER="$TOOLS_DRIVER"',
        '"$TOOLS_GOSEC" --exclude G104,G304,G307 tools/driver/packages',
        # Please doesn't run the command at all for a rule with no outputs.
        'touch "$OUT"',
    ],
    needs_transitive_deps = True,
    no_test_output = True,
    requires = [
        "go",
        "go_src",
    ],
    test_cmd = "true",
    tools = {
        "driver": ["//tools/driver:plz-gopackagesdriver"],
        "gosec": ["//third_party/binary:gosec"],
    },
    deps = [
        "//tools/driver/packages",
    ],
)

# Loads packages through the driver and checks for errors anywhere in the dependency graph.
# gosec_test doesn't cover this because errors on dependencies aren't reported on the root package.
gentest(
    name = "graph_test",
    outs = ["graph_test.ok"],
    cmd = [
        'export PLZ_GOPACKAGESDRIVER_SEARCHDIR="$TMP_DIR"',
        'export GOPACKAGESDRIVER="$TOOLS_DRIVER"',
        '"$TOOLS_CHECK" tools/driver/test/fixture',
        # Please doesn't run the command at all for a rule with no outputs.
        'touch "$OUT"',
    ],
    needs_transitive_deps = True,
    no_test_output = True,
    requires = [
        "go",
        "go_src",
    ],
    test_cmd = "true",
    tools = {
        "check": ["//tools/driver/test/graph_check"],
        "driver": ["//tools/driver:plz-gopackagesdriver"],
    },
    deps = ["//tools/driver/test/fixture"],
)
