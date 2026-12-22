filegroup(
    name = "go",
    srcs = ["go.build_defs"],
    visibility = ["PUBLIC"],
)

filegroup(
    name = "cgo",
    srcs = ["cgo.build_defs"],
    visibility = ["PUBLIC"],
)

# Used to define the go plugin as this repo itself
filegroup(
    name = "all_files",
    srcs = [
        "BUILD",
        "cgo.build_defs",
        "go.build_defs",
    ],
    visibility = ["//plugins:go"],
)
