package gooswrap

// Directories that the os and ioutil packages report in virtual mode. They
// exist only after [VirtualData.InitDirectories].
const (
	VirtualTempDir       string = "/tmp"
	VirtualUserCacheDir  string = "/user/cache"
	VirtualUserConfigDir string = "/user/config"
	VirtualUserHomeDir   string = "/user/home"
)
