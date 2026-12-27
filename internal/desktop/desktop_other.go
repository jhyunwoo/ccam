//go:build !darwin && !windows

package desktop

// QuitHint is what a refusal adds after asking to quit a window.
const QuitHint = ""

const notOnFolderHint = ""

func platform() System { return System{} }
