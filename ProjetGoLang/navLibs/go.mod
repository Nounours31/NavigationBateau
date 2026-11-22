module navLib

go 1.27.4

require (
	github.com/fsnotify/fsnotify v1.10.1
	gopkg.in/yaml.v3 v3.0.1
)

require (
	golang.org/x/sys v0.44.0 // indirect
	sfaLogger v0.0.0-00010101000000-000000000000 // indirect
)

replace sfaLogger => ../logger
