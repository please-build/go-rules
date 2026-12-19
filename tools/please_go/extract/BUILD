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
    data = [":extract"],  # Used as an example of a real compiled archive
    external = True,
    deps = [
        ":extract",
        "///third_party/go/github.com_peterebden_ar//:ar",
        "///third_party/go/github.com_stretchr_testify//assert",
        "///third_party/go/github.com_stretchr_testify//require",
    ],
)
