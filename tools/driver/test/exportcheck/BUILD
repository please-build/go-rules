subinclude(
    "//build_defs:go",
    "///go//build_defs:go",
)

go_binary(
    name = "exportcheck",
    srcs = ["main.go"],
    visibility = ["//tools/driver/test:all"],
    deps = [
        "///third_party/go/golang.org_x_tools//go/gcexportdata",
        "///third_party/go/golang.org_x_tools//go/packages",
    ],
)
