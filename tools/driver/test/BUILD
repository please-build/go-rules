subinclude("//build_defs:go")

# This is an integration test proving we can run within a test directory; without the
# package driver running, gosec will get import errors from the package and fail.
gentest(
    name = "gosec_test",
    cmd = [
        'export PLZ_GOPACKAGESDRIVER_SEARCHDIR="$TMP_DIR"',
        'export GOPACKAGESDRIVER="$TOOLS_DRIVER"',
        '"$TOOLS_GOSEC" --exclude G104,G304,G307 tools/driver/packages > "$OUT"',
    ],
    needs_transitive_deps = True,
    no_test_output = True,
    outs = ["gosec_test.txt"],  # Without an output, Please never runs cmd.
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

# Checks that every package the driver reports (including third-party ones and the stdlib) has readable export data.
gentest(
    name = "export_data_test",
    cmd = [
        'export PLZ_GOPACKAGESDRIVER_SEARCHDIR="$TMP_DIR"',
        'export GOPACKAGESDRIVER="$TOOLS_DRIVER"',
        '"$TOOLS_CHECK" tools/driver/packages > "$OUT"',
    ],
    needs_transitive_deps = True,
    no_test_output = True,
    outs = ["export_data_test.txt"],  # Without an output, Please never runs cmd.
    requires = [
        "go_export",
        "go_src",
        "pkg_info",
    ],
    test_cmd = "true",
    tools = {
        "check": ["//tools/driver/test/exportcheck"],
        "driver": ["//tools/driver:plz-gopackagesdriver"],
    },
    deps = [
        "//tools/driver/packages",
    ],
)
