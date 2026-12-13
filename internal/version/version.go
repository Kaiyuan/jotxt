package version

// Version is the default local application version. Release builds override it
// with -ldflags "-X jotxt/internal/version.Version=<tag>".
var Version = "0.0.3"
