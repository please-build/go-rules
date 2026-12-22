subinclude("//build_defs:go")

go_binary(
    name = "graph_check",
    srcs = ["main.go"],
    visibility = ["//tools/driver/test/..."],
    deps = ["///third_party/go/golang.org_x_tools//go/packages"],
)
