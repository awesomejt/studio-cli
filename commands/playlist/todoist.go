package playlist

import (
	"github.com/jasongtaylor/studio-cli/commands/shared"
)

var playlistTodoistCmd = shared.MakeTodoistCmd(
	func() string { return shared.ServiceURL("playlists") },
	func() string { return shared.Org() },
)
