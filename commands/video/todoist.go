package video

import (
	"github.com/jasongtaylor/studio-cli/commands/shared"
)

var videoTodoistCmd = shared.MakeTodoistCmd(
	func() string { return shared.ServiceURL("videos") },
	func() string { return shared.Org() },
)
