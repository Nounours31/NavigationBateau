module sfa.bzh/nav

go 1.27.4

replace sfa/navlibs => ../navlibs

// API de navigation (orthodromie / loxodromie) et son logger.
// Les directives replace ne sont pas transitives : sfalogger doit aussi être déclaré ici.
require (
	navapi v0.0.0-00010101000000-000000000000
	sfalogger v0.0.0-00010101000000-000000000000
)

replace navapi => ../navapi

replace sfalogger => ../sfalogger

require (
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	golang.org/x/sys v0.44.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)
