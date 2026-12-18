module github.com/krewire/agent

go 1.27.3

require (
	github.com/krewire/krewire v0.0.0
	go.krewire.com/ai/agent v0.0.0
	go.krewire.com/ai/core v0.0.0
	go.krewire.com/ai/memory v0.0.0
	go.krewire.com/ai/persona v0.0.0
	go.krewire.com/ai/providers v0.0.0
	go.krewire.com/ai/tools v0.0.0
	go.krewire.com/data/orm v0.0.0
	go.krewire.com/data/sqlite v0.0.0
	go.krewire.com/ui/js v0.2.0
	go.krewire.com/ui/kiw v0.2.0
	go.krewire.com/ui/styles v0.2.0
	go.krewire.com/web/assets v0.2.0
	go.krewire.com/web/router v0.0.0
)

replace (
	github.com/krewire/krewire => ../krewire
	go.krewire.com/ai/agent => ../go/ai/agent
	go.krewire.com/ai/boost => ../go/ai/boost
	go.krewire.com/ai/core => ../go/ai/core
	go.krewire.com/ai/memory => ../go/ai/memory
	go.krewire.com/ai/persona => ../go/ai/persona
	go.krewire.com/ai/providers => ../go/ai/providers
	go.krewire.com/ai/tools => ../go/ai/tools
	go.krewire.com/core/app => ../go/core/app
	go.krewire.com/core/config => ../go/core/config
	go.krewire.com/core/env => ../go/core/env
	go.krewire.com/core/errors => ../go/core/errors
	go.krewire.com/core/lifecycle => ../go/core/lifecycle
	go.krewire.com/core/log => ../go/core/log
	go.krewire.com/core/model => ../go/core/model
	go.krewire.com/data/orm => ../go/data/orm
	go.krewire.com/data/sqlite => ../go/data/sqlite
	go.krewire.com/security/http => ../go/security/http
	go.krewire.com/tui/core => ../go/tui/core
	go.krewire.com/tui/term => ../go/tui/term
	go.krewire.com/ui/core => ../go/ui/core
	go.krewire.com/ui/js => ../go/ui/js
	go.krewire.com/ui/kiw => ../go/ui/kiw
	go.krewire.com/ui/node => ../go/ui/node
	go.krewire.com/ui/styles => ../go/ui/styles
	go.krewire.com/web/assets => ../go/web/assets
	go.krewire.com/web/router => ../go/web/router
	go.krewire.com/web/server => ../go/web/server
)
