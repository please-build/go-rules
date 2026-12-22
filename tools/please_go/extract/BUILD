subinclude("//build_defs:go")

filegroup(
    name = "srcs",
    srcs = glob(
        ["*.go"],
        exclude = ["*_test.go"],
    ),
    visibility = ["//tools/please_go:bootstrap"],
)

go_library(
    name = "extract",
    srcs = ["extract.go"],
    visibility = ["//tools/..."],
    deps = ["///third_party/go/github.com_peterebden_ar//:ar"],
)

go_test(
    name = "extract_test",
    srcs = glob(["*_test.go"]),
    data = [":test_archive"],
    external = True,
    deps = [
        ":extract",
        "///third_party/go/github.com_peterebden_ar//:ar",
        "///third_party/go/github.com_stretchr_testify//assert",
        "///third_party/go/github.com_stretchr_testify//require",
    ],
)

# An example of a real archive from the compiler. Our own rules split the export data out so we can't use one of those.
genrule(
    name = "test_archive",
    outs = ["test_archive.a"],
    cmd = "echo 'package example; func Example() int { return 42 }' > example.go && $TOOL tool compile -p example -pack -o $OUT example.go",
    test_only = True,
    tools = [CONFIG.GO.GO_TOOL],
)
